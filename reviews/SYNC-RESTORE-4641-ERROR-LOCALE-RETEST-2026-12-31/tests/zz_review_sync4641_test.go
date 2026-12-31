package workbench

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"motty/internal/backup"

	"motty/internal/i18n"
)

// Every test uses its own synthetic profile, fake dialer and no network.
type rev4641Deny struct{ n atomic.Int32 }

func (d *rev4641Deny) RoundTrip(*http.Request) (*http.Response, error) {
	d.n.Add(1)
	return nil, errors.New("network disabled by test")
}
func rev4641Offline(t *testing.T) *rev4641Deny {
	t.Helper()
	d := new(rev4641Deny)
	old := http.DefaultTransport
	http.DefaultTransport = d
	t.Cleanup(func() { http.DefaultTransport = old })
	return d
}
func rev4641Page(s *State) {
	s.Click(hitSettings)
	s.selectSettingsCategory(settingsBackup)
	s.selectSettingsTab(settingsTabBackupSync)
}
func rev4641Format(m i18n.ToolsMessages) string {
	v := reflect.ValueOf(m).FieldByName("BackupPartialRestoreFmt")
	if v.IsValid() {
		return v.String()
	}
	return m.BackupFailedFmt
}

// Compare ordered fragments against the actual row model. At wrap boundaries
// consume only whitespace present in the model. Never insert a space in a path.
func rev4641Paint(t *testing.T, s *State, model string) int {
	t.Helper()
	var c gfx.Canvas
	s.Paint(&c, gfx.Size{Width: 2200, Height: 1600})
	action, ok := hitByID(&c, hitSyncNow)
	if !ok || action.Disabled {
		t.Fatal("missing or disabled sync action")
	}
	var label *gfx.Text
	for _, p := range c.Texts() {
		if p.Value == s.messages.Tools.SyncRunRow && p.Bounds.X < action.Bounds.X && p.Bounds.Y < action.Bounds.Bottom()+60 {
			q := p
			label = &q
		}
	}
	if label == nil {
		t.Fatal("missing sync run label")
	}
	var parts []gfx.Text
	for _, p := range c.Texts() {
		if p.Bounds.X > label.Bounds.X-1 && p.Bounds.X < label.Bounds.X+1 && p.Bounds.Y > label.Bounds.Y+1 {
			parts = append(parts, p)
		}
	}
	sort.SliceStable(parts, func(i, j int) bool { return parts[i].Bounds.Y < parts[j].Bounds.Y })
	remaining := model
	for i, p := range parts {
		if i > 0 {
			remaining = strings.TrimLeft(remaining, " \t\r\n")
		}
		if p.Value == "" || !strings.HasPrefix(remaining, p.Value) {
			t.Fatalf("paint differs at fragment %d; remaining runes=%d; fragment runes=%d", i+1, len([]rune(remaining)), len([]rune(p.Value)))
		}
		remaining = strings.TrimPrefix(remaining, p.Value)
		if remaining == "" {
			return i + 1
		}
	}
	t.Fatalf("incomplete paint; missing runes=%d", len([]rune(remaining)))
	return 0
}

func TestReview4641Partial(t *testing.T) {
	deny := rev4641Offline(t)
	for _, keysOnly := range []bool{false, true} {
		for _, long := range []bool{false, true} {
			for _, pair := range [][2]i18n.Language{{i18n.English, i18n.Russian}, {i18n.Russian, i18n.English}} {
				t.Run(fmt.Sprintf("keysOnly=%t/long=%t/%s-to-%s", keysOnly, long, pair[0], pair[1]), func(t *testing.T) {
					w, o := newWorld(t)
					path, e := os.MkdirTemp("", "kh")
					if e != nil {
						t.Fatal("temporary directory unavailable")
					}
					t.Cleanup(func() { _ = os.Remove(path) })
					if long {
						child := filepath.Join(path, strings.Repeat("x", 198))
						if os.Mkdir(child, 0700) != nil {
							t.Fatal("temporary long component unavailable")
						}
						t.Cleanup(func() { _ = os.Remove(child) })
						o.KnownHostsPath = child
					} else {
						o.KnownHostsPath = path
					}
					s := newTestState(t, o)
					s.setLanguage(pair[0])
					stamp := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
					s.sync = syncState{url: "https://fixture.invalid/test", manual: true, etag: "unchanged", last: stamp}
					s.syncScope = newSyncScope(syncCategories[:]).toggled(syncCategoryKnownHosts)
					if !keysOnly {
						s.syncScope = s.syncScope.toggled(syncCategoryHosts)
					}
					if e = s.saveWithResult(); e != nil {
						t.Fatal("cannot persist synthetic profile and category selection")
					}
					excluded := slices.Clone(s.syncScope.excludedCopy())
					rev4641Page(s)
					before, e := s.store().Records()
					if e != nil {
						t.Fatal("cannot read original synthetic records")
					}
					doc := backup.Document{Format: configFormat, Records: slices.Clone(before), KnownHosts: "# synthetic selection"}
					chosen := ""
					const marker = "fixture-updated-label"
					for i, r := range doc.Records {
						if r.Kind != "host" || r.Deleted {
							continue
						}
						chosen = r.ID
						var wrap recordPayload
						var fields map[string]json.RawMessage
						if json.Unmarshal(r.Payload, &wrap) != nil || json.Unmarshal(wrap.Data, &fields) != nil {
							t.Fatal("host fixture decode")
						}
						fields["label"], _ = json.Marshal(marker)
						wrap.Data, _ = json.Marshal(fields)
						doc.Records[i].Payload, _ = json.Marshal(wrap)
						break
					}
					if chosen == "" {
						t.Fatal("no synthetic host")
					}
					s.sync.working = true
					s.finishSyncRestore(s.syncEpoch, doc, "must-not-commit", nil, false, backup.Document{})
					s.drainAI()
					_, detail, ok := strings.Cut(s.status, "knownhosts:")
					if !ok {
						t.Fatal("failed to reproduce actual known-hosts error")
					}
					literal := "knownhosts:" + detail
					if !strings.Contains(literal, o.KnownHostsPath) {
						t.Fatal("missing exact synthetic path in actual diagnostic")
					}
					if s.status != fmt.Sprintf(rev4641Format(i18n.For(pair[0]).Tools), literal) {
						t.Fatal("unexpected initial reason")
					}
					for _, lang := range pair {
						s.setLanguage(lang)
						_, run := s.syncTexts()
						want := fmt.Sprintf(s.messages.Tools.SyncRunFailedFmt, fmt.Sprintf(rev4641Format(s.messages.Tools), literal))
						fragments := rev4641Paint(t, s, run)
						if !strings.HasSuffix(run, literal) {
							t.Fatal("system diagnostic changed")
						}
						after, e := s.store().Records()
						if e != nil || len(after) != len(before) {
							t.Fatal("unexpected record count")
						}
						changed := 0
						applied := false
						for i, r := range after {
							if r.ID != before[i].ID || r.Kind != before[i].Kind {
								t.Fatal("record order or identity changed")
							}
							if !reflect.DeepEqual(r, before[i]) {
								changed++
								if r.Kind != "host" || r.ID != chosen || !strings.Contains(string(r.Payload), marker) {
									t.Fatalf("other record changed (kind %s)", r.Kind)
								}
								applied = true
							}
						}
						if applied == keysOnly || (keysOnly && changed != 0) || (!keysOnly && changed != 1) {
							t.Fatalf("record comparison: changed=%d", changed)
						}
						shown := false
						for _, h := range s.hosts {
							if h.Label == marker {
								shown = true
							}
						}
						if shown != applied {
							t.Fatal("in-memory host disagrees with saved record")
						}
						if !slices.Equal(excluded, s.syncScope.excludedCopy()) || s.sync.etag != "unchanged" || !s.sync.last.Equal(stamp) || s.sync.working || s.sync.holdBack || s.sync.timer != nil || len(w.configs) != 0 || len(s.sessions) != 0 || deny.n.Load() != 0 {
							t.Fatal("selection, progress, or network guard failed")
						}
						t.Logf("case=partial keysOnly=%t long=%t initial=%s current=%s full-paint-fragments=%d reason-current=%t literal-intact=true records-changed=%d progress-intact=true net=0", keysOnly, long, pair[0], lang, fragments, run == want, changed)
						if run != want {
							t.Error("partial reason remained in previous language")
						}
					}
				})
			}
		}
	}
}

func TestReview4641ErrorOrigins(t *testing.T) {
	deny := rev4641Offline(t)
	for _, name := range []string{"dav", "s3", "gist", "repo", "vault-absent", "db-restore", "db-merge", "sessions", "versionless", "literal", "vault-partial"} {
		t.Run(name, func(t *testing.T) {
			w, o := newWorld(t)
			s := newTestState(t, o)
			s.setLanguage(i18n.English)
			stamp := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			s.sync = syncState{url: "https://fixture.invalid/test", manual: true, etag: "unchanged", last: stamp}
			s.syncDelay = time.Hour
			defer s.stopSyncTimer()
			switch name {
			case "s3":
				s.sync.kind = syncS3
				s.sync.s3 = s3Settings{endpoint: "https://fixture.invalid", bucket: "example"}
			case "gist":
				s.sync.kind = syncGist
			case "repo":
				s.sync.kind = syncRepofile
				s.sync.repofile.repository = "example/repo"
			}
			rev4641Page(s)
			s.status = "quiet status control"
			status := s.status
			quiet := false
			literal := i18n.For(i18n.Russian).Tools.BackupErrTooNew
			switch name {
			case "dav", "s3", "gist", "repo", "vault-absent":
				quiet = true
				v := s.secrets.vault
				if name == "vault-absent" {
					s.secrets.vault = nil
				}
				s.sync.manual = false
				s.autoSync()
				s.secrets.vault = v
				s.sync.manual = true
			case "db-restore", "db-merge":
				st := s.persisted.store
				s.persisted.store = nil
				if name == "db-restore" {
					s.finishSyncRestore(s.syncEpoch, backup.Document{Format: configFormat}, "must-not-commit", nil, false, backup.Document{})
					s.drainAI()
				} else {
					_, e := s.mergeRemote(backup.Document{Format: configFormat}, false)
					if e == nil {
						t.Fatal("missing DB did not fail")
					}
					s.syncFailed(e)
				}
				s.persisted.store = st
			case "sessions":
				s.sessions = []Session{{}}
				_, e := s.applyBackupScopeRestamp(backup.Document{Format: configFormat}, s.syncScope, false)
				s.sessions = nil
				if e == nil {
					t.Fatal("active-session apply did not fail")
				}
				s.syncFailed(e)
			case "versionless":
				if msg := s.runSyncRestore(&plainStore{}, "synthetic password", s.syncEpoch, "older"); msg != "" {
					t.Fatal("versionless fixture did not start")
				}
				waitUntil(t, s, "versionless result", func() bool { return !s.sync.working })
			case "literal":
				s.syncFailed(errors.New(literal))
			case "vault-partial":
				rev4641VaultFailure(s)
			}
			if quiet && s.status != status {
				t.Fatal("quiet login overwrote preexisting status text")
			}
			for _, lang := range []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese, i18n.English} {
				s.setLanguage(lang)
				m := s.messages.Tools
				reason := ""
				switch name {
				case "dav":
					reason = m.SyncErrFields
				case "s3":
					reason = m.S3ErrFields
				case "gist":
					reason = m.GistErrFields
				case "repo":
					reason = m.RepofileErrFields
				case "vault-absent":
					reason = m.SyncErrNeedsVault
				case "db-restore", "db-merge":
					reason = m.SyncErrNoStore
				case "sessions":
					reason = m.BackupErrSessions
				case "versionless":
					reason = m.SyncErrVersionsUnavailable
				case "literal":
					reason = literal
				case "vault-partial":
					reason = fmt.Sprintf(m.BackupSecretsFailedFmt, s.messages.VaultKeyLost)
				}
				_, model := s.syncTexts()
				want := fmt.Sprintf(m.SyncRunFailedFmt, reason)
				n := rev4641Paint(t, s, model)
				if s.sync.working || s.sync.etag != "unchanged" || !s.sync.last.Equal(stamp) || len(w.configs) != 0 || deny.n.Load() != 0 {
					t.Fatal("progress or network guard failed")
				}
				if quiet && s.status != status && s.status != s.messages.StatusReadyIdle {
					t.Fatal("unexpected post-switch status")
				}
				t.Logf("case=%s locale=%s model-paint-fragments=%d reason-current=%t progress-intact=true net=0", name, lang, n, model == want)
				if model != want {
					t.Error("painted/model reason not expected for language")
				}
			}
		})
	}
}

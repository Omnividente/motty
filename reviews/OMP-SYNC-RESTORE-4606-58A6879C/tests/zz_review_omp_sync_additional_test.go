package workbench

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"motty/internal/backup"
	"motty/internal/i18n"
)

// Read only the painted synchronization row adjacent to its actionable control.
// The partial-restore diagnostic contains the fixture's temporary path; never log it.
func reviewOMPAdditionalSyncRow(t *testing.T, state *State) string {
	t.Helper()
	var c gfx.Canvas
	state.Paint(&c, gfx.Size{Width: 2200, Height: 1600})
	action, ok := hitByID(&c, hitSyncNow)
	if !ok || action.Disabled || state.sync.working {
		t.Fatal("sync action missing or pending after failure")
	}
	var row *gfx.Text
	for _, v := range c.Texts() {
		if v.Value == state.messages.Tools.SyncRunRow && v.Bounds.Y > action.Bounds.Y-110 && v.Bounds.Y < action.Bounds.Bottom()+40 && v.Bounds.X < action.Bounds.X {
			q := v
			row = &q
		}
	}
	if row == nil {
		t.Fatal("sync row missing")
	}
	var parts []gfx.Text
	for _, v := range c.Texts() {
		if v.Bounds.X >= row.Bounds.X-1 && v.Bounds.X <= row.Bounds.X+1 && v.Bounds.Y > row.Bounds.Y+1 && v.Bounds.Y < action.Bounds.Bottom()+100 {
			parts = append(parts, v)
		}
	}
	sort.SliceStable(parts, func(i, j int) bool { return parts[i].Bounds.Y < parts[j].Bounds.Y })
	var words []string
	for _, p := range parts {
		words = append(words, p.Value)
	}
	return strings.Join(strings.Fields(strings.Join(words, " ")), " ")
}
func reviewOMPAdditionalNormalized(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// This fixture starts from a fresh synthetic configuration. It rejects all HTTP
// requests, uses a fake SSH dialer, and never opens a real service or backup file.
func TestReviewOMPSyncFailureAdditionalControls(t *testing.T) {
	var requests atomic.Int32
	old := http.DefaultTransport
	http.DefaultTransport = reviewSyncNoHTTP{&requests}
	t.Cleanup(func() { http.DefaultTransport = old })
	// Real password rejection from a tiny in-memory encrypted synthetic backup.
	sealed, err := backup.Seal(backup.Document{Format: configFormat}, strings.Repeat("x", 16))
	if err != nil {
		t.Fatal("synthetic seal failed")
	}
	invalid, wrong := backup.Open(sealed, strings.Repeat("y", 16))
	if !errors.Is(wrong, backup.ErrWrongPassword) {
		t.Fatal("no wrong-password sentinel")
	}
	// Positive control: the correct synthetic password opens the same envelope
	// and returns only the format marker. Neither document is applied here.
	valid, err := backup.Open(sealed, strings.Repeat("x", 16))
	if err != nil || valid.Format != configFormat || len(valid.Records) != 0 || len(valid.Secrets) != 0 {
		t.Fatal("synthetic envelope positive control failed")
	}
	for _, pair := range [][2]i18n.Language{{i18n.English, i18n.Russian}, {i18n.Russian, i18n.English}} {
		from, to := pair[0], pair[1]
		t.Run(from.String()+"-to-"+to.String(), func(t *testing.T) {
			w, o := newWorld(t)
			s := newTestState(t, o)
			s.setLanguage(from)
			const address = "https://dav.example.invalid/backups"
			const tag = "test-prior"
			last := time.Date(2026, 12, 24, 9, 1, 2, 0, time.UTC)
			s.sync = syncState{url: address, manual: true, etag: tag, last: last}
			s.Click(hitSettings)
			s.selectSettingsCategory(settingsBackup)
			s.selectSettingsTab(settingsTabBackupSync)
			before, err := s.store().Records()
			if err != nil {
				t.Fatal("load fixture records failed")
			}
			check := func(stage, reason string) {
				t.Helper()
				want := reviewOMPAdditionalNormalized(fmt.Sprintf(s.messages.Tools.SyncRunFailedFmt, reason))
				got := reviewOMPAdditionalSyncRow(t, s)
				// Never log arbitrary error contents; the expected reasons here
				// are catalog strings from the explicitly synthetic fixture.
				equal := want == got
				t.Logf("%s locale=%s row-equals-expected=%v", stage, s.language, equal)
				if !equal {
					t.Errorf("%s painted reason does not follow expected language or literal", stage)
				}
				after, err := s.store().Records()
				if err != nil || !reflect.DeepEqual(before, after) || s.sync.url != address || s.sync.etag != tag || !s.sync.last.Equal(last) || s.sync.timer != nil || len(w.configs) != 0 || len(s.sessions) != 0 || requests.Load() != 0 || s.sync.holdBack {
					t.Fatal("failure changed fixture records/target/progress or performed I/O")
				}
			}
			// A restore and a background merge/test failure reach different
			// production completion branches; both should preserve typed provenance.
			s.finishSyncRestore(s.syncEpoch, invalid, "unused", wrong, false, backup.Document{})
			check("restore-password-source", i18n.For(from).Tools.BackupErrWrong)
			s.setLanguage(to)
			check("restore-password-target", i18n.For(to).Tools.BackupErrWrong)
			s.setLanguage(from)
			s.syncFailed(wrong)
			check("sync-password-source", i18n.For(from).Tools.BackupErrWrong)
			s.setLanguage(to)
			check("sync-password-target", i18n.For(to).Tools.BackupErrWrong)
			literal := i18n.For(to).Tools.BackupErrWrong
			s.finishSyncRestore(s.syncEpoch, backup.Document{}, "unused", errors.New(literal), false, backup.Document{})
			check("literal-source", literal)
			s.setLanguage(from)
			check("literal-target", literal)
			t.Logf("checks: synthetic real password open/reject; unchanged records=%d; HTTP=%d fake-SSH=%d", len(before), requests.Load(), len(w.configs))
		})
	}
}

// Reproduce the actual partial-restore arm of the stock test (a directory in
// place of known_hosts) with an observable synthetic host label update.
// The record may be applied before the known-hosts step fails; success must
// not be displayed or advance server progress. No secret or user record used.
func TestReviewOMPSyncPartialRestore(t *testing.T) {
	var requests atomic.Int32
	old := http.DefaultTransport
	http.DefaultTransport = reviewSyncNoHTTP{&requests}
	t.Cleanup(func() { http.DefaultTransport = old })
	for _, pair := range [][2]i18n.Language{{i18n.English, i18n.Russian}, {i18n.Russian, i18n.English}} {
		from, to := pair[0], pair[1]
		t.Run(from.String()+"-to-"+to.String(), func(t *testing.T) {
			w, o := newWorld(t)
			o.KnownHostsPath = t.TempDir()
			s := newTestState(t, o)
			s.setLanguage(from)
			last := time.Date(2026, 12, 24, 9, 1, 2, 0, time.UTC)
			s.sync = syncState{url: "https://dav.example.invalid/backups", manual: true, etag: "test-prior", last: last, working: true}
			s.syncScope = newSyncScope(syncCategories[:]).toggled(syncCategoryHosts).toggled(syncCategoryKnownHosts)
			s.Click(hitSettings)
			s.selectSettingsCategory(settingsBackup)
			s.selectSettingsTab(settingsTabBackupSync)
			before, err := s.store().Records()
			if err != nil {
				t.Fatal("load fixture records failed")
			}
			doc := backup.Document{Format: configFormat, Records: before, KnownHosts: "# synthetic restored trust records"}
			const marker = "synthetic partial-restore label"
			var chosen string
			for i, rec := range doc.Records {
				if rec.Kind != "host" || rec.Deleted {
					continue
				}
				var wrapper recordPayload
				if json.Unmarshal(rec.Payload, &wrapper) != nil {
					t.Fatal("decode fixture host wrapper")
				}
				var fields map[string]json.RawMessage
				if json.Unmarshal(wrapper.Data, &fields) != nil {
					t.Fatal("decode fixture host")
				}
				label, _ := json.Marshal(marker)
				fields["label"] = label
				wrapper.Data, err = json.Marshal(fields)
				if err != nil {
					t.Fatal("encode fixture host")
				}
				doc.Records[i].Payload, err = json.Marshal(wrapper)
				if err != nil {
					t.Fatal("encode fixture host wrapper")
				}
				chosen = rec.ID
				break
			}
			if chosen == "" {
				t.Fatal("no synthetic host record")
			}
			for _, h := range s.hosts {
				if h.Label == marker {
					t.Fatal("marker already present")
				}
			}
			s.finishSyncRestore(s.syncEpoch, doc, "unused-new-tag", nil, false, backup.Document{})
			s.drainAI()
			// The application status is the exact current failure's reason; it
			// includes an OS-generated temporary path and must not be logged.
			reason := s.status
			srcPrefix := strings.SplitN(i18n.For(from).Tools.BackupFailedFmt, "%s", 2)[0]
			targetPrefix := strings.SplitN(i18n.For(to).Tools.BackupFailedFmt, "%s", 2)[0]
			if !strings.Contains(reason, "knownhosts:") || !strings.HasPrefix(reason, srcPrefix) || srcPrefix == targetPrefix {
				t.Fatal("did not reach partial known-hosts failure")
			}
			checks := func() {
				t.Helper()
				if s.sync.etag != "test-prior" || !s.sync.last.Equal(last) || s.sync.working || s.sync.holdBack || s.sync.timer != nil || requests.Load() != 0 || len(w.configs) != 0 || len(s.sessions) != 0 {
					t.Fatal("partial failure reported success/advanced progress or performed I/O")
				}
				updated, err := s.store().Records()
				if err != nil {
					t.Fatal("load fixture partial result")
				}
				applied := false
				for _, rec := range updated {
					if rec.Kind == "host" && rec.ID == chosen && strings.Contains(string(rec.Payload), marker) {
						applied = true
					}
				}
				shown := false
				for _, h := range s.hosts {
					if h.Label == marker {
						shown = true
					}
				}
				if !applied || !shown {
					t.Fatal("no observable partial application of synthetic record")
				}
			}
			checks()
			wantSource := reviewOMPAdditionalNormalized(fmt.Sprintf(i18n.For(from).Tools.SyncRunFailedFmt, reason))
			if reviewOMPAdditionalSyncRow(t, s) != wantSource {
				t.Fatal("source row did not display complete partial failure")
			}
			s.setLanguage(to)
			wantLiteral := reviewOMPAdditionalNormalized(fmt.Sprintf(i18n.For(to).Tools.SyncRunFailedFmt, reason))
			wantLocalized := reviewOMPAdditionalNormalized(fmt.Sprintf(i18n.For(to).Tools.SyncRunFailedFmt, targetPrefix+strings.TrimPrefix(reason, srcPrefix)))
			got := reviewOMPAdditionalSyncRow(t, s)
			literal, localized := got == wantLiteral, got == wantLocalized
			if !literal && !localized {
				t.Fatal("switched row lost the partial failure or changed its detail")
			}
			checks()
			t.Logf("partial source=%s target=%s row-reason-source-prefix=%v row-reason-target-prefix=%v actual-host-record-applied=true no-false-success=true unchanged-ETag/time=true detail-preserved=true HTTP=%d fake-SSH=%d", from, to, literal, localized, requests.Load(), len(w.configs))
		})
	}
}

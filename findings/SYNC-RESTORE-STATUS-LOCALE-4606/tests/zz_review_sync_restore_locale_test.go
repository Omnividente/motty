package workbench

import (
	"errors"
	"fmt"
	"net/http"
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

// No server/client/backup file is used. Even an unexpected default HTTP
// request is rejected before dialing. Only the ordinary temporary fixture
// profile and the normal Settings choices persist anything.
type reviewSyncNoHTTP struct{ count *atomic.Int32 }

func (r reviewSyncNoHTTP) RoundTrip(*http.Request) (*http.Response, error) {
	r.count.Add(1)
	return nil, errors.New("unexpected test request")
}
func TestReviewSyncRestoreFailureLanguage(t *testing.T) {
	var requests atomic.Int32
	old := http.DefaultTransport
	http.DefaultTransport = reviewSyncNoHTTP{&requests}
	t.Cleanup(func() { http.DefaultTransport = old })
	for _, pair := range [][2]i18n.Language{{i18n.English, i18n.Russian}, {i18n.Russian, i18n.English}} {
		from, to := pair[0], pair[1]
		t.Run(from.String()+"-to-"+to.String(), func(t *testing.T) {
			w, o := newWorld(t)
			o = withSystemLanguages(o, from.String())
			o.Group = NewGroup()
			const address = "https://dav.example.invalid/backups"
			const tag = "test-previous"
			last := time.Date(2026, 12, 24, 9, 1, 2, 0, time.UTC)
			a := newTestState(t, o)
			a.sync = syncState{url: address, path: defaultSyncPath, manual: true, etag: tag, last: last}
			if !a.saveResult() {
				t.Fatal("synthetic setup did not persist")
			}
			o.WindowID = 2
			b := newTestState(t, o)
			if a.language != from || b.language != from || !a.sync.configured() || b.sync.url != address {
				t.Fatal("initial synthetic setup guard")
			}
			a.Click(hitSettings)
			a.selectSettingsCategory(settingsBackup)
			a.selectSettingsTab(settingsTabBackupSync)
			b.Click(hitSettings)
			b.selectSettingsCategory(settingsGeneral)
			check := func(stage string) {
				t.Helper()
				if a.sync.url != address || a.sync.etag != tag || !a.sync.last.Equal(last) || len(a.sessions) != 0 || len(w.configs) != 0 || requests.Load() != 0 || a.sync.timer != nil {
					t.Fatalf("%s changed account/time or started work", stage)
				}
			}
			sw := func(l i18n.Language) {
				t.Helper()
				clickSettingsChoice(t, b, b.settingsLanguageLabel(l))
				if a.language != l || b.language != l || a.settingsCategory != settingsBackup || a.settingsSubTab() != settingsTabBackupSync {
					t.Fatalf("language/ordinary page guard %s %s cat=%d tab=%d", a.language, b.language, a.settingsCategory, a.settingsSubTab())
				}
			}
			// Locate the actual settings row relative to its actionable control;
			// never accept the separate status line or model's cached string.
			paint := func(stage, want string, working bool) {
				t.Helper()
				var c gfx.Canvas
				a.Paint(&c, gfx.Size{Width: 2200, Height: 1600})
				m := a.messages.Tools
				action, ok := hitByID(&c, hitSyncNow)
				if !ok || action.Disabled != working || a.sync.working != working {
					t.Fatalf("%s settings action missing or wrong state", stage)
				}
				var label *gfx.Text
				for _, v := range c.Texts() {
					if v.Value == m.SyncRunRow && v.Bounds.Y > action.Bounds.Y-110 && v.Bounds.Y < action.Bounds.Bottom()+40 && v.Bounds.X < action.Bounds.X {
						q := v
						label = &q
					}
				}
				if label == nil {
					t.Fatalf("%s cannot locate Sync row title %q action=%+v", stage, m.SyncRunRow, action.Bounds)
				}
				var parts []gfx.Text
				for _, v := range c.Texts() {
					if v.Bounds.X >= label.Bounds.X-1 && v.Bounds.X <= label.Bounds.X+1 && v.Bounds.Y > label.Bounds.Y+1 && v.Bounds.Y < action.Bounds.Bottom()+100 {
						parts = append(parts, v)
					}
				}
				sort.SliceStable(parts, func(i, j int) bool { return parts[i].Bounds.Y < parts[j].Bounds.Y })
				var lines []string
				for _, p := range parts {
					lines = append(lines, p.Value)
				}
				got := strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
				t.Logf("%s locale=%s row=%q painted=%q expected=%q working=%v last=%s", stage, a.language, label.Value, got, want, working, a.sync.last.UTC().Format(time.RFC3339))
				if got != want {
					t.Errorf("%s settings row mismatch: got %q; want %q", stage, got, want)
				}
				check(stage)
			}
			// In-flight status is an unaffected positive control, including switch.
			a.sync.working = true
			paint("progress-source", i18n.For(from).Tools.SyncWorking, true)
			sw(to)
			paint("progress-target", i18n.For(to).Tools.SyncWorking, true)
			sw(from)
			records, err := a.store().Records()
			if err != nil {
				t.Fatal(err)
			}
			hostIDs := func() []uint32 {
				var out []uint32
				for _, h := range a.hosts {
					out = append(out, h.ID)
				}
				return out
			}
			beforeHosts := hostIDs()
			// Only the unsupported-document arm of the stock fixture. It returns
			// before applying a single record; never exercise a partial/successful restore.
			a.finishSyncRestore(a.syncEpoch, backup.Document{Format: configFormat + 1}, "unused-tag", nil, false, backup.Document{})
			a.drainAI()
			after, err := a.store().Records()
			if err != nil || !reflect.DeepEqual(records, after) || !slices.Equal(beforeHosts, hostIDs()) || a.sync.holdBack || a.sync.working {
				t.Fatal("future-format rejection changed store, hosts, or progress")
			}
			failText := func(l i18n.Language, reason string) string {
				return fmt.Sprintf(i18n.For(l).Tools.SyncRunFailedFmt, reason)
			}
			paint("future-source", failText(from, i18n.For(from).Tools.BackupErrTooNew), false)
			sw(to)
			paint("future-target", failText(to, i18n.For(to).Tools.BackupErrTooNew), false)
			if !slices.Equal(beforeHosts, hostIDs()) {
				t.Fatal("language change altered host IDs")
			}
			// Supersede the typed reason with an unrelated opaque service error
			// deliberately spelled just like the current translation. Never relabel it.
			raw := i18n.For(to).Tools.BackupErrTooNew
			a.finishSyncRestore(a.syncEpoch, backup.Document{}, "unused-raw", errors.New(raw), false, backup.Document{})
			paint("raw-unchanged", failText(to, raw), false)
			sw(from)
			paint("raw-after-switch", failText(from, raw), false)
			// Disable automatic sync via the real control; prepare the opposite setting
			// only so the click goes in the non-scheduling direction.
			a.sync.manual = false
			a.Click(hitSyncAuto)
			if !a.sync.manual {
				t.Fatal("clear control did not turn auto sync off")
			}
			sw(to)
			paint("cleared-after-switch", fmt.Sprintf(i18n.For(to).Tools.SyncRunLastFmt, last.Local().Format("2006-01-02 15:04")), false)
			t.Logf("guards: records unchanged across rejection (%d), same %d host IDs, prior ETag/time intact, HTTP requests=%d, fake SSH dials=%d", len(records), len(beforeHosts), requests.Load(), len(w.configs))
		})
	}
}

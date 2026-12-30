package workbench

import (
	"context"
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
	"motty/internal/configstore"
	"motty/internal/gist"
)

// Stock cross-window conflict/reload seam, with synthetic restore completions.
// No sync button, connection test, remote request, or successful restore.
func TestReviewSyncTargetFailureIsolation(t *testing.T) {
	var requests atomic.Int32
	old := http.DefaultTransport
	http.DefaultTransport = reviewSyncNoHTTP{&requests}
	t.Cleanup(func() { http.DefaultTransport = old })
	a, opts := repositorySyncTestState(t)
	// Select only synthetic notes so a current future-format result reaches the
	// version gate; manual mode and the rejecting transport still prevent I/O.
	a.syncScope = a.syncScope.toggled(syncCategoryNotes)
	a.sync = syncState{id: "a", kind: syncGist, gist: gistSettings{provider: gist.GitHub}, manual: true}
	b := syncState{id: "b", kind: syncGist, gist: gistSettings{provider: gist.GitHub}, manual: true, etag: "test-b", last: time.Date(2026, 12, 24, 9, 1, 2, 0, time.UTC)}
	a.syncInactive = []syncState{b}
	if !a.saveResult() {
		t.Fatal("synthetic setup did not persist")
	}
	o := newTestState(t, opts)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	o.cancelSync = cancel
	o.sync.working = true
	oldEpoch := o.syncEpoch
	if err := a.commitSyncTargets(b, []syncState{a.sync}, nil); err != nil {
		t.Fatal(err)
	}
	o.sync.gist.id = "test-stale"
	if !errors.Is(o.saveWithResult(), configstore.ErrConflict) || ctx.Err() == nil || o.syncEpoch == oldEpoch || o.sync.id != "b" || o.sync.gist.id != "" || o.sync.working {
		t.Fatal("stock stale-writer gate")
	}
	o.Click(hitSettings)
	o.selectSettingsCategory(settingsBackup)
	o.selectSettingsTab(settingsTabBackupSync)
	currentEpoch := o.syncEpoch
	rec, err := o.store().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(o.sessions) != 0 || !o.sync.manual || o.syncScope.empty() {
		t.Fatal("fixture setup")
	}
	same := func() {
		t.Helper()
		after, err := o.store().Records()
		if err != nil || !reflect.DeepEqual(rec, after) || o.sync.id != b.id || o.sync.etag != b.etag || !o.sync.last.Equal(b.last) || o.syncEpoch != currentEpoch || len(o.syncInactive) != 1 || o.syncInactive[0].id != "a" || len(o.sessions) != 0 || o.sync.timer != nil || requests.Load() != 0 || o.sync.holdBack {
			t.Fatal("changed target/progress/records or started work")
		}
	}
	paint := func(stage, want string, working bool) {
		t.Helper()
		var c gfx.Canvas
		o.Paint(&c, gfx.Size{Width: 2200, Height: 1600})
		hit, ok := hitByID(&c, hitSyncNow)
		if !ok || hit.Disabled != working || o.sync.working != working {
			t.Fatalf("%s action state", stage)
		}
		var row *gfx.Text
		for _, v := range c.Texts() {
			if v.Value == o.messages.Tools.SyncRunRow && v.Bounds.Y > hit.Bounds.Y-110 && v.Bounds.Y < hit.Bounds.Bottom()+40 && v.Bounds.X < hit.Bounds.X {
				u := v
				row = &u
			}
		}
		if row == nil {
			t.Fatalf("%s row missing", stage)
		}
		var parts []gfx.Text
		for _, v := range c.Texts() {
			if v.Bounds.X >= row.Bounds.X-1 && v.Bounds.X <= row.Bounds.X+1 && v.Bounds.Y > row.Bounds.Y+1 && v.Bounds.Y < hit.Bounds.Bottom()+100 {
				parts = append(parts, v)
			}
		}
		sort.SliceStable(parts, func(i, j int) bool { return parts[i].Bounds.Y < parts[j].Bounds.Y })
		var words []string
		for _, p := range parts {
			words = append(words, p.Value)
		}
		got := strings.Join(strings.Fields(strings.Join(words, " ")), " ")
		if got != want {
			t.Fatalf("%s: got %q; want %q", stage, got, want)
		}
		same()
		t.Logf("%s row=%q working=%v target=B unchanged-records=true intercepted-http=%d", stage, got, working, requests.Load())
	}
	m := o.messages.Tools
	beforeErr, beforeStatus := o.sync.err, o.status
	bCtx, bCancel := context.WithCancel(context.Background())
	t.Cleanup(bCancel)
	o.cancelSync = bCancel
	staleGuard := func() {
		t.Helper()
		if o.sync.err != beforeErr || o.status != beforeStatus || o.cancelSync == nil || bCtx.Err() != nil {
			t.Fatal("stale completion changed B failure, notification, or request ownership")
		}
	}
	o.sync.working = true
	paint("B-progress", m.SyncWorking, true)
	future := backup.Document{Format: configFormat + 1}
	o.finishSyncRestore(oldEpoch, future, "unused", nil, false, backup.Document{})
	o.drainAI()
	staleGuard()
	paint("late-A-future", m.SyncWorking, true)
	o.finishSyncRestore(oldEpoch, backup.Document{}, "unused", errors.New(m.BackupErrTooNew), false, backup.Document{})
	staleGuard()
	paint("late-A-literal", m.SyncWorking, true)
	o.finishSyncRestore(currentEpoch, future, "unused", nil, false, backup.Document{})
	o.drainAI()
	paint("current-B-future", fmt.Sprintf(m.SyncRunFailedFmt, m.BackupErrTooNew), false)
	o.sync.working = true
	o.finishSyncRestore(currentEpoch, backup.Document{}, "unused", errors.New("synthetic-B-literal"), false, backup.Document{})
	paint("current-B-literal", fmt.Sprintf(m.SyncRunFailedFmt, "synthetic-B-literal"), false)
}

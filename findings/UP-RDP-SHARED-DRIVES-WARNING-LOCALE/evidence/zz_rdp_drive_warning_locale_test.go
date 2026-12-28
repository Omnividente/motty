package workbench

import (
	"fmt"
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Match the actual consecutive painted text runs, allowing whitespace at wrapping
// boundaries. Never substitute catalog text for missing rendered text.
func driveWarningRuns(snap app.Snapshot, value string) []int {
	target := strings.Join(strings.Fields(value), "")
	for start := range snap.Texts {
		var got string
		for i := start; i < len(snap.Texts); i++ {
			got += strings.Join(strings.Fields(snap.Texts[i].Value), "")
			if !strings.HasPrefix(target, got) {
				break
			}
			if got == target {
				var result []int
				for k := start; k <= i; k++ {
					result = append(result, k)
				}
				return result
			}
		}
	}
	return nil
}

func driveWarningContained(outer, inner gfx.Rect) bool {
	const tol = float32(1)
	return inner.X >= outer.X-tol && inner.Y >= outer.Y-tol &&
		inner.X+inner.Width <= outer.X+outer.Width+tol && inner.Y+inner.Height <= outer.Y+outer.Height+tol
}

func driveWarningTextFits(snap app.Snapshot, i int) bool {
	r := snap.Texts[i]
	if i >= len(snap.TextWidths) {
		return false
	}
	natural := snap.TextWidths[i]
	extent := r.Bounds
	extent.Width = natural
	if natural <= 0 || natural > r.Bounds.Width+1 ||
		!driveWarningContained(gfx.Rect{Width: float32(snap.Width), Height: float32(snap.Height)}, extent) ||
		(r.HasClip && !driveWarningContained(r.ClipOf, extent)) {
		return false
	}
	for _, label := range snap.Labels {
		if label.Value == r.Value && label.Bounds == r.Bounds {
			return !label.Clipped || driveWarningContained(label.Clip, extent)
		}
	}
	return false
}

// The available drive mask deliberately replaces platform enumeration, as in
// TestRDPDriveSelection. No drive/device is resolved or opened, no connection
// or host is created. Only the live production RDP form and in-memory model
// serialization are exercised.
func TestRDPSharedDriveWarningLocale(t *testing.T) {
	locales := []struct {
		lang i18n.Language
		want string
	}{
		{i18n.English, "Share drives (remote read and write access to the entire drive)"},
		{i18n.Russian, "Общие диски (удалённое чтение и запись на всём диске)"},
		{i18n.Chinese, "共享本地驱动器（远端可读写整盘）"},
		{i18n.TraditionalChinese, "共用本機磁碟機（遠端可讀寫整個磁碟）"},
	}
	for _, loc := range locales {
		for _, width := range []int{1400, 760} {
			t.Run(fmt.Sprintf("%s/%d", loc.lang, width), func(t *testing.T) {
				world, opts := newWorld(t)
				state := newTestState(t, opts)
				state.setLanguage(loc.lang)
				state.openHostDialog()
				state.chooseHostConnection(connectionRDP)
				e := &state.editor
				e.availableDrives = parseDriveLetters("CDE")
				if e.sharedDrives != 0 || e.toggleSharedDrive(hitSharedDrives.At(25)) {
					t.Fatal("default or unavailable drive selected")
				}
				hostsBefore, sessionsBefore, dialsBefore := len(state.hosts), len(state.sessions), len(world.configs)
				view := openWorkbenchHeadless(t, state)
				if err := view.Resize(width, 900); err != nil {
					t.Fatal(err)
				}
				if err := view.Rest(); err != nil {
					t.Fatal(err)
				}
				tabTo(t, view, hitSharedDrives.At(3))
				if err := view.Rest(); err != nil {
					t.Fatal(err)
				}
				snap := view.Snapshot()
				if snap.Width != width {
					t.Fatalf("viewport width=%d want %d", snap.Width, width)
				}
				actual := state.messages.Desktop.SharedDrives
				runs := driveWarningRuns(snap, actual)
				if len(runs) == 0 {
					t.Fatalf("drive caption missing from production paint: %q", actual)
				}
				// If focus reveals only the row, use the actual scroll route to place
				// the preceding caption and row together in the viewport.
				viewRect := e.form.viewport
				captionTop := snap.Texts[runs[0]].Bounds.Y
				if captionTop < viewRect.Y+2 || captionTop > viewRect.Y+viewRect.Height-100 {
					delta := captionTop - (viewRect.Y + 20)
					if err := view.Scroll(gfx.ScrollEvent{X: viewRect.X + 20, Y: viewRect.Y + 20, DeltaY: delta, Precise: true}); err != nil {
						t.Fatal(err)
					}
					if err := view.Rest(); err != nil {
						t.Fatal(err)
					}
					snap = view.Snapshot()
					runs = driveWarningRuns(snap, actual)
					if len(runs) == 0 {
						t.Fatal("caption disappeared after scroll")
					}
				}
				folder := state.messages.Desktop.SharedFolder
				folderRuns := driveWarningRuns(snap, folder)
				folderVisible := len(folderRuns) > 0
				for _, i := range folderRuns {
					folderVisible = folderVisible && driveWarningTextFits(snap, i)
				}
				t.Logf("viewport %dx%d form=%v caption=%q lines=%d; separate folder field=%q drawn-complete=%t", snap.Width, snap.Height, e.form.viewport, actual, len(runs), folder, folderVisible)
				var firstDrive gfx.Hit
				for _, letter := range "CDE" {
					hit, ok := hitByIDSnapshot(snap.Hits, hitSharedDrives.At(int(letter-'A')))
					if !ok || hit.Label != string(letter)+":" || hit.Checked || hit.Disabled || hit.Bounds.Width <= 0 {
						t.Fatalf("default control %c: %+v found=%t", letter, hit, ok)
					}
					if letter == 'C' {
						firstDrive = hit
					}
					t.Logf("drive %s checked=%t hit=%v", hit.Label, hit.Checked, hit.Bounds)
				}
				if snap.Texts[runs[len(runs)-1]].Bounds.Bottom() > firstDrive.Bounds.Y+1 {
					t.Error("caption overlaps drive controls")
				}
				t.Run("copy", func(t *testing.T) {
					// Compare actual complete painted caption to the intended locale,
					// including the actor and whole-drive read/write scope.
					if actual != loc.want {
						t.Errorf("painted copy %q want %q", actual, loc.want)
					}
					if len(driveWarningRuns(snap, loc.want)) == 0 {
						t.Error("expected complete caption not painted")
					}
				})
				t.Run("fit", func(t *testing.T) {
					for _, i := range runs {
						r := snap.Texts[i]
						t.Logf("run %q natural=%.2f allocated=%.2f bounds=%v clip=%v full=%t", r.Value, snap.TextWidths[i], r.Bounds.Width, r.Bounds, r.ClipOf, driveWarningTextFits(snap, i))
						if !driveWarningTextFits(snap, i) {
							t.Errorf("caption run not fully drawn: %q", r.Value)
						}
					}
				})
				t.Run("selection", func(t *testing.T) {
					// Use genuine key and pointer actions on synthetic drive controls.
					tabTo(t, view, hitSharedDrives.At(3))
					if err := view.Keys("space"); err != nil {
						t.Fatal(err)
					}
					if err := view.ClickLabel("C:"); err != nil {
						t.Fatal(err)
					}
					h := e.host(1)
					if h.SharedDrives.letters() != "CD" {
						t.Fatalf("selection %q want CD", h.SharedDrives.letters())
					}
					saved := savedHostFromHost(h)
					var loaded Host
					if !loaded.applyTransport(saved.savedTransport) || loaded.SharedDrives != h.SharedDrives {
						t.Fatal("selection lost in in-memory transport round trip")
					}
					if len(state.hosts) != hostsBefore || len(state.sessions) != sessionsBefore || len(world.configs) != dialsBefore {
						t.Fatal("unexpected real host/session/dial side effect")
					}
				})
			})
		}
	}
}

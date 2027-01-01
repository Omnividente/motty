package workbench

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/desktop"
	"motty/internal/i18n"
)

// Only the synthetic remote boundary is instrumented; actual toolbar hits,
// window callbacks, display placement, focus handling and releaseInput run.
type qaMonitorKeys struct {
	*monitorDesktop
	keys []desktop.KeyEvent
}

func (r *qaMonitorKeys) SendKey(k desktop.KeyEvent) error { r.keys = append(r.keys, k); return nil }

func TestQARDPSecondaryMinimize(t *testing.T) {
	for _, mode := range []string{"capturing", "released"} {
		t.Run(mode, func(t *testing.T) {
			state, session, remote, driver := monitorsState(t, false, 16)
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			state.setLanguage(i18n.Russian)
			observed := &qaMonitorKeys{monitorDesktop: remote}
			session.desk.session = observed
			var reconnect atomic.Int32
			priorDial := state.dialDesktop
			state.dialDesktop = func(ctx context.Context, r desktopRequest) (desktop.Session, error) {
				reconnect.Add(1)
				return priorDial(ctx, r)
			}
			original := driver.Frame()
			scale := driver.Monitors()[0].Scale
			if scale != 1 {
				t.Fatalf("fixture scale=%v, need 1", scale)
			}
			monitors := []app.Monitor{{ID: "primary", Width: 1920, Height: 1080, Scale: scale, Primary: true}, {ID: "side", X: -1600, Width: 1600, Height: 900, Scale: scale}}
			must(driver.SetMonitors(monitors))
			must(driver.SetFullscreenMonitor(gfx.Rect{Width: 1920, Height: 1080}))
			state.SetFullscreenMonitorControl(driver.SetFullscreenOnMonitor)
			// Same saved-transport path as the stock specific-monitor test.
			host := session.host
			host.FullscreenMonitor = "side"
			saved := savedHostFromHost(host)
			if !session.host.applyTransport(saved.savedTransport) {
				t.Fatal("restore synthetic saved transport")
			}
			sessionID := session.ID
			picture := hitTerminalList.At(int(sessionID))
			session.autoFullscreen = true
			state.enterAutoFullscreen()
			settleDesktop(t, state, driver)
			side := gfx.Rect{X: -1600, Width: 1600, Height: 900}
			assertSession := func(stage string, frame gfx.Rect, fs, min bool) {
				t.Helper()
				actual, found := state.sessionByIDPointer(sessionID)
				if !found || actual != session || state.activeSessionID != sessionID || len(state.sessions) != 1 || session.host.Protocol != protocolRDP || session.host.FullscreenMonitor != "side" || session.desk.session != observed || session.desk.ended || reconnect.Load() != 0 {
					t.Fatalf("%s session identity/preference/transport changed", stage)
				}
				if driver.Frame() != frame || driver.Fullscreen() != fs || session.desk.fullscreen != fs || driver.Minimized() != min || state.WindowMinimized() != min || len(remote.lastLayout()) != 0 || session.desk.span != nil {
					t.Fatalf("%s frame=%+v fullscreen=%t/%t minimized=%t/%t", stage, driver.Frame(), driver.Fullscreen(), session.desk.fullscreen, driver.Minimized(), state.WindowMinimized())
				}
				select {
				case <-remote.Done():
					t.Fatalf("%s synthetic transport closed", stage)
				default:
				}
				t.Logf("stage=%s session=%d sameTransport=true display=side frame=(%.0f,%.0f %.0fx%.0f) fullscreen=%t minimized=%t extraDials=%d", stage, sessionID, frame.X, frame.Y, frame.Width, frame.Height, fs, min, reconnect.Load())
			}
			assertSession("entered", side, true, false)
			if mode == "released" {
				clickDesktopBar(t, driver, state, hitDesktopCapture)
				if !session.desk.released {
					t.Fatal("failed to release keyboard")
				}
			}
			if mode == "capturing" {
				state.Key(gfx.KeyEvent{Target: picture, Key: gfx.KeyControlLeft})
				if len(observed.keys) != 1 || !observed.keys[0].Down || observed.keys[0].Key != desktop.KeyControl || len(session.desk.held) != 1 {
					t.Fatalf("Ctrl down not recorded: %+v", observed.keys)
				}
			}
			unpinDesktopBar(t, driver, state)
			moveDesktopPointer(t, driver, state, 700, 450)
			if barShown(t, driver) {
				t.Fatal("unpinned toolbar stayed exposed")
			}
			marker := state.desktopBar.marker
			moveDesktopPointer(t, driver, state, marker.X+marker.Width/2, marker.Y+marker.Height/2)
			hit := hitOf(t, driver, hitDesktopBarMinimize)
			if hit.Label != "Свернуть" || hit.Disabled || hit.Bounds.Width <= 0 || hit.Bounds.Height <= 0 {
				t.Fatalf("Russian minimize hit: label=%q bounds=%v disabled=%v", hit.Label, hit.Bounds, hit.Disabled)
			}
			accessible := false
			for _, node := range driver.Accessibility() {
				if node.ID == hit.ID && node.Label == "Свернуть" {
					accessible = true
					break
				}
			}
			if !accessible {
				t.Fatal("minimize accessibility label missing")
			}
			if mode == "capturing" && len(observed.keys) != 1 {
				t.Fatal("Ctrl released before minimize")
			}
			t.Logf("action label=%q accessibility=%t markerRevealed=true capturing=%t", hit.Label, accessible, mode == "capturing")
			clickDesktopBar(t, driver, state, hitDesktopBarMinimize)
			assertSession("minimized", side, true, true)
			if len(session.desk.held) != 0 || state.desktopHoldsTheKeyboard() {
				t.Fatal("minimized desktop retained keyboard")
			}
			if mode == "capturing" && (len(observed.keys) != 2 || observed.keys[1].Down || observed.keys[1].Key != desktop.KeyControl) {
				t.Fatalf("Ctrl release incorrect: %+v", observed.keys)
			}
			must(driver.SetMinimized(false)) // simulated window-state notification, not a native taskbar click
			settleDesktopBar(t, driver, state)
			assertSession("restored", side, true, false)
			capture := mode == "capturing"
			if state.desktopHoldsTheKeyboard() != capture || (driver.Snapshot().Focused == picture) != capture || session.desk.released == capture {
				t.Fatalf("post-restore focusPicture=%t holds=%t released=%t", driver.Snapshot().Focused == picture, state.desktopHoldsTheKeyboard(), session.desk.released)
			}
			if !state.desktopBar.autoHide || barShown(t, driver) || state.desktopBar.marker != marker {
				t.Fatal("auto-hide marker changed")
			}
			if !capture && len(observed.keys) != 0 {
				t.Fatal("unexpected remote key in release control")
			}
			t.Logf("restored focusPicture=%t capture=%t remoteKeyEvents=%d held=%d markerUnchanged=true", driver.Snapshot().Focused == picture, capture, len(observed.keys), len(session.desk.held))
			state.toggleDesktopFullscreen(session)
			assertSession("exit", original, false, false)
		})
	}
}

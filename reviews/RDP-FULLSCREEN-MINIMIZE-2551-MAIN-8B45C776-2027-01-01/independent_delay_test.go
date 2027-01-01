package workbench

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/desktop"
	"motty/internal/i18n"
)

// The transport records only calls received from the real workbench. There is
// no RDP handshake, native window manager, physical keyboard or remote host.
type delayReviewDesktop struct {
	*monitorDesktop
	keys []desktop.KeyEvent
}

func (s *delayReviewDesktop) SendKey(k desktop.KeyEvent) error {
	s.keys = append(s.keys, k)
	return nil
}

func TestIndependentRDPMinimizeNotification(t *testing.T) {
	for _, mode := range []string{"capturing", "released", "unsupported", "refused"} {
		t.Run(mode, func(t *testing.T) {
			_, opt := newWorld(t)
			s := newTestState(t, opt)
			s.setLanguage(i18n.Russian)
			transport := &delayReviewDesktop{monitorDesktop: &monitorDesktop{followingDesktop: newFollowingDesktop(1280, 720, true), max: 16}}
			var dials atomic.Int32
			s.dialDesktop = func(context.Context, desktopRequest) (desktop.Session, error) { dials.Add(1); return transport, nil }
			d := desktopDriver(t, s)
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			must(d.MoveWindow(64, 32))
			oldFrame := d.Frame()
			if oldFrame.X != 64 || oldFrame.Y != 32 {
				t.Fatalf("fixture frame %+v", oldFrame)
			}
			scale := d.Monitors()[0].Scale
			must(d.SetMonitors([]app.Monitor{
				{ID: "qa-center", Width: 1920, Height: 1080, Scale: scale, Primary: true},
				{ID: "qa-left", X: -1536, Y: 120, Width: 1536, Height: 864, Scale: scale},
			}))
			var targetCalls []string
			s.SetMonitorControl(func() ([]app.Monitor, error) { return d.Monitors(), nil }, d.SetFullscreenAllMonitors)
			s.SetFullscreenMonitorControl(func(id string) error { targetCalls = append(targetCalls, id); return d.SetFullscreenOnMonitor(id) })
			addStreamHost(s, Host{Label: "RDP fixture", Address: "rdp.example", User: "fixture", Protocol: protocolRDP, FullscreenMonitor: "qa-left", DesktopScale: desktopScaleStandard})
			openHost(s)
			session, ok := s.sessionByIDPointer(s.activeSessionID)
			if !ok {
				t.Fatal("no session")
			}
			waitUntil(t, s, "the synthetic desktop picture", func() bool { return session.desk != nil && session.desk.width > 0 })
			sessionID := session.ID
			must(repaintDesktopDriver(d, s))
			clickDesktopBar(t, d, s, hitDesktopFullscreen)
			settleDesktop(t, s, d)
			side := gfx.Rect{X: -1536 / scale, Y: 120 / scale, Width: 1536 / scale, Height: 864 / scale}
			steady := func(stage string) {
				t.Helper()
				current, ok := s.sessionByIDPointer(sessionID)
				if !ok || len(s.sessions) != 1 || s.activeSessionID != sessionID || current.desk.session != transport || current.desk.ended || current.host.FullscreenMonitor != "qa-left" || dials.Load() != 1 {
					t.Fatalf("%s changed session, endpoint or target; dials=%d", stage, dials.Load())
				}
				select {
				case <-transport.Done():
					t.Fatal("original transport closed")
				default:
				}
				if !d.Fullscreen() || !current.desk.fullscreen || d.Frame() != side || !slices.Equal(targetCalls, []string{"qa-left"}) || len(transport.lastLayout()) != 0 {
					t.Fatalf("%s geometry=%+v target calls=%v", stage, d.Frame(), targetCalls)
				}
			}
			steady("entered")
			if mode == "released" {
				clickDesktopBar(t, d, s, hitDesktopCapture)
				if !session.desk.released {
					t.Fatal("release control failed")
				}
			}
			unpinDesktopBar(t, d, s)
			moveDesktopPointer(t, d, s, 700, 400)
			if barShown(t, d) {
				t.Fatal("bar did not hide")
			}
			marker := s.desktopBar.marker
			moveDesktopPointer(t, d, s, marker.X+marker.Width/2, marker.Y+marker.Height/2)
			if !barShown(t, d) {
				t.Fatal("bar did not reveal")
			}
			if mode == "unsupported" {
				s.SetMinimizeControl(nil)
				must(repaintDesktopDriver(d, s))
				if _, ok := hitByIDInSnapshot(d.Snapshot(), hitDesktopBarMinimize); ok {
					t.Fatal("unsupported action present")
				}
				if d.Minimized() || s.WindowMinimized() || len(transport.keys) != 0 {
					t.Fatal("unexpected action in unsupported mode")
				}
				steady("unsupported")
				t.Log("UNSUPPORTED action absent; selected frame and session unchanged")
				return
			}
			h := hitOf(t, d, hitDesktopBarMinimize)
			if h.Disabled || h.Label != "Свернуть" || h.Bounds.Width == 0 || h.Bounds.Height == 0 {
				t.Fatalf("bad Russian minimize hit: %+v", h)
			}
			sent := 0
			s.SetMinimizeControl(func() error {
				sent++
				if mode == "refused" {
					return errors.New("fixture: unavailable")
				}
				// Deliberately do not deliver OnMinimize yet.
				return nil
			})
			pic := hitTerminalList.At(int(sessionID))
			s.Key(gfx.KeyEvent{Target: pic, Key: gfx.KeyControlLeft})
			down := desktop.KeyEvent{Key: desktop.KeyControl, Down: true}
			pair := []desktop.KeyEvent{down, {Key: desktop.KeyControl}}
			if mode != "released" && !slices.Equal(transport.keys, []desktop.KeyEvent{down}) {
				t.Fatalf("missing Ctrl down: %+v", transport.keys)
			}
			if mode == "released" && len(transport.keys) != 0 {
				t.Fatal("released control sent Ctrl")
			}
			clickDesktopBar(t, d, s, hitDesktopBarMinimize)
			if sent != 1 || d.Minimized() || s.WindowMinimized() {
				t.Fatal("request was incorrectly equated with native notification")
			}
			if mode != "released" && !slices.Equal(transport.keys, pair) {
				t.Fatalf("Ctrl was not released once on request: %+v", transport.keys)
			}
			if len(session.desk.held) != 0 {
				t.Fatal("stale held modifier")
			}
			steady("requested")
			if mode == "refused" {
				notices := s.fileNotices.items
				if len(notices) != 1 || notices[0].title != "Свернуть" || notices[0].detail != "fixture: unavailable" {
					t.Fatalf("missing localized error: %+v", notices)
				}
				t.Log("REFUSED request=1; not minimized; Ctrl down/up; original session and secondary frame; Russian error title")
				return
			}
			t.Logf("REQUEST mode=%s callback=1 minimized=false remote-key-events=%d", mode, len(transport.keys))
			must(d.SetMinimized(true))
			must(d.SetMinimized(true))
			steady("minimized")
			if !s.WindowMinimized() || !d.Minimized() || s.desktopHoldsTheKeyboard() {
				t.Fatal("incorrect minimized state")
			}
			must(d.SetMinimized(false))
			must(d.SetMinimized(false))
			settleDesktopBar(t, d, s)
			steady("restored")
			if s.WindowMinimized() || d.Minimized() || s.desktopHoldsTheKeyboard() != (mode == "capturing") || s.desktopBar.marker != marker || !s.desktopBar.autoHide {
				t.Fatal("incorrect restored capture, minimized flag or marker")
			}
			if mode == "capturing" && d.Snapshot().Focused != pic {
				t.Fatal("restored captured picture lacks focus")
			}
			before := len(transport.keys)
			must(d.KeyDown(gfx.KeyShiftLeft, ""))
			must(d.KeyUp(gfx.KeyShiftLeft, ""))
			if mode == "capturing" && !slices.Equal(transport.keys[before:], []desktop.KeyEvent{{Key: desktop.KeyShift, Down: true}, {Key: desktop.KeyShift}}) {
				t.Fatalf("restored keyboard not delivered to original transport: %+v", transport.keys[before:])
			}
			if mode == "released" && len(transport.keys) != before {
				t.Fatal("released mode forwarded a physical Shift")
			}
			t.Logf("RESTORE mode=%s original-session=true target=qa-left frame=%+.0f,%+.0f %.0fx%.0f fresh-shift-events=%d dials=%d", mode, side.X, side.Y, side.Width, side.Height, len(transport.keys)-before, dials.Load())
			must(d.Key(gfx.KeyEnter, gfx.ModifierControl|gfx.ModifierAlt))
			settleDesktop(t, s, d)
			if d.Fullscreen() || session.desk.fullscreen || d.Frame() != oldFrame || dials.Load() != 1 || session.host.FullscreenMonitor != "qa-left" {
				t.Fatal("normal fullscreen shortcut did not restore original window")
			}
			t.Logf("EXIT mode=%s original-window=%+.0f,%+.0f %.0fx%.0f", mode, oldFrame.X, oldFrame.Y, oldFrame.Width, oldFrame.Height)
		})
	}
}

package workbench

import (
	"fmt"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
)

// Exercise the editor through ordinary hits; all external monitor and dial APIs are fakes.
func TestReleaseRDP21SpecificMonitorRoundTrip(t *testing.T) {
	w, o := newWorld(t)
	s := newTestState(t, withSystemLanguages(o, "ru"))
	defer s.setInterfaceTextSize(s.interfaceTextSize)
	s.setInterfaceTextSize(interfaceTextSizeMax)
	view, err := headless.Open(s.WindowConfig(app.Config{Title: "RDP editor fixture", Width: 820, Height: 580, Tree: Tree(), Paint: s.Paint, OnPointer: s.Pointer, OnKey: s.Key, OnScroll: s.Scroll}), nil, headless.Options{Scale: 1, ReferenceText: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.Close)
	d := view.Driver()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	displays := []app.Monitor{{ID: "primary", Width: 1920, Height: 1080, Scale: 1, Primary: true}, {ID: "side", X: -1280, Y: 56, Width: 1280, Height: 1024, Scale: 1}}
	check(d.SetMonitors(displays))
	s.SetMonitorControl(func() ([]app.Monitor, error) { return d.Monitors(), nil }, d.SetFullscreenAllMonitors)
	s.SetFullscreenMonitorControl(d.SetFullscreenOnMonitor)
	host := addStreamHost(s, Host{Label: "RDP fixture", Address: "192.0.2.61", User: "fixture", Protocol: protocolRDP})
	m := s.messages.Desktop
	wantSpecific := fmt.Sprintf(m.DisplayFmt, 2) + " (1280 × 1024)"
	open := func() {
		t.Helper()
		s.openEditHostID(host.ID)
		check(d.Paint())
		scrollHostFormToControl(t, s, hitDialogFullscreenDisplay)
		check(d.Paint())
	}
	currentText := func(want string) {
		t.Helper()
		h := paintedHit(t, d, hitDialogFullscreenDisplay)
		for _, v := range d.Snapshot().Labels {
			if v.Value == want && rectsOverlap(v.Bounds, h.Bounds) {
				return
			}
		}
		t.Fatalf("picker does not display %q", want)
	}
	selectOption := func(want string) {
		t.Helper()
		clickPaintedHit(t, d, hitDialogFullscreenDisplay)
		check(d.Pump())
		check(d.Advance(650 * time.Millisecond))
		check(d.Paint())
		for _, hit := range d.Snapshot().Hits {
			if !hit.IsLabel && hit.Role == gfx.RoleOption && hit.Label == want && !hit.Disabled && hit.Bounds.Width > 0 && hit.Bounds.Height > 0 {
				check(d.Click(hit.Bounds.X+hit.Bounds.Width/2, hit.Bounds.Y+hit.Bounds.Height/2))
				check(d.Pump())
				check(d.Paint())
				return
			}
		}
		t.Fatalf("option %q unavailable", want)
	}
	save := func() {
		t.Helper()
		clickPaintedHit(t, d, hitDialogSubmit)
		check(d.Pump())
		if s.modal == modalNewHost {
			t.Fatal("save failed")
		}
	}
	selected := func(id string, all bool) {
		t.Helper()
		if s.editor.fullscreenMonitor != id || s.editor.allMonitors != all {
			t.Fatalf("unexpected selection %q %v", s.editor.fullscreenMonitor, s.editor.allMonitors)
		}
	}
	open()
	currentText(m.FullscreenCurrentDisplay)
	selected("", false)
	selectOption(wantSpecific)
	selected("side", false)
	currentText(wantSpecific)
	save()
	open()
	selected("side", false)
	currentText(wantSpecific)
	save()
	t.Log("EDITOR chosen=side persisted=true")
	check(d.SetMonitors(displays[:1]))
	open()
	selected("side", false)
	currentText(m.FullscreenDisconnectedDisplay)
	save()
	t.Log("EDITOR side-unplugged label=unavailable saved-id-preserved=true")
	check(d.SetMonitors(displays))
	open()
	selected("side", false)
	currentText(wantSpecific)
	selectOption(m.FullscreenCurrentDisplay)
	selected("", false)
	currentText(m.FullscreenCurrentDisplay)
	save()
	open()
	selected("", false)
	currentText(m.FullscreenCurrentDisplay)
	t.Log("EDITOR side-replugged label=restored selected-current=true persisted=true")
	if len(w.configs) != 0 || len(s.sessions) != 0 {
		t.Fatal("unexpected session/dial")
	}
	t.Logf("END sessions=%d fakeDials=%d", len(s.sessions), len(w.configs))
}

// Same two monitor dimensions/left placement as the issue, virtual only.
// The server and window are the project's in-memory desktop and app.Driver.
func TestReleaseRDP21IssueGeometryWithFallbackAndReturn(t *testing.T) {
	s, session, remote, d := monitorsState(t, false, 16)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	scale := d.Monitors()[0].Scale
	displays := []app.Monitor{{ID: "primary", Width: 1920, Height: 1080, Scale: scale, Primary: true}, {ID: "side", X: -1600, Width: 1600, Height: 900, Scale: scale}}
	check(d.SetMonitors(displays))
	side := gfx.Rect{X: -1600 / scale, Width: 1600 / scale, Height: 900 / scale}
	primary := gfx.Rect{Width: 1920 / scale, Height: 1080 / scale}
	check(d.SetFullscreenMonitor(primary))
	s.SetFullscreenMonitorControl(d.SetFullscreenOnMonitor)
	session.host.FullscreenMonitor = "side"
	previous := d.Frame()
	session.autoFullscreen = true
	s.enterAutoFullscreen()
	settleDesktop(t, s, d)
	expect := func(stage string, want gfx.Rect, fs bool) {
		t.Helper()
		if d.Frame() != want || d.Fullscreen() != fs || session.host.FullscreenMonitor != "side" || len(remote.lastLayout()) != 0 || session.desk.span != nil {
			t.Fatalf("%s: wrong frame/state/preference or multimonitor request", stage)
		}
		t.Logf("FRAME stage=%s x=%.0f y=%.0f width=%.0f height=%.0f scale=%.2f fullscreen=%v stored-id=side multimonitor-request=false", stage, d.Frame().X, d.Frame().Y, d.Frame().Width, d.Frame().Height, scale, d.Fullscreen())
	}
	expect("auto", side, true)
	s.toggleDesktopFullscreen(session)
	expect("exit", previous, false)
	check(d.SetMonitors(displays[:1]))
	s.toggleDesktopFullscreen(session)
	settleDesktop(t, s, d)
	expect("missing", primary, true)
	if s.status != s.messages.Desktop.FullscreenDisplayUnavailable {
		t.Fatal("missing fallback warning")
	}
	s.toggleDesktopFullscreen(session)
	expect("fallback-exit", previous, false)
	check(d.SetMonitors(displays))
	s.toggleDesktopFullscreen(session)
	settleDesktop(t, s, d)
	expect("replug", side, true)
	s.toggleDesktopFullscreen(session)
	expect("replug-exit", previous, false)
}

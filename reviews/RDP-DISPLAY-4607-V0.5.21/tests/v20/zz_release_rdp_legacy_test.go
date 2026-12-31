package workbench

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/headless"
	"motty/internal/i18n"
)

// Separate baseline for v0.5.20: the display-ID API did not exist in its release dependency.
func TestReleaseRDP20LegacyCheckboxHelp(t *testing.T) {
	for _, count := range []int{1, 2} {
		t.Run(fmt.Sprintf("%d-monitors", count), func(t *testing.T) {
			w, o := newWorld(t)
			s := newTestState(t, withSystemLanguages(o, "ru"))
			if s.language != i18n.Russian {
				t.Fatal("wrong locale")
			}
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
			check(d.SetMonitors([]app.Monitor{{Width: 1920, Height: 1080, Scale: 1, Primary: true}, {X: -1280, Y: 56, Width: 1280, Height: 1024, Scale: 1}}[:count]))
			s.SetMonitorControl(func() ([]app.Monitor, error) { return d.Monitors(), nil }, d.SetFullscreenAllMonitors)
			host := addStreamHost(s, Host{Label: "RDP fixture", Address: "192.0.2.61", User: "fixture", Protocol: protocolRDP})
			s.openEditHostID(host.ID)
			check(d.Paint())
			if s.editor.protocol != protocolRDP || s.editor.allMonitors {
				t.Fatal("unexpected initial state")
			}
			scrollHostFormToControl(t, s, hitDialogAllMonitors)
			check(d.Paint())
			help := func(stage string) {
				t.Helper()
				check(d.Move(5, 5))
				check(d.Paint())
				hit := paintedHit(t, d, hitDialogAllMonitorsHelp)
				if hit.Hint != s.messages.Desktop.AllMonitorsNote || hit.Disabled {
					t.Fatal("help not reachable")
				}
				check(d.Move(hit.Bounds.X+hit.Bounds.Width/2, hit.Bounds.Y+hit.Bounds.Height/2))
				check(d.Advance(s.Theme().TooltipDelay + 200*time.Millisecond))
				words := []string{}
				for _, l := range d.Snapshot().Labels {
					if l.Layer >= tooltipLayer {
						words = append(words, l.Value)
					}
				}
				normalize := func(v string) string { return strings.Join(strings.Fields(v), "") }
				if !strings.Contains(normalize(strings.Join(words, " ")), normalize("Сервер должен поддерживать такое количество мониторов")) {
					t.Fatalf("%s: no visible server requirement", stage)
				}
				if dest := os.Getenv("MOTTY_RDP_EDITOR_IMAGES"); dest != "" && count == 2 && stage == "before" {
					check(view.Screenshot(filepath.Join(dest, "dual-help.png")))
				}
				t.Logf("UI stage=%s monitors=%d all=%t server-count-help=true font=%d", stage, count, s.editor.allMonitors, s.interfaceTextSize)
			}
			help("before")
			clickPaintedHit(t, d, hitDialogAllMonitors)
			check(d.Pump())
			check(d.Paint())
			if !s.editor.allMonitors {
				t.Fatal("toggle lost")
			}
			help("after")
			clickPaintedHit(t, d, hitDialogSubmit)
			check(d.Pump())
			if s.modal == modalNewHost {
				t.Fatal("save failed")
			}
			s.openEditHostID(host.ID)
			check(d.Paint())
			if !s.editor.allMonitors || len(w.configs) != 0 || len(s.sessions) != 0 {
				t.Fatal("saved setting or no-dial guard failed")
			}
			t.Logf("SAVED reopened=true all=%t sessions=%d fakeDials=%d", s.editor.allMonitors, len(s.sessions), len(w.configs))
		})
	}
}

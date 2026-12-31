package workbench

import (
	"fmt"
	"github.com/vivaui/viva/headless"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Every monitor, host, user setting and pointer belongs to the headless driver
// and stock temporary test profile. This test never opens a remote session.
func TestReviewRDPDisplayEditor(t *testing.T) {
	const W, H = 820, 580
	type scenario struct {
		name   string
		n      int
		saved  string
		legacy bool
	}
	for _, tc := range []scenario{{"single", 1, "", true}, {"dual", 2, "", false}, {"unplugged", 1, "side", false}} {
		t.Run(tc.name, func(t *testing.T) {
			w, o := newWorld(t)
			s := newTestState(t, withSystemLanguages(o, "ru"))
			if s.language != i18n.Russian {
				t.Fatal("language")
			}
			defer s.setInterfaceTextSize(s.interfaceTextSize)
			s.setInterfaceTextSize(interfaceTextSizeMax)
			view, err := headless.Open(s.WindowConfig(app.Config{Title: "RDP editor fixture", Width: W, Height: H, Tree: Tree(), Paint: s.Paint, OnPointer: s.Pointer, OnKey: s.Key, OnScroll: s.Scroll}), nil, headless.Options{Scale: 1, ReferenceText: true})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(view.Close)
			d := view.Driver()
			shot := func(stage string) {
				t.Helper()
				if out := os.Getenv("MOTTY_RDP_EDITOR_IMAGES"); out != "" {
					if err := view.Screenshot(filepath.Join(out, tc.name+"-"+stage+".png")); err != nil {
						t.Fatal(err)
					}
				}
			}
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			must(d.SetMonitors([]app.Monitor{
				{ID: "primary", Width: 1920, Height: 1080, Scale: 1, Primary: true},
				{ID: "side", X: -1280, Y: 56, Width: 1280, Height: 1024, Scale: 1},
			}[:tc.n]))
			s.SetMonitorControl(func() ([]app.Monitor, error) { return d.Monitors(), nil }, d.SetFullscreenAllMonitors)
			s.SetFullscreenMonitorControl(d.SetFullscreenOnMonitor)
			h := addStreamHost(s, Host{Label: "Fixture RDP", Address: "192.0.2.61", User: "fixture", Protocol: protocolRDP, FullscreenMonitor: tc.saved})
			s.openEditHostID(h.ID)
			paint := func() { t.Helper(); must(d.Paint()) }
			paint()
			if s.editor.protocol != protocolRDP || s.hostDialogID != h.ID || s.editor.fullscreenMonitor != tc.saved || s.editor.allMonitors {
				t.Fatal("editor setup mismatch")
			}
			f := &s.editor.form
			m := s.messages.Desktop
			within := func(a, b gfx.Rect) bool {
				return a.Width > 0 && a.Height > 0 && a.X >= b.X-1 && a.Y >= b.Y-1 && a.Right() <= b.Right()+1 && a.Bottom() <= b.Bottom()+1
			}
			norm := func(x string) string { return strings.ToLower(strings.Join(strings.Fields(x), "")) }
			reason := func(x string) bool {
				v := norm(x)
				return strings.Contains(v, "сервер") && strings.Contains(v, "монитор") && strings.Contains(v, "количеств")
			}
			scan := func(stage string) bool {
				src := d.Snapshot()
				var hits, labels, access bool
				var drawn strings.Builder
				for _, v := range src.Labels {
					drawn.WriteString(v.Value + " ")
				}
				labels = reason(drawn.String()) && strings.Contains(norm(drawn.String()), "сервердолженподдерживатьтакоеколичество")
				for _, x := range src.Hits {
					if reason(x.Hint) || reason(x.Label) || reason(x.Value) {
						hits = true
					}
				}
				for _, x := range d.Accessibility() {
					if reason(x.Hint) || reason(x.Label) || reason(x.Value) || reason(x.Description) {
						access = true
					}
				}
				if hits || labels || access {
					t.Logf("REASON stage=%s offset=%.0f visible=%t hits=%t semantic=%t", stage, f.offset, labels, hits, access)
				}
				return hits || labels || access
			}
			sweep := func(stage string) bool {
				t.Helper()
				has := false
				n := 0
				step := f.viewport.Height / 2
				if step < 10 || f.maxOffset < 100 {
					t.Fatalf("invalid scroll range %+v max=%.1f", f.viewport, f.maxOffset)
				}
				for off := float32(0); ; off += step {
					f.scrollTo(off)
					paint()
					n++
					has = scan(stage) || has
					if off >= f.maxOffset {
						break
					}
					if n > 100 {
						t.Fatal("unstable range")
					}
				}
				t.Logf("FORM %s checkpoints=%d max=%.2f stride=%.2f view=%v potential-or-visible-reason=%t", stage, n, f.maxOffset, step, f.viewport, has)
				return has
			}
			id := hitDialogFullscreenDisplay
			if tc.legacy {
				id = hitDialogAllMonitors
			}
			if got := sweep("before"); got != tc.legacy {
				t.Fatalf("unexpected preselection help: %t", got)
			}
			scrollHostFormToControl(t, s, id)
			paint()
			hit := func(id gfx.ID) gfx.Hit {
				t.Helper()
				v := paintedHit(t, d, id)
				if v.Disabled || !within(v.Bounds, f.viewport) {
					t.Fatalf("unavailable/clipped hit %s bounds=%v view=%v", v.Label, v.Bounds, f.viewport)
				}
				return v
			}
			top, trigger, bottom := hit(hitDialogMicrophone), hit(id), hit(hitDialogAutoFullscreen)
			if top.Bounds.Bottom() > trigger.Bounds.Y || trigger.Bounds.Bottom() > bottom.Bounds.Y {
				t.Fatalf("overlapping neighbor hits %v %v %v", top.Bounds, trigger.Bounds, bottom.Bounds)
			}
			t.Logf("ROWS microphone=%v selector=%v fullscreenOnConnect=%v label=%q value=%q hint=%q", top.Bounds, trigger.Bounds, bottom.Bounds, trigger.Label, trigger.Value, trigger.Hint)
			measure := func(stage, word string, area gfx.Rect) {
				t.Helper()
				snap := d.Snapshot()
				n := 0
				var width float32
				for i, x := range snap.Texts {
					if x.Value == word && rectsOverlap(x.Bounds, area) {
						width = snap.TextWidths[i]
						break
					}
				}
				for _, v := range snap.Labels {
					if v.Value != word || !rectsOverlap(v.Bounds, area) {
						continue
					}
					n++
					right := area.Right()
					if v.Clipped {
						right = min(right, v.Clip.Right())
					}
					room := min(v.Bounds.Width, right-v.Bounds.X)
					// Constrain the actual line envelope, not the widget's
					// full-width box, against each effective paint boundary.
					line := gfx.Rect{X: v.Bounds.X, Y: v.Bounds.Y, Width: width, Height: v.Bounds.Height}
					if !within(line, area) || !within(line, gfx.Rect{Width: W, Height: H}) || (stage != "popup" && !within(line, f.viewport)) || (v.Clipped && !within(line, v.Clip)) {
						t.Errorf("drawn text line outside available area: %q line=%v area=%v clip=%v", word, line, area, v.Clip)
					}
					t.Logf("GLYPH stage=%s text=%q measured=%.2f room=%.2f rect=%v clip=%v", stage, word, width, room, v.Bounds, v.Clip)
					if width <= 0 || width > room+1 {
						t.Errorf("%s text width %.1f beyond visible room %.1f", word, width, room)
					}
				}
				if n == 0 {
					t.Errorf("%s: rendered label %q absent in %v", stage, word, area)
				}
			}
			// Clicking the checkbox square and clicking its separately painted text are distinct areas.
			rowArea := func(b gfx.Rect) gfx.Rect {
				return gfx.Rect{X: f.viewport.X, Y: b.Y, Width: f.viewport.Width, Height: b.Height}
			}
			measure("neighbor", m.Microphone, rowArea(top.Bounds))
			measure("neighbor", m.FullscreenOnConnect, rowArea(bottom.Bounds))
			hover := func(id gfx.ID) string {
				t.Helper()
				must(d.Move(5, 5))
				paint()
				x := hit(id)
				must(d.Move(x.Bounds.X+x.Bounds.Width/2, x.Bounds.Y+x.Bounds.Height/2))
				must(d.Advance(s.Theme().TooltipDelay + 200*time.Millisecond))
				var tip strings.Builder
				for _, l := range d.Snapshot().Labels {
					if l.Layer >= tooltipLayer {
						tip.WriteString(l.Value + " ")
					}
				}
				return tip.String()
			}
			if tc.legacy {
				check := hit(hitDialogAllMonitorsHelp)
				tip := hover(hitDialogAllMonitorsHelp)
				shot("hover")
				t.Logf("LEGACY HELP rect=%v onHover=%q", check.Bounds, tip)
				if check.Hint != m.AllMonitorsNote || !reason(tip) {
					t.Error("legacy help not visibly reachable")
				}
			} else {
				titleArea := f.vncBody.fullscreenDisplayField.GetLayout().Label
				if !within(titleArea, f.viewport) || titleArea.Bottom() > trigger.Bounds.Y+1 {
					t.Errorf("title bounds %v versus neighboring rows %v / %v", titleArea, top.Bounds, trigger.Bounds)
				}
				t.Logf("TITLE rect=%v neighboring square=%v", titleArea, top.Bounds)
				shot("closed")
				measure("picker-title", m.FullscreenDisplay, titleArea)
				value := m.FullscreenCurrentDisplay
				if tc.saved != "" {
					value = m.FullscreenDisconnectedDisplay
				}
				measure("picker-value", value, trigger.Bounds)
				if _, yes := hitByIDSnapshot(d.Snapshot().Hits, hitDialogAllMonitorsHelp); yes {
					t.Error("legacy help still present, inspect")
				}
				if tip := hover(id); reason(tip) {
					t.Fatalf("picker has explanatory hover %q", tip)
				}
				must(d.Move(6, 6))
				paint()
				clickPaintedHit(t, d, id)
				must(d.Pump())
				must(d.Advance(650 * time.Millisecond))
				paint()
				shot("popup")
				opts := map[string]gfx.Hit{}
				for _, x := range d.Snapshot().Hits {
					if x.Role == gfx.RoleOption && !x.IsLabel && x.Bounds.Width > 0 && x.Bounds.Height > 0 {
						opts[x.Label] = x
						t.Logf("POPUP option=%q rect=%v hint=%q", x.Label, x.Bounds, x.Hint)
					}
				}
				want := []string{m.FullscreenCurrentDisplay, m.FullscreenAllDisplays}
				if tc.n == 2 {
					want = append(want, fmt.Sprintf(m.DisplayFmt, 1)+" (1920 × 1080)", fmt.Sprintf(m.DisplayFmt, 2)+" (1280 × 1024)")
				}
				if len(opts) != len(want) {
					t.Fatalf("popup options %#v; wanted %v", opts, want)
				}
				for _, v := range want {
					x, ok := opts[v]
					if !ok || x.Disabled || !within(x.Bounds, gfx.Rect{Width: W, Height: H}) {
						t.Fatalf("popup option unavailable: %q %+v", v, x)
					}
					measure("popup", v, x.Bounds)
				}
				if scan("popup") {
					t.Fatal("equivalent preconnection help present on open menu")
				}
				if tc.saved == "" {
					x := opts[m.FullscreenAllDisplays]
					must(d.Click(x.Bounds.X+x.Bounds.Width/2, x.Bounds.Y+x.Bounds.Height/2))
					must(d.Pump())
					paint()
					if !s.editor.allMonitors || s.editor.fullscreenMonitor != "" {
						t.Fatal("actual selection not applied")
					}
					shot("selected")
					measure("after-selection", m.FullscreenAllDisplays, hit(id).Bounds)
					if tip := hover(id); reason(tip) {
						t.Fatalf("selected help %q", tip)
					}
					must(d.Move(5, 5))
					paint()
					if sweep("all-selected") {
						t.Fatal("reason found after selection")
					}
				} else {
					must(d.Key(gfx.KeyEscape, 0))
					must(d.Pump())
					if s.editor.fullscreenMonitor != tc.saved || s.editor.allMonitors || s.modal != modalNewHost {
						t.Fatal("missing-display preference mutated after inspecting")
					}
				}
				// Ordinary save to the stock temporary state file and reopen the same host.
				clickPaintedHit(t, d, hitDialogSubmit)
				must(d.Pump())
				if s.modal == modalNewHost {
					t.Fatalf("save failed: %s", s.dialogError)
				}
				s.openEditHostID(h.ID)
				paint()
				if s.editor.fullscreenMonitor != tc.saved || s.editor.allMonitors != (tc.saved == "") {
					t.Fatal("save/reopen mismatch")
				}
				t.Logf("SAVED reopened=true monitorID=%q all=%t", s.editor.fullscreenMonitor, s.editor.allMonitors)
			}
			if len(w.configs) != 0 || len(s.sessions) != 0 {
				t.Fatal("unexpected session/dial")
			}
			t.Logf("END sessions=%d fakeDials=%d uiFont=%d monitors=%d", len(s.sessions), len(w.configs), s.interfaceTextSize, len(d.Monitors()))
		})
	}
}

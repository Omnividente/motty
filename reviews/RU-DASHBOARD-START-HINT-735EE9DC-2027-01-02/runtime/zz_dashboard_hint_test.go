package workbench

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Compare the instruction in the real New panel dialog to the real Start
// control visible *after* creating a disposable, stopped panel. Never press Start.
func TestDashboardSetupNamesPaintedStart(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese} {
		for _, size := range []gfx.Size{{Width: 1400, Height: 900}, {Width: 1680, Height: 1050}} {
			t.Run(fmt.Sprintf("%s-%gx%g", lang, size.Width, size.Height), func(t *testing.T) {
				w, opt := newWorld(t)
				s := newTestState(t, opt)
				s.setLanguage(lang)
				s.Click(hitDashboard)
				if s.activeSection != sectionDashboard {
					t.Fatal("dashboard not selected")
				}
				paint := func() *gfx.Canvas { c := new(gfx.Canvas); s.Paint(c, size); return c }
				inside := func(r, clip gfx.Rect) bool {
					return r.Width > 0 && r.Height > 0 && r.X >= clip.X-1 && r.Y >= clip.Y-1 && r.X+r.Width <= clip.X+clip.Width+1 && r.Y+r.Height <= clip.Y+clip.Height+1
				}
				present := func(c *gfx.Canvas, value string) bool {
					for _, tx := range c.Texts() {
						if tx.Value == value && inside(tx.Bounds, gfx.Rect{Width: size.Width, Height: size.Height}) && (!tx.HasClip || inside(tx.Bounds, tx.ClipOf)) {
							return true
						}
					}
					return false
				}
				paint()
				s.Click(hitDashboardNew)
				if s.modal != modalDashboard {
					t.Fatal("new-panel dialog did not open")
				}
				// Match a complete painted hint, not a catalog-only oracle.
				hint := s.messages.Dashboard.PickerHint
				if !present(paint(), hint) {
					t.Fatalf("complete picker instruction not painted: %q", hint)
				}
				s.dashboard.editor.name.Insert("Display fixture")
				s.Click(hitDashboardHostList.At(0))
				if !slices.Equal(s.dashboard.editor.selected, []string{dashboardLocalHostID}) {
					t.Fatal("local fixture target not selected")
				}
				s.Click(hitDashboardDialogSave)
				if s.modal != modalNone || len(s.dashboard.panels) != 1 || s.dashboardPanel() == nil {
					t.Fatal("stopped panel not created")
				}
				c := paint()
				action := ""
				for _, h := range c.Hits() {
					if h.ID == hitDashboardToggle && !h.Disabled {
						action = h.Label
						break
					}
				}
				if action == "" || !present(c, action) {
					t.Fatalf("action lacks enabled hit and matching painted label: %q", action)
				}
				s.Click(hitDashboardEdit)
				if s.modal != modalDashboard || !present(paint(), hint) {
					t.Fatal("instruction missing after reopening editor")
				}
				s.Click(hitDashboardDialogCancel)
				p := s.dashboardPanel()
				if s.modal != modalNone || p == nil || p.Name != "Display fixture" || !slices.Equal(p.Hosts, []string{dashboardLocalHostID}) || s.dashboard.running[p.ID] || len(s.dashboard.engine.Wanted()) != 0 || len(s.dashboard.sources) != 0 || len(s.sessions) != 0 || len(w.configs) != 0 {
					t.Fatal("panel identity, stopped state or no-dial guard failed")
				}
				matches := strings.Contains(hint, action)
				if lang == i18n.Russian {
					matches = strings.Contains(hint, "«"+action+"»")
				}
				t.Logf("hint=%q action=%q names_action=%t reopened=true saved_targets=1 running=false sources=0 sessions=0 dials=0", hint, action, matches)
				if !matches {
					t.Error("painted hint does not name the painted Start control")
				}
			})
		}
	}
}

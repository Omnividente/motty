package workbench

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"motty/internal/monitoring"
)

// Compare the instruction in both pages of an existing panel editor, including
// a language switch with the editor open, to the actual stopped header action.
// No click on Start and no submission: Cancel leaves the fixture intact.
func TestPanelEditorHintAcrossLocaleAndOrder(t *testing.T) {
	w, opt := newWorld(t)
	s := newTestState(t, opt)
	s.setLanguage(i18n.English)
	const id = "inert-panel"
	p := monitoring.Panel{ID: id, Name: "Example panel", Note: "Unchanged", Hosts: []string{dashboardLocalHostID}, Interval: 5, Retention: 60}
	s.dashboard.panels = []monitoring.Panel{p}
	s.dashboard.active = id
	s.Click(hitDashboard)
	wide := gfx.Size{Width: 1536, Height: 960}
	narrow := gfx.Size{Width: 800, Height: 640}
	header := func(size gfx.Size, want string) string {
		c, _ := paintAt(s, size)
		label := ""
		for _, h := range c.Hits() {
			if h.ID == hitDashboardToggle && !h.Offscreen && !h.Disabled && h.Bounds.Width > 0 && h.Bounds.Height > 0 {
				label = h.Label
				break
			}
		}
		if label != want {
			t.Fatalf("toggle label %q, want %q", label, want)
		}
		ink := false
		for _, tx := range c.Texts() {
			if tx.Value == label {
				ink = true
			}
		}
		if size == wide && !ink {
			t.Fatalf("wide toggle %q lacks painted label", label)
		}
		t.Logf("header width=%.0f action=%q text_drawn=%v", size.Width, label, ink)
		return label
	}
	var rows []string
	hint := func(page int, prefix string) string {
		if s.modal != modalDashboard || s.dashboard.editor.page != page {
			t.Fatalf("editor/page: %d / %d", s.modal, s.dashboard.editor.page)
		}
		c, _ := paintAt(s, wide)
		var hints []string
		for _, x := range c.Texts() {
			if strings.HasPrefix(x.Value, prefix) && !strings.Contains(x.Value, "…") {
				hints = append(hints, x.Value)
			}
		}
		if len(hints) != 1 {
			t.Fatalf("expected one complete hint on page %d; got %#v", page, hints)
		}
		return hints[0]
	}
	en := header(wide, "Start monitoring")
	s.Click(hitDashboardEdit)
	enHint := hint(0, "Use Start monitoring")
	s.setLanguage(i18n.Russian)
	rows = append(rows, hint(0, "После создания панели"))
	s.Click(hitDashboardOrderTab)
	rows = append(rows, hint(1, "После создания панели"))
	s.Click(hitDashboardDialogCancel)
	ru := header(wide, "Запустить мониторинг")
	header(narrow, ru)
	if !strings.Contains(enHint, en) {
		t.Fatal("English hint omits action")
	}
	matches := 0
	for i, h := range rows {
		quoted := strings.Contains(h, fmt.Sprintf("«%s»", ru))
		if quoted {
			matches++
		}
		t.Logf("editor page=%d hint=%q matches_visible_Russian_action=%v", i, h, quoted)
	}
	if s.modal != modalNone || s.dashboardPanel() == nil || s.dashboardPanel().Name != p.Name || s.dashboardPanel().Note != p.Note || !slices.Equal(s.dashboardPanel().Hosts, p.Hosts) || s.dashboard.running[id] || len(s.dashboard.engine.Wanted()) != 0 || len(s.dashboard.sources) != 0 || len(s.sessions) != 0 || len(w.configs) != 0 {
		t.Fatal("Cancel did not preserve the stopped panel or an unexpected connection was attempted")
	}
	t.Logf("EN matches; RU %d/2 match; cancelled; original target and note retained; 0 sources, sessions, wanted intervals or fake dials", matches)
	if matches != 2 {
		t.Error("RU instruction does not name the control")
	}
}

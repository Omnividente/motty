package workbench

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Uses production text insertion, painting, and keyboard navigation. The only
// content-window opener is a counter: searching must never invoke it.
func TestModuleDefaultsLocalizedSearchCompatibility(t *testing.T) {
	const newRU = "Где открывать модули по умолчанию"
	cases := []struct {
		name                  string
		locale                i18n.Language
		text                  string
		unavailable, terminal bool
	}{
		{"old-RU", i18n.Russian, "Поведение окон модулей", false, false},
		{"short-old-RU", i18n.Russian, "поведение окон", false, false},
		{"new-RU", i18n.Russian, newRU, false, false},
		{"old-EN", i18n.English, "Module window behavior", false, false},
		{"old-zh-CN", i18n.Chinese, "模块窗口行为", false, false},
		{"old-zh-TW", i18n.TraditionalChinese, "模組視窗行為", false, false},
		{"no-opener-old-RU", i18n.Russian, "Поведение окон модулей", true, false},
		{"no-opener-active-RU", i18n.Russian, "", true, false},
		{"terminal-only-old-RU", i18n.Russian, "Поведение окон модулей", false, true},
		{"terminal-only-active-RU", i18n.Russian, "", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			world, options := newWorld(t)
			opened := 0
			if !tc.unavailable {
				options.OpenContentWindow = func(app.Config, *gfx.Canvas) (*app.ContentWindow, error) { opened++; return nil, nil }
			}
			state := newTestState(t, options)
			state.setLanguage(tc.locale)
			state.terminalOnly = tc.terminal // fixture eligibility, not a settings edit
			state.localShellMenu.loaded = true
			state.Click(hitSettings)
			current := state.messages.ModuleWindows.Group
			query := tc.text
			if query == "" {
				query = current
			}
			want := !tc.unavailable && !tc.terminal
			before := state.moduleWindows.modes
			defer func() {
				if state.moduleWindows.modes != before || opened != 0 || len(world.configs) != 0 {
					t.Errorf("side effects: changed defaults=%t, content-window opens=%d, fake dials=%d", state.moduleWindows.modes != before, opened, len(world.configs))
				}
			}()
			size := gfx.Size{Width: 1280, Height: 900}
			var canvas gfx.Canvas
			paint := func() { canvas.Reset(); state.Paint(&canvas, size) }
			paint()
			if _, ok := hitByID(&canvas, hitSettingsSearch); !ok {
				t.Fatal("Settings did not paint its search field")
			}
			typeInto(state, hitSettingsSearch, query)
			paint()
			if state.settings.search.String() != query || !state.settings.built {
				t.Fatal("typed query not processed by Settings")
			}
			match := -1
			for i := range state.settings.count {
				hit := state.settings.results[i]
				if hit.label == current && hit.anchor == current && hit.category == settingsGeneral {
					if match >= 0 {
						t.Fatal("duplicate module defaults group")
					}
					match = i
				}
			}
			t.Logf("query=%q group=%q results=%d group_index=%d expected_group=%t", query, current, state.settings.count, match, want)
			if (match >= 0) != want {
				t.Fatalf("module defaults group present=%t, want %t", match >= 0, want)
			}
			if !want {
				return
			}
			if _, ok := hitByID(&canvas, hitSettingsResultList.At(match)); !ok {
				t.Fatalf("result %d is not painted", match)
			}
			if match > 0 {
				state.Click(hitSettingsResultList.At(match))
			}
			if !state.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: hitSettingsSearch}).Handled {
				t.Fatal("Enter not handled")
			}
			for range 3 {
				paint()
			}
			if state.settings.search.String() != "" || state.settingsCategory != settingsGeneral || state.settings.locate != current || !state.settings.declared.located {
				t.Fatalf("navigation failed: query=%q category=%d anchor=%q located=%t", state.settings.search.String(), state.settingsCategory, state.settings.locate, state.settings.declared.located)
			}
			row, view := state.settings.declared.locateBox.Rect(), state.settings.declared.scroll.Rect()
			if row.Y < view.Y-0.5 || row.Y >= view.Y+view.Height || row.Height <= 0 {
				t.Fatalf("located row not visible: row_y=%g row_h=%g view_y=%g view_h=%g", row.Y, row.Height, view.Y, view.Height)
			}
			t.Log("opened module defaults on General; search cleared and section visible")
		})
	}
}

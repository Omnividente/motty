package workbench

import (
	"fmt"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"testing"
)

// An observational replay on three unmodified trees. The first Enter is
// unsteered. Where the intended row is lower down, a second fresh query
// selects it using the actual search-box Down keys, then Enter. "Located"
// means the declared row was painted in the actual 820x580 scroll viewport.
func TestReview4632HistoricalNonRU(t *testing.T) {
	cases := []struct {
		l   i18n.Language
		old []string
	}{
		{i18n.English, []string{"Group vertical tabs", "Sync now", "Show SFTP panel by default", "", "Observe", "Ask"}},
		{i18n.Chinese, []string{"支持垂直聚合", "立即同步", "默认显示SFTP面板", "本机传输目录", "观察", "询问"}},
		{i18n.TraditionalChinese, []string{"支援垂直聚合", "立即同步", "預設顯示SFTP面板", "本機傳輸目錄", "觀察", "詢問"}},
	}
	for i, tc := range cases {
		for _, sz := range []interfaceTextSize{interfaceTextSizeDefault, interfaceTextSizeMax} {
			t.Run(fmt.Sprintf("%s/px%d", tc.l, sz), func(t *testing.T) {
				world, opts := newWorld(t)
				opts = withSystemLanguages(opts, cases[(i+1)%3].l.String())
				opts.Group = NewGroup()
				opens := 0
				opts.OpenContentWindow = func(app.Config, *gfx.Canvas) (*app.ContentWindow, error) {
					opens++
					return nil, fmt.Errorf("synthetic: window not requested")
				}
				a := newTestState(t, opts)
				opts.WindowID = 2
				b := newTestState(t, opts)
				a.localShellMenu.loaded = true
				b.localShellMenu.loaded = true
				a.Click(hitSettings)
				b.Click(hitSettings)
				b.selectSettingsCategory(settingsAppearance)
				for n := 0; b.interfaceTextSize < sz && n < 8; n++ {
					b.Click(hitSettingsTextSizeUp)
				}
				b.selectSettingsCategory(settingsGeneral)
				clickSettingsChoice(t, b, b.settingsLanguageLabel(tc.l))
				a.tabOrientation = tabsVertical
				if a.language != tc.l || b.language != tc.l || a.interfaceTextSize != sz || b.interfaceTextSize != sz || int(a.Theme().Metrics.FontSizeM+0.5) != int(sz) {
					t.Fatal("language/font setup failed")
				}
				oldHTTP, oldAgent := a.ai.settings.mcpMode, a.ai.settings.agentMode
				defer func() {
					if opens != 0 || len(world.configs) != 0 || len(a.sessions) != 0 || a.ai.settings.mcpEnabled || oldHTTP != a.ai.settings.mcpMode || oldAgent != a.ai.settings.agentMode {
						t.Error("search altered window, transport, permission or service state")
					}
				}()
				m := a.messages
				labels := []string{m.SettingsTabsGrouping, m.SSHSync.NowRow, m.Tools.FilesPanelAutoOpen, m.AISettings.MCPTransferDirectory, m.AISettings.MCPMode, m.AISettings.MCPMode}
				cats := []settingsCategory{settingsAppearance, settingsConnection, settingsFiles, settingsMCP, settingsMCP, settingsMCP}
				var c gfx.Canvas
				paint := func() { c.Reset(); a.Paint(&c, gfx.Size{Width: 820, Height: 580}) }
				for j, q := range tc.old {
					if q == "" {
						continue
					}
					run := func(kind, query string, steer bool) int {
						a.clearSettingsSearch()
						a.selectSettingsCategory(settingsGeneral)
						paint()
						if _, ok := hitByID(&c, hitSettingsSearch); !ok {
							t.Fatal("no painted search input")
						}
						typeInto(a, hitSettingsSearch, query)
						paint()
						if a.settings.search.String() != query || !a.settings.built {
							t.Fatal("search not built from user input")
						}
						index, count := -1, a.settings.count
						for k := range count {
							e := a.settings.results[k]
							if e.category == cats[j] && e.anchor == labels[j] && e.label == labels[j] {
								if index >= 0 {
									t.Fatal("duplicate target")
								}
								index = k
							}
						}
						if count == 0 {
							h := a.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: hitSettingsSearch}).Handled
							paint()
							if a.settings.search.String() != query || a.settings.locate != "" {
								t.Fatal("zero result Enter navigated")
							}
							t.Logf("ROW kind=%s item=%d query=%q target=%q count=0 target_index=-1 enter_handled=%t actual=none actual_target=false", kind, j, query, labels[j], h)
							return -1
						}
						k := 0
						if steer {
							if index < 0 {
								t.Fatal("steered without target")
							}
							for n := 0; n <= index; n++ {
								if !a.Key(gfx.KeyEvent{Key: gfx.KeyDown, Target: hitSettingsSearch}).Handled {
									t.Fatal("Down not handled")
								}
								paint()
							}
							k = index
							if a.settings.selected != k {
								t.Fatal("keyboard selection mismatch")
							}
						}
						entry := a.settings.results[k]
						if _, ok := hitByID(&c, hitSettingsResultList.At(k)); !ok {
							t.Errorf("selected result not painted: %s %d", kind, k)
						}
						if !a.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: hitSettingsSearch}).Handled {
							t.Fatal("Enter not handled for existing result")
						}
						for range 3 {
							paint()
						}
						cat, anchor := a.settingsCategory, a.settings.locate
						if a.settings.search.String() != "" || cat != entry.category || anchor != entry.anchor {
							t.Errorf("live Enter and listed candidate disagree: %s %s cat=%d/%d anchor=%q/%q", kind, query, cat, entry.category, anchor, entry.anchor)
						}
						row, view := a.settings.declared.locateBox.Rect(), a.settings.declared.scroll.Rect()
						visible := a.settings.declared.located && row.Height > 0 && row.Y >= view.Y-0.5 && row.Y < view.Bottom()
						t.Logf("ROW kind=%s item=%d query=%q target=%q count=%d target_index=%d chosen=%d actual=%q actual_category=%d actual_target=%t located=%t visible=%t", kind, j, query, labels[j], count, index, k, anchor, cat, cat == cats[j] && anchor == labels[j], a.settings.declared.located, visible)
						return index
					}
					idx := run("old-first", q, false)
					if idx > 0 {
						run("old-steered", q, true)
					}
					idx = run("current-first", labels[j], false)
					if idx > 0 {
						run("current-steered", labels[j], true)
					}
					if idx < 0 {
						t.Errorf("current title unindexed: %q", labels[j])
					}
				}
				a.tabOrientation = tabsHorizontal
				a.clearSettingsSearch()
				a.selectSettingsCategory(settingsGeneral)
				paint()
				typeInto(a, hitSettingsSearch, m.SettingsTabsGrouping)
				paint()
				for k := range a.settings.count {
					if a.settings.results[k].category == settingsAppearance && a.settings.results[k].anchor == m.SettingsTabsGrouping {
						t.Error("vertical-only row appeared in horizontal orientation")
					}
				}
				t.Logf("CONTEXT platform=desktop vertical_main=true horizontal_group_absent=true mcp_mode=%v service_enabled=%t", a.ai.settings.mcpMode, a.ai.settings.mcpEnabled)
			})
		}
	}
}

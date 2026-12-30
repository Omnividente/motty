package workbench

import (
	"fmt"
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/ai/gate"
	"motty/internal/i18n"
)

// Observation matrix. Old-label absence is logged, not silently counted as a
// pass; compare identical observations across the historical and adapted trees.
// Every found target must really be selected and opened by Enter. No setting
// under search is applied. The only persisted edits concern language and text
// size of the disposable test profile, through the ordinary second-window UI.
func TestReviewOMPSettingsAliasMatrix(t *testing.T) {
	type localeCase struct {
		lang  i18n.Language
		old   [9]string
		modes [2]string
	}
	cases := []localeCase{
		{i18n.English, [9]string{"Module window behavior", "Group vertical tabs", "Remote clipboard (OSC 52)", "Sync now", "Show SFTP panel by default", "Preview size limit", "Local transfer folder", "Terminal context", "Connection limit"}, [2]string{"Observe", "Ask"}},
		{i18n.Russian, [9]string{"Поведение окон модулей", "Группировать вертикальные вкладки", "Удалённый буфер обмена (OSC 52)", "Синхронизировать сейчас", "По умолчанию показывать панель SFTP", "Предельный размер файла для предпросмотра", "Локальная папка для передачи файлов", "Контекст терминала", "Лимит подключений"}, [2]string{"Наблюдение", "Запрашивать"}},
		{i18n.Chinese, [9]string{"模块窗口行为", "支持垂直聚合", "远端剪贴板 (OSC 52)", "立即同步", "默认显示SFTP面板", "文件预览上限", "本机传输目录", "终端上下文", "主机数量上限"}, [2]string{"观察", "询问"}},
		{i18n.TraditionalChinese, [9]string{"模組視窗行為", "支援垂直聚合", "遠端剪貼簿 (OSC 52)", "立即同步", "預設顯示SFTP面板", "檔案預覽上限", "本機傳輸目錄", "終端機上下文", "主機數量上限"}, [2]string{"觀察", "詢問"}},
	}
	for _, z := range []interfaceTextSize{interfaceTextSizeDefault, interfaceTextSizeMax} {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/px%d", tc.lang, z), func(t *testing.T) {
				world, opts := newWorld(t)
				opts = withSystemLanguages(opts, cases[(i+1)%4].lang.String())
				opts.Group = NewGroup()
				var opens int
				opts.OpenContentWindow = func(app.Config, *gfx.Canvas) (*app.ContentWindow, error) {
					opens++
					return nil, fmt.Errorf("review: no content windows")
				}
				a := newTestState(t, opts)
				opts.WindowID = 2
				b := newTestState(t, opts)
				a.localShellMenu.loaded = true
				b.localShellMenu.loaded = true
				a.Click(hitSettings)
				b.Click(hitSettings)
				b.selectSettingsCategory(settingsAppearance)
				for n := 0; b.interfaceTextSize < z && n < 8; n++ {
					b.Click(hitSettingsTextSizeUp)
				}
				b.selectSettingsCategory(settingsGeneral)
				clickSettingsChoice(t, b, b.settingsLanguageLabel(tc.lang))
				if a.language != tc.lang || b.language != tc.lang || a.interfaceTextSize != z || b.interfaceTextSize != z || int(a.Theme().Metrics.FontSizeM+0.5) != int(z) || int(metrics.FontSizeM+0.5) != int(z) {
					t.Fatalf("locale/size not established: A=%s/%d B=%s/%d theme=%.1f global=%.1f", a.language, a.interfaceTextSize, b.language, b.interfaceTextSize, a.Theme().Metrics.FontSizeM, metrics.FontSizeM)
				}
				a.tabOrientation = tabsVertical
				m := a.messages
				labels := []string{m.ModuleWindows.Group, m.SettingsTabsGrouping, m.SettingsTerminalClipboard, m.SSHSync.NowRow, m.Tools.FilesPanelAutoOpen, m.Tools.FilesPreviewLimit, m.AISettings.MCPTransferDirectory, m.AISettings.ContextLines, m.AISettings.TargetLimit}
				cats := []settingsCategory{settingsGeneral, settingsAppearance, settingsTerminal, settingsConnection, settingsFiles, settingsFiles, settingsMCP, settingsAssistant, settingsAssistant}
				beforeModules := a.moduleWindows.modes
				beforeHTTP, beforeAgent := a.ai.settings.mcpMode, a.ai.settings.agentMode
				defer func() {
					if opens != 0 || len(world.configs) != 0 || len(a.sessions) != 0 || a.ai.settings.mcpEnabled || a.ai.settings.mcpMode != beforeHTTP || a.ai.settings.agentMode != beforeAgent || a.moduleWindows.modes != beforeModules || a.tabOrientation != tabsVertical {
						t.Errorf("search changed module/permission/orientation/session/service state")
					}
				}()
				var c gfx.Canvas
				frame := gfx.Size{Width: 820, Height: 580}
				paint := func() { c.Reset(); a.Paint(&c, frame) }
				observe := func(kind string, idx int, query, target string, cat settingsCategory, mandatory bool) {
					t.Helper()
					a.clearSettingsSearch()
					a.selectSettingsCategory(settingsGeneral)
					paint()
					if int(a.Theme().Metrics.FontSizeM+0.5) != int(z) || int(metrics.FontSizeM+0.5) != int(z) {
						t.Fatal("metrics changed")
					}
					if _, ok := hitByID(&c, hitSettingsSearch); !ok {
						t.Fatal("search hit absent")
					}
					typeInto(a, hitSettingsSearch, query)
					paint()
					if a.settings.search.String() != query || !a.settings.built {
						t.Fatal("query did not enter production search")
					}
					found, n := -1, 0
					for k := range a.settings.count {
						e := a.settings.results[k]
						if e.category == cat && e.label == target && e.anchor == target {
							found = k
							n++
						}
					}
					count := a.settings.count
					first := ""
					if count > 0 {
						first = a.settings.results[0].label
					}
					if n > 1 {
						t.Errorf("duplicate target %q", target)
					}
					if found < 0 {
						t.Logf("ALIAS kind=%s item=%d query=%q target=%q results=%d index=-1 first=%q opened=false", kind, idx, query, target, count, first)
						if mandatory {
							t.Errorf("current target absent: %s %q", kind, query)
						}
						return
					}
					if found > 0 {
						for k := 0; k <= found; k++ {
							if !a.Key(gfx.KeyEvent{Key: gfx.KeyDown, Target: hitSettingsSearch}).Handled {
								t.Fatal("Down not handled")
							}
							paint()
						}
						if a.settings.selected != found {
							t.Fatalf("index selection=%d want=%d", a.settings.selected, found)
						}
					}
					if _, ok := hitByID(&c, hitSettingsResultList.At(found)); !ok {
						t.Errorf("selected result %d not painted", found)
					}
					if !a.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: hitSettingsSearch}).Handled {
						t.Fatal("Enter not handled")
					}
					for range 3 {
						paint()
					}
					row, view := a.settings.declared.locateBox.Rect(), a.settings.declared.scroll.Rect()
					ok := a.settings.search.String() == "" && a.settingsCategory == cat && a.settings.locate == target && a.settings.declared.located && row.Height > 0 && row.Y >= view.Y-0.5 && row.Y < view.Bottom()
					t.Logf("ALIAS kind=%s item=%d query=%q target=%q results=%d index=%d first=%q opened=%t row_y=%.1f view=%.1f..%.1f", kind, idx, query, target, count, found, first, ok, row.Y, view.Y, view.Bottom())
					if !ok {
						t.Errorf("target not opened in viewport: %q category=%d want %d locate=%q", query, a.settingsCategory, cat, a.settings.locate)
					}
				}
				for j, target := range labels {
					observe("old", j, tc.old[j], target, cats[j], false)
					observe("current", j, target, target, cats[j], true)
				}
				for j, query := range tc.modes {
					observe("old-mode", j, query, m.AISettings.MCPMode, settingsMCP, false)
				}
				observe("current-mode-row", 0, m.AISettings.MCPMode, m.AISettings.MCPMode, settingsMCP, true)
				// Orientation is fixture eligibility only. In horizontal mode the vertical
				// grouping preference must not enter the index even through the old alias.
				a.tabOrientation = tabsHorizontal
				a.clearSettingsSearch()
				a.settings.search.Insert(tc.old[1])
				a.settingsSearching()
				for k := range a.settings.count {
					e := a.settings.results[k]
					if e.category == settingsAppearance && e.anchor == m.SettingsTabsGrouping {
						t.Error("horizontal orientation exposed vertical-only preference")
					}
				}
				a.tabOrientation = tabsVertical
			})
		}
	}
}

// Preserve live permission hints while adding only an index alias. This calls
// the listing function with a private copy of settings, never installs it or
// invokes a gate/setter/service. Native Windows/browser guards are separate.
func TestReviewOMPSettingsMCPAliasesHints(t *testing.T) {
	s := newTestState(t, freshOptions(t))
	s.setLanguage(i18n.Russian)
	m := s.messages.AISettings
	for _, mode := range []gate.Mode{gate.ModeAsk, gate.ModeObserve, gate.ModeAllowAll} {
		tmp := s.ai.settings
		tmp.mcpMode = mode
		tmp.agentMode = mode
		var http, agent []settingsEntry
		s.eachSettingsEntryWithAI(&tmp, func(e settingsEntry) {
			if e.category == settingsMCP && e.anchor == m.MCPMode {
				http = append(http, e)
			}
			if e.category == settingsMCP && e.anchor == m.AgentMode {
				agent = append(agent, e)
			}
		})
		if len(http) != 1 || len(agent) != 1 {
			t.Fatalf("entries HTTP=%d stdio=%d", len(http), len(agent))
		}
		want, wantAgent := "", ""
		if mode == gate.ModeAsk {
			want, wantAgent = m.MCPModeDesc, m.AgentModeDesc
		}
		if http[0].description != want || agent[0].description != wantAgent || !strings.Contains(http[0].search, "наблюдение запрашивать") || strings.Contains(agent[0].search, "наблюдение запрашивать") {
			t.Errorf("mode=%v hint or alias wrong: HTTP=%q stdio=%q", mode, http[0].description, agent[0].description)
		}
		t.Logf("HTTP mode=%v hint=%q stdio-hint=%q HTTP-alias=%t stdio-alias=%t", mode, http[0].description, agent[0].description, strings.Contains(http[0].search, "наблюдение запрашивать"), strings.Contains(agent[0].search, "наблюдение запрашивать"))
	}
	if s.ai.settings.mcpEnabled {
		t.Fatal("service enabled")
	}
	// Exercise the real search cache while its query remains in the field.
	// Mutate only this private in-memory fixture, never call a permission setter.
	before := s.ai.settings.mcpMode
	defer func() { s.ai.settings.mcpMode = before }()
	s.Click(hitSettings)
	s.settings.search.Insert("Наблюдение")
	for _, mode := range []gate.Mode{gate.ModeAsk, gate.ModeObserve, gate.ModeAllowAll, gate.ModeAsk} {
		s.ai.settings.mcpMode = mode
		if !s.settingsSearching() {
			t.Fatal("search inactive")
		}
		want := ""
		if mode == gate.ModeAsk {
			want = m.MCPModeDesc
		}
		count := 0
		for k := range s.settings.count {
			e := s.settings.results[k]
			if e.category == settingsMCP && e.anchor == m.MCPMode {
				count++
				if e.description != want {
					t.Errorf("stale cached hint for mode=%v: %q want %q", mode, e.description, want)
				}
			}
		}
		if count != 1 || s.ai.settings.mcpEnabled {
			t.Errorf("live alias count=%d or service enabled for mode=%v", count, mode)
		}
		t.Logf("HTTP live mode=%v target_count=%d want_hint=%q, service_disabled=%t", mode, count, want, !s.ai.settings.mcpEnabled)
	}
}

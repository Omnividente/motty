package workbench

import (
	"fmt"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"testing"
)

// Three historical row names expressly exercised in the upstream old-label test.
// Only locale and type size are changed, inside the ordinary temporary test profile.
func TestReview4245SearchUI(t *testing.T) {
	type languageCase struct {
		lang i18n.Language
		old  [3]string
	}
	cs := []languageCase{
		{i18n.English, [3]string{"Terminal context", "Connection limit", "Preview size limit"}},
		{i18n.Russian, [3]string{"Контекст терминала", "Лимит подключений", "Предельный размер файла для предпросмотра"}},
		{i18n.Chinese, [3]string{"终端上下文", "主机数量上限", "文件预览上限"}},
		{i18n.TraditionalChinese, [3]string{"終端機上下文", "主機數量上限", "檔案預覽上限"}},
	}
	for _, z := range []interfaceTextSize{interfaceTextSizeDefault, interfaceTextSizeMax} {
		for ci, tc := range cs {
			for qi := range 3 {
				for _, old := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/px%d/item%d/old%t", tc.lang, z, qi, old), func(t *testing.T) {
						w, o := newWorld(t)
						o = withSystemLanguages(o, cs[(ci+1)%4].lang.String())
						o.Group = NewGroup()
						a := newTestState(t, o)
						o.WindowID = 2
						b := newTestState(t, o)
						a.localShellMenu.loaded = true
						b.localShellMenu.loaded = true
						a.Click(hitSettings)
						b.Click(hitSettings)
						b.selectSettingsCategory(settingsGeneral)
						if a.language != cs[(ci+1)%4].lang {
							t.Fatal("starting locale")
						}
						clickSettingsChoice(t, b, b.settingsLanguageLabel(tc.lang))
						if a.language != tc.lang || b.language != tc.lang {
							t.Fatal("second-window locale did not reach open Settings")
						}
						defer a.setInterfaceTextSize(a.interfaceTextSize)
						a.setInterfaceTextSize(z)
						s := gfx.Size{Width: 820, Height: 580}
						var c gfx.Canvas
						paint := func() { c.Reset(); a.Paint(&c, s) }
						paint()
						target := []string{a.messages.AISettings.ContextLines, a.messages.AISettings.TargetLimit, a.messages.Tools.FilesPreviewLimit}[qi]
						cat := []settingsCategory{settingsAssistant, settingsAssistant, settingsFiles}[qi]
						query := target
						if old {
							query = tc.old[qi]
						}
						if _, ok := hitByID(&c, hitSettingsSearch); !ok {
							t.Fatal("no search control")
						}
						typeInto(a, hitSettingsSearch, query)
						paint()
						if a.settings.search.String() != query || !a.settings.built {
							t.Fatal("query not entered")
						}
						found := -1
						for i := range a.settings.count {
							r := a.settings.results[i]
							if r.label == target && r.category == cat {
								found = i
								break
							}
						}
						t.Logf("lang=%s px=%d historical=%t query=%q target=%q results=%d target_index=%d", tc.lang, z, old, query, target, a.settings.count, found)
						if found < 0 {
							t.Fatal("target absent")
						}
						if _, ok := hitByID(&c, hitSettingsResultList.At(found)); !ok {
							t.Fatal("target result is not visible")
						}
						if found > 0 {
							a.Click(hitSettingsResultList.At(found))
						}
						if !a.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: hitSettingsSearch}).Handled {
							t.Fatal("Enter")
						}
						for range 3 {
							paint()
						}
						row, v := a.settings.declared.locateBox.Rect(), a.settings.declared.scroll.Rect()
						if a.settings.locate != target || !a.settings.declared.located || a.settingsCategory != cat || a.settings.search.String() != "" || row.Height <= 0 || row.Y < v.Y-0.5 || row.Y >= v.Bottom() {
							t.Fatalf("wrong destination or viewport: locate=%q row_y=%g view=%g..%g", a.settings.locate, row.Y, v.Y, v.Bottom())
						}
						if len(w.configs) != 0 || len(a.sessions) != 0 || a.ai.settings.mcpEnabled {
							t.Fatal("unexpected session or service")
						}
					})
				}
			}
		}
	}
}

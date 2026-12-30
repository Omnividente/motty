package workbench

import (
	"fmt"
	"github.com/vivaui/viva/gfx"
	"motty/internal/ai/gate"
	"motty/internal/i18n"
	"strings"
	"testing"
)

// Only open the confirmation view, never confirm it or start either service.
func TestReview4245WarningView(t *testing.T) {
	langs := []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese}
	for i, lang := range langs {
		for _, z := range []interfaceTextSize{interfaceTextSizeDefault, interfaceTextSizeMax} {
			for _, http := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/px%d/http%t", lang, z, http), func(t *testing.T) {
					w, o := newWorld(t)
					from := langs[(i+1)%4]
					o = withSystemLanguages(o, from.String())
					o.Group = NewGroup()
					a := newTestState(t, o)
					o.WindowID = 2
					b := newTestState(t, o)
					a.Click(hitSettings)
					a.selectSettingsCategory(settingsMCP)
					b.Click(hitSettings)
					b.selectSettingsCategory(settingsGeneral)
					if a.language != from || b.language != from {
						t.Fatal("starting locale")
					}
					defer a.setInterfaceTextSize(a.interfaceTextSize)
					b.selectSettingsCategory(settingsAppearance)
					for n := 0; b.interfaceTextSize < z && n < 8; n++ {
						b.Click(hitSettingsTextSizeUp)
					}
					b.selectSettingsCategory(settingsGeneral)
					if a.interfaceTextSize != z || b.interfaceTextSize != z {
						t.Fatalf("shared Settings text size not established: A=%d B=%d want %d", a.interfaceTextSize, b.interfaceTextSize, z)
					}
					oldHTTP, oldAgent := a.ai.settings.mcpMode, a.ai.settings.agentMode
					if http {
						a.applyAIMCPMode(gate.ModeAllowAll)
					} else {
						a.applyAIAgentMode(gate.ModeAllowAll)
					}
					dialog := a.ai.cfg.dialog
					if (http && dialog != aiDialogMCPAllowAll) || (!http && dialog != aiDialogAgentAllowAll) {
						t.Fatal("pending dialog not shown")
					}
					check := func(stage string, l i18n.Language) {
						t.Helper()
						if a.interfaceTextSize != z || b.interfaceTextSize != z || int(a.Theme().Metrics.FontSizeM+0.5) != int(z) || int(metrics.FontSizeM+0.5) != int(z) {
							t.Fatalf("%s: shared size/model/theme mismatch A=%d B=%d theme=%.1f global=%.1f want %d", stage, a.interfaceTextSize, b.interfaceTextSize, a.Theme().Metrics.FontSizeM, metrics.FontSizeM, z)
						}
						if a.ai.cfg.dialog != dialog || a.language != l || a.ai.settings.mcpMode != oldHTTP || a.ai.settings.agentMode != oldAgent || a.ai.settings.mcpEnabled || len(w.configs) != 0 {
							t.Fatal("pending view changed mode, started service/dial, or lost dialog/locale")
						}
						var c gfx.Canvas
						frame := gfx.Size{Width: 820, Height: 580}
						a.Paint(&c, frame)
						m := i18n.For(l).AISettings
						expected := m.AgentAllowAllBody
						if http {
							expected = m.MCPAllowAllBody
						}
						compact := func(s string) string { return strings.Join(strings.Fields(s), "") }
						var modal []string
						var off int
						var cancel, action bool
						for _, x := range c.Texts() {
							if x.Layer < dialogLayer {
								continue
							}
							modal = append(modal, x.Value)
							if x.Value == a.messages.Cancel {
								cancel = true
							}
							if x.Value == m.MCPAllowAllConfirm {
								action = true
							}
							if x.Bounds.Y < -1 || x.Bounds.Bottom() > 581 {
								off++
							}
						}
						if len(modal) < 4 || modal[0] != m.MCPAllowAllTitle || modal[len(modal)-2] != a.messages.Cancel || modal[len(modal)-1] != m.MCPAllowAllConfirm || !cancel || !action {
							t.Fatalf("%s: wrong modal title/footer in %q", stage, modal)
						}
						body := compact(strings.Join(modal[1:len(modal)-2], " "))
						src := compact(expected)
						full := body == src
						if !full && !(strings.HasSuffix(body, "…") && len(body) > 10 && strings.HasPrefix(src, strings.TrimSuffix(body, "…"))) {
							t.Fatalf("%s: body not current locale/prefix: %q, wanted %q", stage, body, expected)
						}
						if off > 0 {
							t.Errorf("%s: %d modal text rectangle(s) crossed viewport", stage, off)
						}
						risk := map[i18n.Language][]string{i18n.English: {"data loss"}, i18n.Russian: {"потере данных"}, i18n.Chinese: {"数据丢失"}, i18n.TraditionalChinese: {"資料遺失", "資料丟失"}}
						trust := map[i18n.Language][]string{i18n.English: {"trusted clients"}, i18n.Russian: {"доверенных клиентов"}, i18n.Chinese: {"可信客户端", "信任接入客户端"}, i18n.TraditionalChinese: {"可信用戶端", "信任接入用戶端"}}
						has := func(h string, w []string) bool {
							for _, v := range w {
								if strings.Contains(h, compact(v)) {
									return true
								}
							}
							return false
						}
						t.Logf("%s lang=%s px=%d full=%v lines=%d risk(catalog,paint)=%v,%v trust(catalog,paint)=%v,%v body_lines=%q", stage, l, z, full, len(modal)-3, has(src, risk[l]), has(body, risk[l]), has(src, trust[l]), has(body, trust[l]), modal[1:len(modal)-2])
					}
					check("before-switch", from)
					clickSettingsChoice(t, b, b.settingsLanguageLabel(lang))
					check("after-switch", lang)
					a.aiDialogClick(hitAISetConfirmCancel)
					if a.ai.cfg.dialog == dialog || a.ai.settings.mcpMode != oldHTTP || a.ai.settings.agentMode != oldAgent || a.ai.settings.mcpEnabled || len(w.configs) != 0 {
						t.Fatal("cancel must not change service or mode")
					}
				})
			}
		}
	}
}

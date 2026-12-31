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

func review4635Fold(s string) string { return strings.Join(strings.Fields(s), "") }

type review4635Frame struct {
	text   string
	cancel gfx.Hit
	title  gfx.Rect
}

func review4635Visible(t *testing.T, snap app.Snapshot, a *State) review4635Frame {
	t.Helper()
	title, _, action := a.aiConfirmTexts()
	var v review4635Frame
	var confirm gfx.Hit
	for _, h := range snap.Hits {
		if h.Role != gfx.RoleButton || h.IsLabel || h.Backdrop {
			continue
		}
		if h.Label == a.messages.Cancel {
			v.cancel = h
		}
		if h.Label == action {
			confirm = h
		}
	}
	for _, x := range snap.Texts {
		if x.Layer == dialogLayer && x.Value == title {
			v.title = x.Bounds
			break
		}
	}
	if v.title.Width == 0 || v.cancel.Bounds.Width == 0 || confirm.Bounds.Width == 0 {
		t.Fatal("missing title or footer")
	}
	for _, h := range []gfx.Hit{v.cancel, confirm} {
		if h.Bounds.X < 0 || h.Bounds.Y < 0 || h.Bounds.Right() > 820.5 || h.Bounds.Bottom() > 580.5 {
			t.Fatal("footer outside viewport")
		}
	}
	for _, x := range snap.Texts {
		if x.Layer != dialogLayer || x.Value == title || x.Value == a.messages.Cancel || x.Value == action {
			continue
		}
		if x.Bounds.Y < v.title.Bottom()-.5 || x.Bounds.Bottom() > v.cancel.Bounds.Y+.5 {
			continue
		}
		if x.HasClip && (x.Bounds.Y < x.ClipOf.Y-.5 || x.Bounds.Bottom() > x.ClipOf.Bottom()+.5) {
			continue
		}
		v.text += review4635Fold(x.Value)
	}
	return v
}
func TestReview4635Independent(t *testing.T) {
	langs := []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese}
	for i, lang := range langs {
		for _, sz := range []interfaceTextSize{interfaceTextSizeDefault, interfaceTextSizeMax} {
			for _, http := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/http%v", lang, sz, http), func(t *testing.T) {
					w, o := newWorld(t)
					from := langs[(i+1)%len(langs)]
					o = withSystemLanguages(o, from.String())
					o.Group = NewGroup()
					a := newTestState(t, o)
					o.WindowID = 2
					b := newTestState(t, o)
					defer a.setInterfaceTextSize(a.interfaceTextSize)
					a.Click(hitSettings)
					a.selectSettingsCategory(settingsMCP)
					b.Click(hitSettings)
					b.selectSettingsCategory(settingsAppearance)
					for k := 0; b.interfaceTextSize < sz && k < 8; k++ {
						b.Click(hitSettingsTextSizeUp)
					}
					b.selectSettingsCategory(settingsGeneral)
					h0, s0 := a.ai.settings.mcpMode, a.ai.settings.agentMode
					dialog := aiDialogAgentAllowAll
					if http {
						dialog = aiDialogMCPAllowAll
						a.applyAIMCPMode(gate.ModeAllowAll)
					} else {
						a.applyAIAgentMode(gate.ModeAllowAll)
					}
					d := modalEventDriverSize(t, a, 820, 580)
					paint := func() app.Snapshot {
						t.Helper()
						if err := d.Paint(); err != nil {
							t.Fatal(err)
						}
						return d.Snapshot()
					}
					guard := func(pending bool) {
						t.Helper()
						if a.ai.settings.mcpMode != h0 || a.ai.settings.agentMode != s0 || a.ai.settings.mcpEnabled || len(w.configs) != 0 {
							t.Fatal("mode, endpoint, or dial changed")
						}
						if pending && a.ai.cfg.dialog != dialog {
							t.Fatal("pending dialog changed")
						}
						if !pending && a.ai.cfg.dialog != aiDialogNone {
							t.Fatal("cancel failed")
						}
					}
					clickCancel := func() {
						v := review4635Visible(t, paint(), a)
						if err := d.Click(v.cancel.Bounds.X+v.cancel.Bounds.Width/2, v.cancel.Bounds.Y+v.cancel.Bounds.Height/2); err != nil {
							t.Fatal(err)
						}
						paint()
						guard(false)
					}
					check := func(stage string, l i18n.Language) {
						t.Helper()
						guard(true)
						if a.language != l || b.language != l || a.interfaceTextSize != sz || int(a.Theme().Metrics.FontSizeM+.5) != int(sz) {
							t.Fatal("shared locale/size not established")
						}
						m := i18n.For(l).AISettings
						src := m.AgentAllowAllBody
						if http {
							src = m.MCPAllowAllBody
						}
						src = review4635Fold(src)
						v := review4635Visible(t, paint(), a)
						top := v.text
						full := top == src
						wheel := false
						last := full
						if !full {
							if !strings.HasPrefix(src, strings.TrimSuffix(top, "…")) || len(top) < 4 {
								t.Fatalf("%s wrong language, body or prefix", stage)
							}
							if err := d.Scroll(gfx.ScrollEvent{X: v.title.X + 35, Y: v.title.Bottom() + 35, DeltaY: 1400, Precise: true}); err != nil {
								t.Fatal(err)
							}
							end := review4635Visible(t, paint(), a).text
							wheel = end != top
							last = wheel && len(end) > 4 && strings.HasSuffix(src, end) && !strings.Contains(end, "…")
							if !last {
								t.Errorf("%s final line not reachable", stage)
							}
						}
						t.Logf("stage=%s locale=%s px=%d http=%v completeFirstFrame=%v wheelMoved=%v completeFinalLine=%v", stage, l, sz, http, full, wheel, last)
					}
					check("before-switch", from)
					clickSettingsChoice(t, b, b.settingsLanguageLabel(lang))
					check("after-switch", lang)
					clickCancel()
				})
			}
		}
	}
}

// Exercise independently wheel and keyboard routes with a unique tail beyond the viewport.
// The historical implementation implemented wheel only; retain that distinction.
func TestReview4635Overflow(t *testing.T) {
	for _, key := range []bool{false, true} {
		t.Run(fmt.Sprintf("keyboard%v", key), func(t *testing.T) {
			w, o := newWorld(t)
			a := newTestState(t, o)
			a.setLanguage(i18n.Russian)
			defer a.setInterfaceTextSize(a.interfaceTextSize)
			a.setInterfaceTextSize(interfaceTextSizeMax)
			a.Click(hitSettings)
			a.selectSettingsCategory(settingsMCP)
			h0, s0 := a.ai.settings.mcpMode, a.ai.settings.agentMode
			a.applyAIMCPMode(gate.ModeAllowAll)
			a.ai.cfg.notice = strings.Repeat("Проверка отображения длинного уведомления. ", 24) + "Конец сообщения 4635."
			d := modalEventDriverSize(t, a, 820, 580)
			snap := func() app.Snapshot {
				t.Helper()
				if e := d.Paint(); e != nil {
					t.Fatal(e)
				}
				return d.Snapshot()
			}
			init := snap()
			v := review4635Visible(t, init, a)
			tail := review4635Fold("Конец сообщения 4635.")
			if strings.HasSuffix(v.text, tail) {
				t.Fatal("synthetic notice did not overflow")
			}
			if init.Focused != v.cancel.ID {
				t.Fatal("initial focus not on cancel")
			}
			top := v.text
			var moved bool
			var count int
			for k := 0; k < 8 && !strings.HasSuffix(v.text, tail); k++ {
				var e error
				if key {
					e = d.Key(gfx.KeyPageDown, 0)
				} else {
					e = d.Scroll(gfx.ScrollEvent{X: v.title.X + 35, Y: v.title.Bottom() + 35, DeltaY: 1400, Precise: true})
				}
				if e != nil {
					t.Fatal(e)
				}
				p := snap()
				if p.Focused != init.Focused {
					t.Errorf("focus moved")
				}
				v = review4635Visible(t, p, a)
				moved = moved || v.text != top
				count++
			}
			last := strings.HasSuffix(v.text, tail)
			if !last || !moved {
				t.Error("could not reach full final line")
			}
			reset := false
			if key {
				for k := 0; k < count; k++ {
					if e := d.Key(gfx.KeyPageUp, 0); e != nil {
						t.Fatal(e)
					}
					p := snap()
					if p.Focused != init.Focused {
						t.Error("focus moved on PageUp")
					}
					v = review4635Visible(t, p, a)
				}
				reset = v.text == top
				if !reset {
					t.Error("PageUp did not restore original text")
				}
			}
			if e := d.Click(v.cancel.Bounds.X+v.cancel.Bounds.Width/2, v.cancel.Bounds.Y+v.cancel.Bounds.Height/2); e != nil {
				t.Fatal(e)
			}
			snap()
			if a.ai.cfg.dialog != aiDialogNone || a.ai.settings.mcpEnabled || a.ai.settings.mcpMode != h0 || a.ai.settings.agentMode != s0 || len(w.configs) != 0 {
				t.Fatal("cancel or unchanged mode/endpoint/dial guard failed")
			}
			t.Logf("keyboard=%v steps=%d moved=%v fullFinalLine=%v topRestored=%v cancel=true unchangedModes=true dials=0", key, count, moved, last, reset)
		})
	}
}

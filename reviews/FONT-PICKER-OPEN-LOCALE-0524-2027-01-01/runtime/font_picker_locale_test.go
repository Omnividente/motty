package workbench

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Headless source test. Open the production picker and wait for its real list
// effect fed by deterministic family providers. Click the language in another
// window; do not type into, reopen or explicitly refresh the picker after that.
func TestReviewFontPickerLocale(t *testing.T) {
	type choice struct {
		label, family string
		face          gfx.MonoFace
	}
	labels := func(kind fontPickerKind, lang i18n.Language, names []string, q string) []choice {
		m := i18n.For(lang)
		var all, out []choice
		switch kind {
		case pickTerminalFont:
			all = append(all, choice{label: m.SettingsTerminalFontSystem, face: gfx.MonoSystem}, choice{label: m.SettingsTerminalFontClassic, face: gfx.MonoClassic})
		case pickInterfaceFont:
			all = append(all, choice{label: m.SettingsInterfaceFontDefault})
		}
		for _, n := range names {
			all = append(all, choice{label: n, family: n})
		}
		for _, c := range all {
			if strings.Contains(strings.ToLower(c.label), strings.ToLower(q)) {
				out = append(out, c)
			}
		}
		return out
	}
	for _, src := range []i18n.Language{i18n.English, i18n.Russian} {
		dst := i18n.Russian
		if src == dst {
			dst = i18n.English
		}
		for _, dim := range []struct{ w, h, px int }{{1400, 900, 14}, {820, 580, 18}} {
			for _, kind := range []fontPickerKind{pickTerminalFont, pickInterfaceFont, pickFallbackFont} {
				ids := []string{"empty", "installed"}
				if kind != pickFallbackFont {
					ids = append(ids, "leaves", "enters")
				}
				kn := map[fontPickerKind]string{pickTerminalFont: "terminal", pickInterfaceFont: "interface", pickFallbackFont: "fallback"}[kind]
				for _, id := range ids {
					t.Run(fmt.Sprintf("%s-%s/%d/%s/%s", src, dst, dim.w, kn, id), func(t *testing.T) {
						names := []string{}
						for i := 0; i < 14; i++ {
							names = append(names, fmt.Sprintf("Fixture Face %02d", i))
						}
						_, opt := newWorld(t)
						opt.Group = NewGroup()
						opt.MonoFamilies = func() []string { return slices.Clone(names) }
						opt.FontFamilies = func() []string { return slices.Clone(names) }
						opt.SetInterfaceFont = func(string, int, int) bool { return true }
						opt.FontWeights = func(string) []int { return []int{300, 400, 700, 800} }
						opt.MonoFaceWeights = func(gfx.MonoFace) []int { return []int{300, 400, 700, 800} }
						if err := saveState(opt.StatePath, savedState{Language: src.String(), InterfaceTextSize: dim.px, TerminalFontMain: 400, TerminalFontBold: 700}); err != nil {
							t.Fatal(err)
						}
						a := newTestState(t, opt)
						opt.WindowID = 2
						b := newTestState(t, opt)
						a.localShellMenu.loaded = true
						b.localShellMenu.loaded = true
						if a.language != src || b.language != src || int(a.Theme().Metrics.FontSizeM+.5) != dim.px {
							t.Fatal("locale/geometry fixture")
						}
						a.Click(hitSettings)
						b.Click(hitSettings)
						open := func() {
							switch kind {
							case pickTerminalFont:
								a.Click(hitSettingsFontPick)
							case pickInterfaceFont:
								a.Click(hitInterfaceFontChoose)
							case pickFallbackFont:
								a.Click(hitSettingsFallbackAdd)
							}
							if a.modal != modalFontPicker || a.fonts.kind != kind {
								t.Fatalf("picker not open: %d", a.modal)
							}
							waitForPicker(t, a, func() bool { return !a.pickerList().loading })
							if !slices.Equal(a.pickerList().installed, names) {
								t.Fatalf("family list not settled: %v", a.pickerList().installed)
							}
						}
						size := gfx.Size{Width: float32(dim.w), Height: float32(dim.h)}
						var c gfx.Canvas
						paint := func() { c.Reset(); a.Paint(&c, size) }
						queryFor := func(l i18n.Language) string {
							m := i18n.For(l)
							if kind == pickTerminalFont {
								return m.SettingsTerminalFontClassic
							}
							return m.SettingsInterfaceFontDefault
						}
						query := ""
						switch id {
						case "installed":
							query = "Fixture Face"
						case "leaves":
							query = queryFor(src)
						case "enters":
							query = queryFor(dst)
						}
						open()
						paint()
						if query != "" {
							typeInto(a, hitFontPickerSearch, query)
							paint()
						}
						if id == "installed" {
							for k := 0; k < 11; k++ {
								if !a.Key(gfx.KeyEvent{Key: gfx.KeyDown, Target: hitFontPickerSearch}).Handled {
									t.Fatal("Down ignored")
								}
							}
							paint()
						} else if kind == pickTerminalFont && id == "empty" {
							a.Key(gfx.KeyEvent{Key: gfx.KeyDown, Target: hitFontPickerSearch})
							paint()
						}
						if id == "installed" && kind != pickFallbackFont {
							e := a.fonts.entries[a.fonts.filtered[a.fonts.selected]]
							waitForPicker(t, a, func() bool { return len(a.entryWeights(e)) > 0 })
							// The pending values are seeded as in the stock weight tests. They must
							// actually be drawn in the dropdowns and must never reach saved state.
							a.fonts.weightMain, a.fonts.weightBold = 300, 800
							paint()
						}
						assertFrame := func(stage string, lang i18n.Language, q string) bool {
							t.Helper()
							paint()
							m := i18n.For(lang)
							want := labels(kind, lang, names, q)
							texts := settingsTexts(&c)
							title := m.Tools.FontPickerTitle
							switch kind {
							case pickInterfaceFont:
								title = m.SettingsInterfaceFont
							case pickFallbackFont:
								title = m.Tools.FontFallbackPickerTitle
							}
							ch, cok := hitByID(&c, hitFontPickerCancel)
							okh, ook := hitByID(&c, hitFontPickerConfirm)
							sh, sok := hitByID(&c, hitFontPickerSearch)
							if a.modal != modalFontPicker || a.language != lang || a.fonts.search.String() != q || !texts[title] || !texts[m.Cancel] || !texts[m.Tools.FontPickerConfirm] || !cok || ch.Label != m.Cancel || !ook || !sok || sh.Label != title {
								t.Fatalf("%s live chrome/query: title=%q text=%t cancel=%q hit=%v confirm=%q hit=%v search=%q live=%t", stage, title, texts[title], ch.Label, cok, okh.Label, ook, sh.Label, sok)
							}
							// The native textfield paints the placeholder only while its editor is empty.
							if q == "" && !texts[m.Tools.FontPickerPlaceholder] {
								t.Fatalf("%s placeholder %q is not painted", stage, m.Tools.FontPickerPlaceholder)
							}
							f := &a.fonts
							same := len(want) == len(f.filtered)
							var shown []string
							for i, idx := range f.filtered {
								e := f.entries[idx]
								if i >= len(want) || want[i] != (choice{e.label, e.family, e.face}) {
									same = false
								}
								if h, ok := hitByID(&c, hitFontPickerItemList.At(i)); ok && !h.Offscreen && h.Bounds.Height > 0 {
									shown = append(shown, h.Label)
									if h.Label != e.label || h.Selected != (i == f.selected) || !texts[e.label] {
										t.Fatalf("%s painted and semantic row mismatch: row=%d entry=%q hit=%q painted=%t", stage, i, e.label, h.Label, texts[e.label])
									}
								}
							}
							if (len(want) == 0) != okh.Disabled || (len(want) == 0) != texts[m.Tools.FontPickerEmpty] {
								same = false
							}
							if len(f.filtered) > 0 && len(shown) == 0 {
								t.Fatal("nonempty list painted no row")
							}
							t.Logf("FRAME stage=%s locale=%s kind=%s query=%q rows=%d expected=%d current=%t visible=%q selected=%d scroll=%.0f disabled=%t", stage, lang, kn, q, len(f.filtered), len(want), same, shown, f.selected, f.scroll, okh.Disabled)
							return same
						}
						if !assertFrame("initial", src, query) {
							t.Fatal("initial oracle mismatch")
						}
						f := &a.fonts
						oldIndex, oldScroll := f.selected, f.scroll
						if id == "installed" && (oldIndex != 11 || oldScroll <= 0) {
							t.Fatal("selection/scroll fixture")
						}
						prevMain, prevBold := f.weightMain, f.weightBold
						if id == "installed" && kind != pickFallbackFont {
							texts := settingsTexts(&c)
							if !texts["Light"] || !texts["ExtraBold"] {
								t.Fatal("both pending weight choices must be painted")
							}
						}
						to := b.messages.SettingsLanguageRussian
						if dst == i18n.English {
							to = b.messages.SettingsLanguageEnglish
						}
						clickSettingsChoice(t, b, to)
						if !assertFrame("switched", dst, query) {
							t.Errorf("stale built-in rows or stale membership after second-window switch")
						}
						if id == "installed" || id == "empty" {
							if oldIndex != f.selected || oldScroll != f.scroll {
								t.Errorf("surviving row or scroll changed: (%d,%g) to (%d,%g)", oldIndex, oldScroll, f.selected, f.scroll)
							}
							if f.weightMain != prevMain || f.weightBold != prevBold {
								t.Error("surviving row lost its pending weights")
							}
						}
						if id == "installed" && kind != pickFallbackFont {
							texts := settingsTexts(&c)
							if !texts["Light"] || !texts["ExtraBold"] {
								t.Error("surviving family lost visible pending weights")
							}
						}
						cancel := func() {
							a.Click(hitFontPickerCancel)
							if a.modal != modalNone {
								t.Fatal("Cancel did not close the picker")
							}
						}
						cancel()
						open()
						if !assertFrame("reopened", dst, "") {
							t.Fatal("reopen did not restore accurate rows")
						}
						cancel()
						saved, _, err := loadState(opt.StatePath)
						if err != nil {
							t.Fatal(err)
						}
						if saved.Language != dst.String() || saved.TerminalFontMain != 400 || saved.TerminalFontBold != 700 || saved.InterfaceFont != "" || saved.InterfaceFontMain != 0 || saved.InterfaceFontBold != 0 || saved.TerminalFontFamily != "" || len(saved.TerminalFontFallbacks) != 0 || a.fonts.classic || a.fonts.family != "" || a.uiFont.family != "" || len(a.sessions) != 0 || len(b.sessions) != 0 {
							t.Fatal("cancel or reopen changed a saved font setting or started a session")
						}
						t.Logf("GUARD kind=%s mode=%s lang=%s font_px=%d cancels=2 saved_fonts_unchanged=true sessions=0", kn, id, dst, dim.px)
					})
				}
			}
		}
	}
}

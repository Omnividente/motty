package workbench

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Separate fixture and oracle. Installed names deliberately collide with built-in labels.
// A real grouped second window changes the language; the active picker is not reopened.
func TestIndependentFontPickerRoundTrip(t *testing.T) {
	type trial struct {
		name          string
		kind          fontPickerKind
		query, target string
		saved         bool
	}
	for _, tc := range []trial{
		{"terminal-identical-caption", pickTerminalFont, "System Mono", "System Mono", false},
		{"terminal-scroll", pickTerminalFont, "Mono", "Mono Sample 09", false},
		{"interface-identical-caption", pickInterfaceFont, "Default", "Default", false},
		{"interface-zero-to-one", pickInterfaceFont, "По умолчанию", "", false},
		{"fallback-invariant", pickFallbackFont, "Mono", "Mono Sample 09", false},
		{"terminal-validation", pickTerminalFont, "Mono", "Mono Sample 09", true},
		{"interface-validation", pickInterfaceFont, "Mono", "Mono Sample 09", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fam := []string{"Default", "System Mono"}
			for i := 0; i < 13; i++ {
				fam = append(fam, fmt.Sprintf("Mono Sample %02d", i))
			}
			w, o := newWorld(t)
			o = withSystemLanguages(o, "en")
			s := savedState{Language: "en", InterfaceTextSize: 18}
			if tc.saved {
				if tc.kind == pickInterfaceFont {
					s.InterfaceFont = "Mono Sample 00"
				} else {
					s.TerminalFontFamily = "Mono Sample 00"
				}
			}
			if err := saveState(o.StatePath, s); err != nil {
				t.Fatal(err)
			}
			o.Group = NewGroup()
			o.MonoFamilies = func() []string { return slices.Clone(fam) }
			o.FontFamilies = func() []string { return fam }
			o.FontWeights = func(string) []int { return []int{300, 400, 700} }
			o.SetInterfaceFont = func(string, int, int) bool { return true }
			a := newTestState(t, o)
			ob := o
			ob.WindowID = 2
			ob.FontFamilies = func() []string { return slices.Clone(fam) }
			b := newTestState(t, ob)
			b.Click(hitSettings)
			// The provider returns new backing arrays of identical names. Wait for the
			// production revalidation to store this particular result, not a fixed sleep.
			awaitValidation := func(delivered []string) {
				t.Helper()
				waitFor(t, a, func() bool {
					seen := a.fonts.all.installed
					if tc.kind == pickInterfaceFont {
						seen = a.uiFont.installed
					}
					return len(seen) > 0 && &seen[0] == &delivered[0]
				})
			}
			if tc.saved {
				awaitValidation(fam)
			}
			size := gfx.Size{Width: 820, Height: 580}
			var c gfx.Canvas
			paint := func() { c.Reset(); a.Paint(&c, size) }
			a.Click(hitSettings)
			open := func() {
				switch tc.kind {
				case pickTerminalFont:
					a.Click(hitSettingsFontPick)
				case pickFallbackFont:
					a.Click(hitSettingsFallbackAdd)
				case pickInterfaceFont:
					a.Click(hitInterfaceFontChoose)
				}
				if a.modal != modalFontPicker {
					t.Fatal("picker not opened")
				}
			}
			open()
			waitForPicker(t, a, func() bool { return !a.pickerList().loading })
			paint()
			typeInto(a, hitFontPickerSearch, tc.query)
			paint()
			if tc.target != "" {
				target := -1
				for i, k := range a.fonts.filtered {
					if a.fonts.entries[k].family == tc.target {
						target = i
						break
					}
				}
				if target < 0 {
					t.Fatal("fixture target missing")
				}
				for a.fonts.selected != target {
					key := gfx.KeyDown
					if a.fonts.selected > target {
						key = gfx.KeyUp
					}
					if !a.Key(gfx.KeyEvent{Key: key, Target: hitFontPickerSearch}).Handled {
						t.Fatal("row navigation ignored")
					}
					paint()
				}
				if tc.kind != pickFallbackFont {
					waitForPicker(t, a, func() bool { return len(a.fonts.weights[tc.target]) != 0 })
					// Opening the settings can also finish a startup family read. Select again after it
					// and the independent weight read have both settled, not during startup.
					paint()
					for a.fonts.selected != target {
						key := gfx.KeyDown
						if a.fonts.selected > target {
							key = gfx.KeyUp
						}
						if !a.Key(gfx.KeyEvent{Key: key, Target: hitFontPickerSearch}).Handled {
							t.Fatal("cannot restore fixture selection")
						}
						paint()
					}
					// Stock picker tests set the same two pending values the weight widgets bind.
					a.fonts.weightMain, a.fonts.weightBold = 300, 700
					paint()
				}
			}
			oracle := func(stage string, lang i18n.Language) {
				t.Helper()
				paint()
				m := i18n.For(lang)
				if a.language != lang || a.fonts.search.String() != tc.query || a.modal != modalFontPicker {
					t.Fatal("locale, modal or untouched query changed")
				}
				expect := []string{}
				if tc.kind == pickTerminalFont {
					expect = append(expect, m.SettingsTerminalFontSystem, m.SettingsTerminalFontClassic)
				}
				if tc.kind == pickInterfaceFont {
					expect = append(expect, m.SettingsInterfaceFontDefault)
				}
				expect = append(expect, fam...)
				expect = slices.DeleteFunc(expect, func(label string) bool { return !strings.Contains(strings.ToLower(label), strings.ToLower(tc.query)) })
				got := []string{}
				for _, k := range a.fonts.filtered {
					got = append(got, a.fonts.entries[k].label)
				}
				membership := slices.Equal(expect, got)
				h, ok := hitByID(&c, hitFontPickerConfirm)
				if !ok {
					t.Fatal("confirm hit absent")
				}
				conf := h.Disabled == (len(expect) == 0)
				cancel, ok := hitByID(&c, hitFontPickerCancel)
				if !ok || cancel.Label != m.Cancel {
					t.Fatal("cancel not live")
				}
				title := m.Tools.FontPickerTitle
				if tc.kind == pickInterfaceFont {
					title = m.SettingsInterfaceFont
				}
				if tc.kind == pickFallbackFont {
					title = m.Tools.FontFallbackPickerTitle
				}
				if !settingsTexts(&c)[title] {
					t.Fatal("live title not painted")
				}
				actual := "none"
				visible := len(got) == 0
				offset := float32(0)
				if len(got) > 0 {
					row := a.fonts.selected
					if row < 0 || row >= len(got) {
						t.Fatal("selection outside results")
					}
					e := a.fonts.entries[a.fonts.filtered[row]]
					actual = e.family
					if actual == "" {
						actual = "<built-in>"
					}
					hit, ok := hitByID(&c, hitFontPickerItemList.At(row))
					visible = ok && !hit.Offscreen && hit.Bounds.Height > 0 && hit.Selected && hit.Label == got[row] && settingsTexts(&c)[got[row]]
					offset = float32(row)*fontPickerRowStep - a.fonts.scroll
				}
				wanted := tc.target
				if wanted == "" {
					if len(expect) == 0 {
						wanted = "none"
					} else {
						wanted = "<built-in>"
					}
				}
				kept := actual == wanted
				weights := true
				if tc.target != "" && tc.kind != pickFallbackFont {
					weights = a.fonts.weightMain == 300 && a.fonts.weightBold == 700
				}
				t.Logf("ROW stage=%s locale=%s rows=%d/%d selected=%q visible=%t offset=%.0f scroll=%.0f query_ok=true weight_ok=%t confirm_ok=%t", stage, lang, len(got), len(expect), actual, visible, offset, a.fonts.scroll, weights, conf)
				if !membership || !conf || !kept || !visible || !weights {
					if stage == "initial" {
						t.Fatalf("invalid initial fixture: membership=%v confirm=%v selected=%v visible=%v weights=%v", membership, conf, kept, visible, weights)
					}
					t.Errorf("membership=%v confirm=%v selected=%v visible=%v weights=%v", membership, conf, kept, visible, weights)
				}
			}
			oracle("initial", i18n.English)
			for _, l := range []i18n.Language{i18n.Russian, i18n.English} {
				label := b.messages.SettingsLanguageRussian
				if l == i18n.English {
					label = b.messages.SettingsLanguageEnglish
				}
				fresh := slices.Clone(fam)
				if tc.saved {
					// Capture the exact backing array for this switch's read(s). Initial
					// asynchronous reads cannot satisfy the post-switch proof.
					a.options.FontFamilies = func() []string { return fresh }
				}
				clickSettingsChoice(t, b, label)
				oracle("before-wake", l)
				if tc.saved {
					awaitValidation(fresh)
					oracle("after-validation", l)
				}
			}
			a.Click(hitFontPickerCancel)
			if a.modal != modalNone {
				t.Fatal("cancel not applied")
			}
			saved, _, err := loadState(o.StatePath)
			if err != nil || saved.Language != "en" || saved.TerminalFontFamily != s.TerminalFontFamily || saved.InterfaceFont != s.InterfaceFont || saved.TerminalFontMain != 0 || saved.TerminalFontBold != 0 || saved.InterfaceFontMain != 0 || saved.InterfaceFontBold != 0 || len(saved.TerminalFontFallbacks) != 0 || len(w.configs) != 0 || len(a.sessions) != 0 {
				t.Fatal("cancel/draft or dial isolation failed")
			}
			open()
			paint()
			if a.fonts.search.String() != "" {
				t.Fatal("fresh open kept old query")
			}
			a.Click(hitFontPickerCancel)
			t.Log("GUARD two Cancels; saved families/weights unchanged; no dial or session")
		})
	}
}

// An unrelated same-language setting triggers actual asynchronous revalidation.
// A genuinely changed inventory must not be hidden by the locale/search cache.
func TestIndependentFontPickerInventory(t *testing.T) {
	w, o := newWorld(t)
	seed := savedState{Language: "en", InterfaceFont: "Lab Saved", InterfaceTextSize: 14}
	if err := saveState(o.StatePath, seed); err != nil {
		t.Fatal(err)
	}
	o.Group = NewGroup()
	o.SetInterfaceFont = func(string, int, int) bool { return true }
	o.FontWeights = func(string) []int { return []int{300, 400, 700} }
	sets := [][]string{{"Lab A", "Lab Saved", "Lab Highlight", "Other"}, {"Lab Added", "Lab Highlight", "Lab Saved", "Unrelated"}, {"Lab Added", "Lab Saved", "Other"}}
	o.FontFamilies = func() []string { return sets[0] }
	a := newTestState(t, o)
	ob := o
	ob.WindowID = 2
	ob.FontFamilies = func() []string { return slices.Clone(sets[0]) }
	b := newTestState(t, ob)
	b.Click(hitSettings)
	b.selectSettingsCategory(settingsAppearance)
	settle := func(f []string) {
		t.Helper()
		waitFor(t, a, func() bool { return len(a.uiFont.installed) > 0 && &a.uiFont.installed[0] == &f[0] })
	}
	settle(sets[0])
	a.Click(hitSettings)
	a.Click(hitInterfaceFontChoose)
	var c gfx.Canvas
	paint := func() { c.Reset(); a.Paint(&c, gfx.Size{Width: 1400, Height: 900}) }
	paint()
	typeInto(a, hitFontPickerSearch, "Lab")
	paint()
	for row, id := range a.fonts.filtered {
		if a.fonts.entries[id].family == "Lab Highlight" {
			clickFontPickerRow(t, a, row)
			break
		}
	}
	waitForPicker(t, a, func() bool { return len(a.fonts.weights["Lab Highlight"]) > 0 })
	paint()
	for row, id := range a.fonts.filtered {
		if a.fonts.entries[id].family == "Lab Highlight" {
			clickFontPickerRow(t, a, row)
			break
		}
	}
	a.fonts.weightMain, a.fonts.weightBold = 300, 700
	for j, desired := range []string{"Lab Highlight", "Lab Highlight", "Lab Saved"} {
		if j > 0 {
			next := sets[j]
			a.options.FontFamilies = func() []string { return next }
			b.Click(hitSettingsTextSizeUp)
			settle(next)
		}
		paint()
		got := []string{}
		for _, k := range a.fonts.filtered {
			got = append(got, a.fonts.entries[k].family)
		}
		expect := slices.DeleteFunc(slices.Clone(sets[j]), func(s string) bool { return !strings.HasPrefix(s, "Lab") })
		row := a.fonts.selected
		hit, ok := hitByID(&c, hitFontPickerItemList.At(row))
		if row < 0 || row >= len(got) {
			t.Fatal("selection outside inventory")
		}
		visible := ok && !hit.Offscreen && hit.Selected && hit.Label == got[row] && settingsTexts(&c)[got[row]]
		t.Logf("INVENTORY step=%d entries=%v chosen=%q visible=%t current=%q", j, got, got[row], visible, a.uiFont.family)
		if !slices.Equal(got, expect) || !visible || got[row] != desired || a.language != i18n.English || a.fonts.search.String() != "Lab" || a.uiFont.family != seed.InterfaceFont {
			t.Errorf("inventory or stable selection mismatch")
		}
	}
	a.Click(hitFontPickerCancel)
	s, _, err := loadState(o.StatePath)
	if err != nil || s.InterfaceFont != seed.InterfaceFont || s.InterfaceFontMain != 0 || s.InterfaceFontBold != 0 || len(w.configs) != 0 || len(a.sessions) != 0 {
		t.Fatal("unexpected saved font/weights or connection")
	}
}

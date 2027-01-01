package workbench

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"
)

// If an event for the previous paint arrives before the picker has repainted,
// map its row to the same face/family instead of applying the same ordinal.
func TestIndependentFontPickerDispatchBeforeRepaint(t *testing.T) {
	for _, input := range []string{"enter", "double-press"} {
		for _, survives := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/survives=%t", input, survives), func(t *testing.T) {
				names := []string{"Lab Mono A", "Lab Mono B", "Lab Mono C", "Lab Mono D", "Lab Mono E", "Lab Mono F", "System Mono"}
				w, o := newWorld(t)
				o.Group = NewGroup()
				o.MonoFamilies = func() []string { return slices.Clone(names) }
				o.FontFamilies = func() []string { return slices.Clone(names) }
				if err := saveState(o.StatePath, savedState{Language: "en"}); err != nil {
					t.Fatal(err)
				}
				a := newTestState(t, o)
				o.WindowID = 2
				b := newTestState(t, o)
				b.Click(hitSettings)
				a.Click(hitSettings)
				a.Click(hitSettingsFontPick)
				waitForPicker(t, a, func() bool { return !a.pickerList().loading })
				q := "System Mono"
				if survives {
					q = "Mono"
				}
				typeInto(a, hitFontPickerSearch, q)
				var c gfx.Canvas
				size := gfx.Size{Width: 1400, Height: 900}
				a.Paint(&c, size)
				row := 0
				want := ""
				if survives {
					want = "Lab Mono D"
					row = -1
					for i, k := range a.fonts.filtered {
						if a.fonts.entries[k].family == want {
							row = i
							break
						}
					}
				}
				if row < 0 {
					t.Fatal("missing intended face")
				}
				id := hitFontPickerItemList.At(row)
				hit, ok := hitByID(&c, id)
				if !ok || hit.Offscreen {
					t.Fatal("old row not visible")
				}
				clickSettingsChoice(t, b, b.messages.SettingsLanguageRussian)
				// No fresh paint in A between B saving Russian and delivering A's event.
				if input == "enter" {
					if !a.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: id}).Handled {
						t.Fatal("Enter ignored")
					}
				} else {
					c.Reset()
					c.BeginPointerPass(gfx.PointerEvent{Kind: gfx.PointerDown, Button: gfx.PointerButtonPrimary, ClickCount: 2, Target: id})
					a.Paint(&c, size)
					if !c.EndPointerPass() {
						t.Fatal("double press not consumed")
					}
				}
				s, _, err := loadState(o.StatePath)
				if err != nil || len(w.configs) != 0 || len(a.sessions) != 0 {
					t.Fatal("temporary profile guard")
				}
				t.Logf("DISPATCH input=%s survives=%t old_label=%q wanted=%q saved=%q closed=%t", input, survives, hit.Label, want, s.TerminalFontFamily, a.modal == modalNone)
				if a.fonts.family != want || s.TerminalFontFamily != want {
					t.Error("event applied an unintended family")
				}
				if a.modal == modalFontPicker {
					a.Click(hitFontPickerCancel)
				}
			})
		}
	}
}

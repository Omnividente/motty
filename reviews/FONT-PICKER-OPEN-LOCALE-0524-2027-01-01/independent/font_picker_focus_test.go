package workbench

import (
	"fmt"
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Only a synthetic font setting in a temporary profile is confirmed. Drive actual
// pointer focus, row-key navigation and Enter via Viva's headless event driver.
func TestIndependentFontPickerFocusedEnter(t *testing.T) {
	for _, src := range []i18n.Language{i18n.English, i18n.Russian} {
		t.Run(src.String(), func(t *testing.T) {
			names := []string{"Lab Mono A", "Lab Mono B", "Lab Mono C", "Lab Mono D", "Lab Mono E", "Lab Mono F"}
			w, o := newWorld(t)
			o.Group = NewGroup()
			o.MonoFamilies = func() []string { return slices.Clone(names) }
			o.FontFamilies = func() []string { return slices.Clone(names) }
			if err := saveState(o.StatePath, savedState{Language: src.String()}); err != nil {
				t.Fatal(err)
			}
			a := newTestState(t, o)
			o.WindowID = 2
			b := newTestState(t, o)
			b.Click(hitSettings)
			a.Click(hitSettings)
			a.Click(hitSettingsFontPick)
			waitForPicker(t, a, func() bool { return !a.pickerList().loading })
			d := modalEventDriverSize(t, a, 1400, 900)
			paint := func() {
				if err := d.Paint(); err != nil {
					t.Fatal(err)
				}
			}
			paint()
			clickPaintedHit(t, d, hitFontPickerSearch)
			if err := d.Type("Mono"); err != nil {
				t.Fatal(err)
			}
			paint()
			if a.fonts.search.String() != "Mono" {
				t.Fatal("search not typed")
			}
			row := -1
			for i, k := range a.fonts.filtered {
				if a.fonts.entries[k].family == "Lab Mono C" {
					row = i
					break
				}
			}
			if row < 0 {
				t.Fatal("missing C")
			}
			clickPaintedHit(t, d, hitFontPickerItemList.At(row))
			paint()
			if d.Snapshot().Focused != hitFontPickerItemList.At(row) {
				t.Fatalf("pointer did not focus C (focused %v)", d.Snapshot().Focused)
			}
			if err := d.Key(gfx.KeyDown, 0); err != nil {
				t.Fatal(err)
			}
			paint()
			observe := func(stage string) (string, string) {
				f := d.Snapshot()
				focused := "<none>"
				for _, h := range f.Hits {
					if h.ID == f.Focused && h.Label != "" {
						focused = h.Label
						break
					}
				}
				chosen := a.fonts.entries[a.fonts.filtered[a.fonts.selected]].family
				t.Logf("FOCUS stage=%s locale=%s rows=%d selected=%q keyboard=%q", stage, a.language, len(a.fonts.filtered), chosen, focused)
				return chosen, focused
			}
			want := "Lab Mono D"
			s1, k1 := observe("before")
			if s1 != want || k1 != want {
				t.Fatalf("invalid focus fixture before language switch: %q, %q", s1, k1)
			}
			to := b.messages.SettingsLanguageRussian
			if src == i18n.Russian {
				to = b.messages.SettingsLanguageEnglish
			}
			clickSettingsChoice(t, b, to)
			paint()
			chosen, focused := observe("after")
			if err := d.Key(gfx.KeyEnter, 0); err != nil {
				t.Fatal(err)
			}
			paint()
			saved, _, err := loadState(o.StatePath)
			if err != nil || len(w.configs) != 0 || len(a.sessions) != 0 || a.modal != modalNone {
				t.Fatal("temporary submit did not complete normally")
			}
			t.Logf("ENTER locale=%s intended=%q actual=%q persisted=%q", a.language, want, a.fonts.family, saved.TerminalFontFamily)
			if chosen != want || focused != want || a.fonts.family != want || saved.TerminalFontFamily != want {
				t.Error(fmt.Sprintf("focus and submitted family must remain %q", want))
			}
		})
	}
}

// These are focus, not selection, controls. Tab may focus a different row than
// the highlighted one, and focus in the search field must not be stolen. If
// a focused built-in vanishes, Enter must not apply an installed namesake.
func TestIndependentFontPickerFocusControls(t *testing.T) {
	for _, mode := range []string{"tab-distinct", "search", "disappears"} {
		t.Run(mode, func(t *testing.T) {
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
			d := modalEventDriverSize(t, a, 1400, 900)
			paint := func() {
				if err := d.Paint(); err != nil {
					t.Fatal(err)
				}
			}
			key := func(k gfx.Key) {
				if err := d.Key(k, 0); err != nil {
					t.Fatal(err)
				}
				paint()
			}
			paint()
			clickPaintedHit(t, d, hitFontPickerSearch)
			query := "Mono"
			if mode == "disappears" {
				query = "System Mono"
			}
			if err := d.Type(query); err != nil {
				t.Fatal(err)
			}
			paint()
			if mode == "tab-distinct" {
				row := -1
				for i, k := range a.fonts.filtered {
					if a.fonts.entries[k].family == "Lab Mono C" {
						row = i
						break
					}
				}
				if row < 0 {
					t.Fatal("C missing")
				}
				clickPaintedHit(t, d, hitFontPickerItemList.At(row))
				paint()
				key(gfx.KeyTab)
			} else if mode == "search" {
				for j := 0; j < 4; j++ {
					key(gfx.KeyDown)
				}
			} else {
				clickPaintedHit(t, d, hitFontPickerItemList.At(0))
				paint()
			}
			describe := func() (string, string) {
				snap := d.Snapshot()
				who := "<none>"
				for _, h := range snap.Hits {
					if h.ID != snap.Focused || h.Label == "" {
						continue
					}
					switch h.ID {
					case hitFontPickerSearch:
						who = "search"
					case hitFontPickerCancel:
						who = "cancel"
					default:
						who = h.Label
					}
					break
				}
				entry := a.fonts.entries[a.fonts.filtered[a.fonts.selected]]
				family := entry.family
				if family == "" {
					family = "<built-in>"
				}
				return who, family
			}
			before, selected := describe()
			var final string
			switch mode {
			case "tab-distinct":
				if before != "Lab Mono D" || selected != "Lab Mono C" {
					t.Fatalf("invalid Tab focus %q, highlighted %q", before, selected)
				}
				final = "Lab Mono D"
			case "search":
				if before != "search" || selected != "Lab Mono C" {
					t.Fatalf("invalid search focus %q, highlighted %q", before, selected)
				}
				final = "Lab Mono C"
			case "disappears":
				if before != "System Mono" || selected != "<built-in>" {
					t.Fatalf("invalid built-in focus %q, highlighted %q", before, selected)
				}
			}
			clickSettingsChoice(t, b, b.messages.SettingsLanguageRussian)
			paint()
			after, highlight := describe()
			t.Logf("CONTROL mode=%s focus_before=%q focus_after=%q highlight_before=%q highlight_after=%q", mode, before, after, selected, highlight)
			if mode == "disappears" {
				if after != "cancel" {
					t.Errorf("vanished face left Enter on %q, not Cancel", after)
				}
			} else if after != before || highlight != selected {
				t.Error("surviving focus/selection changed")
			}
			key(gfx.KeyEnter)
			s, _, err := loadState(o.StatePath)
			if err != nil || len(w.configs) != 0 || len(a.sessions) != 0 {
				t.Fatal("profile guard")
			}
			t.Logf("SUBMIT mode=%s selected_or_cancelled=%q saved=%q closed=%t", mode, final, s.TerminalFontFamily, a.modal == modalNone)
			if s.TerminalFontFamily != final || a.fonts.family != final {
				t.Error("unintended family saved")
			}
		})
	}
}

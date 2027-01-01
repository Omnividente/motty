package workbench

import (
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"
)

// Candidate-only keyboard guards. A stale ordinal must not silently focus a
// different family; a user who is still typing must keep the actual editor focus.
func TestReviewFontPickerFocusGuards(t *testing.T) {
	for _, mode := range []string{"disappearing-built-in", "search-not-stolen", "tab-independent-of-highlight"} {
		t.Run(mode, func(t *testing.T) {
			names := []string{"Classic Mono", "Lab Mono A", "Lab Mono B", "Lab Mono C", "Lab Mono D"}
			w, opt := newWorld(t)
			opt.Group = NewGroup()
			opt.MonoFamilies = func() []string { return slices.Clone(names) }
			opt.FontFamilies = func() []string { return slices.Clone(names) }
			if err := saveState(opt.StatePath, savedState{Language: "en"}); err != nil {
				t.Fatal(err)
			}
			a := newTestState(t, opt)
			opt.WindowID = 2
			b := newTestState(t, opt)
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
			query := "Classic Mono"
			if mode == "tab-independent-of-highlight" {
				query = "Mono"
			}
			if err := d.Type(query); err != nil {
				t.Fatal(err)
			}
			paint()
			var preFocus string
			switch mode {
			case "disappearing-built-in", "search-not-stolen":
				if len(a.fonts.filtered) != 2 || a.fonts.entries[a.fonts.filtered[0]].family != "" || a.fonts.entries[a.fonts.filtered[1]].family != "Classic Mono" {
					t.Fatal("did not get both distinct choices")
				}
				if mode == "disappearing-built-in" {
					clickPaintedHit(t, d, hitFontPickerItemList.At(0))
					paint()
					if d.Snapshot().Focused != hitFontPickerItemList.At(0) {
						t.Fatal("built-in did not take pointer focus")
					}
					preFocus = "built-in"
				} else {
					if d.Snapshot().Focused != hitFontPickerSearch {
						t.Fatal("search not initially focused")
					}
					preFocus = "search"
				}
			case "tab-independent-of-highlight":
				row := -1
				for i, k := range a.fonts.filtered {
					if a.fonts.entries[k].family == "Lab Mono A" {
						row = i
						break
					}
				}
				if row < 0 {
					t.Fatal("missing installed row")
				}
				clickPaintedHit(t, d, hitFontPickerItemList.At(row))
				paint()
				if err := d.Key(gfx.KeyTab, 0); err != nil {
					t.Fatal(err)
				}
				paint()
				fi, ok := d.Snapshot().Focused.In(hitFontPickerItemList)
				if !ok || fi < 0 || fi >= len(a.fonts.filtered) {
					t.Fatal("Tab did not enter another picker row")
				}
				preFocus = a.fonts.entries[a.fonts.filtered[fi]].family
				if preFocus != "Lab Mono B" || a.fonts.entries[a.fonts.filtered[a.fonts.selected]].family != "Lab Mono A" {
					t.Fatalf("independent highlight/focus fixture: focus=%q", preFocus)
				}
			}
			clickSettingsChoice(t, b, b.messages.SettingsLanguageRussian)
			paint()
			if a.fonts.search.String() != query {
				t.Fatal("unchanged user query was rewritten")
			}
			now := d.Snapshot().Focused
			got := "other"
			if now == hitFontPickerSearch {
				got = "search"
			}
			if now == hitFontPickerCancel {
				got = "cancel"
			}
			if i, onRow := now.In(hitFontPickerItemList); onRow && i >= 0 && i < len(a.fonts.filtered) {
				got = a.fonts.entries[a.fonts.filtered[i]].family
			}
			if mode == "disappearing-built-in" {
				if len(a.fonts.filtered) != 1 || a.fonts.entries[a.fonts.filtered[0]].family != "Classic Mono" {
					t.Fatal("the installed choice should be the only remaining match")
				}
				if got != "search" && got != "cancel" {
					t.Errorf("vanished built-in left focus on %q", got)
				}
			}
			if mode == "search-not-stolen" && got != "search" {
				t.Errorf("typing focus lost to %q", got)
			}
			if mode == "tab-independent-of-highlight" && (got != preFocus || a.fonts.entries[a.fonts.filtered[a.fonts.selected]].family != "Lab Mono A") {
				t.Errorf("focus/highlight not independently retained: got focus %q", got)
			}
			t.Logf("FOCUS-GUARD mode=%s before=%q after=%q matches=%d query_unchanged=true", mode, preFocus, got, len(a.fonts.filtered))
			clickPaintedHit(t, d, hitFontPickerCancel)
			paint()
			saved, _, e := loadState(opt.StatePath)
			if e != nil || a.modal != modalNone || saved.Language != "ru" || saved.TerminalFontFamily != "" || a.fonts.family != "" || a.fonts.classic || len(w.configs) != 0 || len(a.sessions) != 0 {
				t.Fatal("actual Cancel altered the saved font, left the picker open or dialed")
			}
		})
	}
}

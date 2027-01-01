package workbench

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// TestIndependentWordWrapResultOrder exercises registration, free-text search and
// unsteered Enter. Duplicated localized names in Shortcuts and Terminal are
// intentionally distinct; no result row is selected programmatically.
func TestIndependentWordWrapResultOrder(t *testing.T) {
	type observation struct {
		Lang               string
		Query              string
		Count, Wrap, Width int
		OtherOrder         string
		Opened             string
	}
	candidate := os.Getenv("EXPECT_RU_ALIAS") == "1"
	for _, lc := range []struct {
		n string
		l i18n.Language
	}{{"en", i18n.English}, {"ru", i18n.Russian}, {"zh-CN", i18n.Chinese}, {"zh-TW", i18n.TraditionalChinese}} {
		t.Run(lc.n, func(t *testing.T) {
			w, opts := newWorld(t)
			s := newTestState(t, opts)
			s.setLanguage(lc.l)
			s.Click(hitSettings)
			title, width := s.messages.Tools.MenuWordWrap, s.messages.SettingsTerminalScrollbarSize
			if lc.n == "ru" && (title != "Переносить длинные строки" || width != "Ширина полосы прокрутки") {
				t.Fatal("unexpected Russian fixture labels")
			}
			ident := func(e settingsEntry) string {
				return fmt.Sprintf("%d:%d:%d:%q:%q", e.category, e.tab, e.routeTab, e.label, e.anchor)
			}
			isWrap := func(e settingsEntry) bool {
				return e.category == settingsTerminal && e.tab == settingsTabTerminalDisplay && e.anchor == title && e.label == title
			}
			hash := sha256.New()
			wrapN := 0
			s.eachSettingsEntry(func(e settingsEntry) {
				if isWrap(e) {
					wrapN++
					e.search = ""
				}
				fmt.Fprintf(hash, "%s %q %q\n", ident(e), e.description, e.search)
			})
			if wrapN != 1 {
				t.Fatalf("registered Display rows %d", wrapN)
			}
			t.Logf("INDEX %s normalized=%x wrapRows=%d", lc.n, hash.Sum(nil), wrapN)
			inputs := []string{title, width, "ГОРИЗОНТАЛЬНАЯ    ПРОКРУТКА", "  коЛесО   Shift ", "SHIFT+КОЛЕСО", "horizontal scroll", "Shift+滚轮", "Shift+滾輪", "Ширина полосы прокрутки", "ширина колесо", "Shift", "прокрут", "колесо", "scroll", "xyz-no-such-row"}
			for qi, q := range inputs {
				s.clearSettingsSearch()
				s.selectSettingsCategory(settingsGeneral)
				beforeWrap, beforeWidth := s.terminalWordWrapOff, s.terminalScrollbarSize
				var c gfx.Canvas
				s.Paint(&c, gfx.Size{Width: 1136, Height: 640})
				typeInto(s, hitSettingsSearch, q)
				c.Reset()
				s.Paint(&c, gfx.Size{Width: 1136, Height: 640})
				o := observation{Lang: lc.n, Query: q, Wrap: -1, Width: -1, Count: s.settings.count, Opened: "none"}
				others := sha256.New()
				for i, e := range s.settings.results[:s.settings.count] {
					if isWrap(e) {
						if o.Wrap != -1 {
							t.Fatal("duplicate target")
						}
						o.Wrap = i
						continue
					}
					if e.category == settingsTerminal && e.tab == settingsTabTerminalDisplay && e.anchor == width {
						o.Width = i
					}
					fmt.Fprintln(others, ident(e))
				}
				o.OtherOrder = fmt.Sprintf("%x", others.Sum(nil))
				if o.Count > 0 {
					first := s.settings.results[0]
					result := s.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: hitSettingsSearch})
					if !result.Handled || s.settings.locate != first.anchor || s.settingsCategory != first.category || s.settings.search.String() != "" || (first.tab != settingsTabNone && s.settingsSubTab() != first.tab) {
						t.Fatalf("Enter did not open first result: %d / %q", qi, q)
					}
					o.Opened = ident(first)
					if o.Wrap == 0 {
						for range 4 {
							c.Reset()
							s.Paint(&c, gfx.Size{Width: 1136, Height: 640})
						}
						h, ok := hitByID(&c, hitSettingsWordWrap)
						if !ok || h.Offscreen {
							t.Errorf("word-wrap toggle not visible: %s %q", lc.n, q)
						}
					}
				}
				if beforeWrap != s.terminalWordWrapOff || beforeWidth != s.terminalScrollbarSize || len(w.configs) != 0 {
					t.Fatal("search changed a setting or dialed")
				}
				data, _ := json.Marshal(o)
				t.Logf("CHECK %s", data)
				switch qi {
				case 0:
					if o.Wrap < 0 {
						t.Error("wrong title mapping")
					}
				case 1:
					if o.Width != 0 || o.Wrap != -1 {
						t.Error("wrong width mapping")
					}
				case 2, 3, 4:
					want := candidate && lc.n == "ru"
					if (o.Wrap != -1) != want || (want && (o.Wrap != 0 || o.Count != 1)) {
						t.Errorf("alias query %q: wrap=%d count=%d, want unique target=%v", q, o.Wrap, o.Count, want)
					}
				case 5, 6, 7:
					if o.Wrap != 0 {
						t.Errorf("stock multilingual alias %q: rank=%d", q, o.Wrap)
					}
				case 9, 14:
					if o.Wrap != -1 {
						t.Errorf("unrelated query matched wrap: %q", q)
					}
				}
			}
		})
	}
}

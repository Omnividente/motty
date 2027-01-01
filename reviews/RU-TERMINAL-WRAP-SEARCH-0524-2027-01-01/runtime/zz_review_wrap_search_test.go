package workbench

import (
	"fmt"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Replay in a disposable, offline test profile. The desired behavior is the
// same on both builds: the three Russian task phrases should open Terminal /
// Display's wrap switch. A same-named shortcut is a distinct category/row.
func TestReviewRUWrapSearch(t *testing.T) {
	type row struct{ id, q, want string }
	for _, loc := range []i18n.Language{i18n.Russian, i18n.English, i18n.Chinese, i18n.TraditionalChinese} {
		for i, s := range []gfx.Size{{Width: 1400, Height: 900}, {Width: 820, Height: 580}} {
			t.Run(fmt.Sprintf("%s/%dx%d", loc, int(s.Width), int(s.Height)), func(t *testing.T) {
				w, opt := newWorld(t)
				// Invert the initial wrap setting between geometries to catch accidental
				// activation in either direction. A distinctive scrollbar width is saved.
				if err := saveState(opt.StatePath, savedState{TerminalWordWrapOff: i == 1, TerminalScrollbarSize: "thin"}); err != nil {
					t.Fatal(err)
				}
				a := newTestState(t, withSystemLanguages(opt, loc.String()))
				a.localShellMenu.loaded = true
				a.Click(hitSettings)
				if i == 1 {
					a.selectSettingsCategory(settingsAppearance)
					for k := 0; a.interfaceTextSize < interfaceTextSizeMax && k < 8; k++ {
						a.Click(hitSettingsTextSizeUp)
					}
				}
				px := []interfaceTextSize{interfaceTextSizeDefault, interfaceTextSizeMax}[i]
				if a.language != loc || a.interfaceTextSize != px || int(a.Theme().Metrics.FontSizeM+0.5) != int(px) {
					t.Fatalf("language/font fixture: %v %d", a.language, a.interfaceTextSize)
				}
				persist := func() (bool, string) {
					v, _, err := loadState(opt.StatePath)
					if err != nil {
						t.Fatal(err)
					}
					return v.TerminalWordWrapOff, v.TerminalScrollbarSize
				}
				off, width := persist()
				if off != (i == 1) || width != "thin" || off != a.terminalWordWrapOff || a.terminalScrollbarSize != scrollbarThin {
					t.Fatalf("state fixture off=%t width=%q", off, width)
				}
				assertSafe := func() {
					if a.terminalWordWrapOff != off || a.terminalScrollbarSize != scrollbarThin || len(a.sessions) != 0 || len(w.configs) != 0 {
						t.Fatal("opening a row changed a setting or started a session/dial")
					}
				}
				m := a.messages
				controls := []row{{"title", m.Tools.MenuWordWrap, "wrap"}, {"width-title", m.SettingsTerminalScrollbarSize, "width"}, {"en-alias", "horizontal scroll", "wrap"}, {"cn-alias", "Shift+滚轮", "wrap"}, {"tw-alias", "Shift+滾輪", "wrap"}, {"unrelated", "zz-motty-unrelated-wheel", "none"}, {"mixed-width", "Shift+колесо ширина", "none"}}
				kind := "none"
				if loc == i18n.Russian {
					kind = "first-wrap"
				}
				controls = append(controls, row{"ru-scroll", "горизонтальная прокрутка", kind}, row{"ru-wheel", "Shift колесо", kind}, row{"ru-wheel-chord", "Shift+колесо", kind})
				if loc == i18n.Russian {
					controls = append(controls, row{"width-natural", "ширина полосы прокрутки", "width"}, row{"scroll-single", "прокрутка", "observe"}, row{"wheel-single", "колесо", "observe"})
				}
				var c gfx.Canvas
				paint := func() { c.Reset(); a.Paint(&c, s) }
				for _, test := range controls {
					t.Run(test.id, func(t *testing.T) {
						run := func(steer bool) int {
							a.clearSettingsSearch()
							a.selectSettingsCategory(settingsGeneral)
							paint()
							if _, ok := hitByID(&c, hitSettingsSearch); !ok {
								t.Fatal("search input not painted")
							}
							typeInto(a, hitSettingsSearch, test.q)
							paint()
							if a.settings.search.String() != test.q || !a.settings.built {
								t.Fatal("user input not indexed")
							}
							count := a.settings.count
							wi, si := -1, -1
							for j := 0; j < count; j++ {
								e := a.settings.results[j]
								if e.category == settingsTerminal && e.tab == settingsTabTerminalDisplay {
									if e.anchor == m.Tools.MenuWordWrap && e.label == m.Tools.MenuWordWrap {
										if wi != -1 {
											t.Fatal("duplicate wrap setting")
										}
										wi = j
									}
									if e.anchor == m.SettingsTerminalScrollbarSize && e.label == m.SettingsTerminalScrollbarSize {
										if si != -1 {
											t.Fatal("duplicate width setting")
										}
										si = j
									}
								}
							}
							pick := 0
							if steer {
								pick = wi
								if test.want == "width" {
									pick = si
								}
								if pick <= 0 {
									t.Fatal("invalid steered run")
								}
								for j := 0; j <= pick; j++ {
									if !a.Key(gfx.KeyEvent{Key: gfx.KeyDown, Target: hitSettingsSearch}).Handled {
										t.Fatal("Down ignored")
									}
									paint()
								}
								if a.settings.selected != pick {
									t.Fatal("incorrect keyboard selection")
								}
							}
							if count == 0 {
								a.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: hitSettingsSearch})
								paint()
								if a.settings.search.String() != test.q || a.settings.locate != "" {
									t.Fatal("empty list navigated")
								}
								t.Logf("ROW locale=%s px=%d case=%s query=%q count=0 wrap=-1 width=-1 open=none", loc, px, test.id, test.q)
							} else {
								e := a.settings.results[pick]
								if h, ok := hitByID(&c, hitSettingsResultList.At(pick)); !ok || h.Offscreen || h.Bounds.Height <= 0 {
									t.Fatal("result not painted")
								}
								if !a.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: hitSettingsSearch}).Handled {
									t.Fatal("Enter ignored")
								}
								for range 3 {
									paint()
								}
								if a.settings.search.String() != "" || a.settingsCategory != e.category || a.settings.locate != e.anchor {
									t.Fatalf("Enter disagrees with result: category=%d anchor=%q", a.settingsCategory, a.settings.locate)
								}
								r, v := a.settings.declared.locateBox.Rect(), a.settings.declared.scroll.Rect()
								rowVisible := a.settings.declared.located && r.Height > 0 && r.Y < v.Bottom() && r.Bottom() > v.Y
								labelPainted := settingsTexts(&c)[e.label]
								isWrap := pick == wi
								isWidth := pick == si
								if isWrap || isWidth {
									if a.settingsSubTab() != settingsTabTerminalDisplay || !rowVisible || !labelPainted {
										t.Errorf("located terminal row subpage=%v visible=%v label_painted=%v", a.settingsSubTab(), rowVisible, labelPainted)
									}
									if isWrap {
										h, ok := hitByID(&c, hitSettingsWordWrap)
										if !ok || h.Offscreen || h.Bounds.Height <= 0 || h.Checked == off {
											t.Errorf("wrap control visible=%t height=%v checked=%v off=%v", ok && !h.Offscreen, h.Bounds.Height, h.Checked, off)
										}
									}
								}
								t.Logf("ROW locale=%s px=%d case=%s query=%q count=%d wrap=%d width=%d chosen=%d category=%q open=%q visible=%t label_painted=%t wrap_switch=%t", loc, px, test.id, test.q, count, wi, si, pick, a.settingsCategoryName(e.category), e.label, rowVisible, labelPainted, isWrap)
							}
							assertSafe()
							switch test.want {
							case "first-wrap":
								if wi != 0 {
									t.Errorf("Russian task phrase did not open wrap on Enter: count=%d wrap=%d", count, wi)
								}
							case "wrap":
								if wi < 0 {
									t.Error("wrap setting not reachable")
								}
							case "width":
								if si != 0 || wi != -1 {
									t.Error("width query did not isolate its own setting before wrap")
								}
							case "none":
								if wi != -1 {
									t.Error("unrelated or foreign Russian query newly points to wrap setting")
								}
							}
							if test.want == "width" {
								return si
							}
							return wi
						}
						k := run(false)
						if k > 0 && (test.want == "wrap" || test.want == "width" || test.want == "first-wrap") {
							run(true)
						}
					})
				}
				gotOff, gotWidth := persist()
				if gotOff != off || gotWidth != width {
					t.Error("persisted settings changed")
				}
				t.Logf("GUARD locale=%s px=%d wrap_off=%t width=%s sessions=%d fake_dials=%d persisted_unchanged=%t", loc, px, off, width, len(a.sessions), len(w.configs), gotOff == off && gotWidth == width)
			})
		}
	}
}

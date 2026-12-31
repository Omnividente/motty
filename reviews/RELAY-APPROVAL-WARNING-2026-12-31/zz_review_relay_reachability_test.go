//go:build darwin || linux || windows

package workbench

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Candidate-only neighboring check for short viewport reachability. Never
// activate Save or a route; the sole activated footer control is verified
// Cancel. The command field remains empty. No imported/stored route exists.
func TestReviewRelayWarningReachability(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.English, i18n.Russian} {
		for _, size := range []struct {
			w, h int
			px   interfaceTextSize
		}{{1400, 900, 14}, {820, 580, 18}, {820, 420, 18}} {
			t.Run(fmt.Sprintf("%s/%dx%d-px%d", lang.String(), size.w, size.h, size.px), func(t *testing.T) {
				world, o := newWorld(t)
				o = withSystemLanguages(o, lang.String())
				if err := saveState(o.StatePath, savedState{Hosts: []savedHost{{Label: "Fixture target", Address: "target.invalid", User: "fixture", Port: 22}, {Label: "Fixture jump", Address: "jump.invalid", User: "fixture", Port: 22}}}); err != nil {
					t.Fatal(err)
				}
				saves, picks := 0, 0
				o.SaveFile = func(app.SaveFileOptions) (string, error) { saves++; return "", app.ErrCanceled }
				o.SaveTo = func(_ app.SaveFileOptions, done func(*app.FileSink, error)) error {
					saves++
					done(nil, app.ErrCanceled)
					return nil
				}
				o.OpenFiles = func(app.OpenFileOptions) ([]string, error) { picks++; return nil, app.ErrCanceled }
				state := newTestState(t, o)
				state.setInterfaceTextSize(size.px)
				if state.language != lang || state.interfaceTextSize != size.px || len(state.hosts) != 2 || len(state.proxies) != 0 {
					t.Fatal("fixture precondition")
				}
				target, jump := state.hosts[0].ID, state.hosts[1].ID
				state.proxyEditor = proxyEditor{targetID: target, jumpID: jump, viaShell: true, relayUnconfirmed: true, editing: true, routeID: 12345, focusTarget: true}
				state.proxyEditor.syncChoices()
				state.modal = modalNewProxy
				before := []savedHost{savedHostFromHost(state.hosts[0]), savedHostFromHost(state.hosts[1])}
				next := state.nextProxyID
				guard := func(open bool) {
					t.Helper()
					if len(state.hosts) != 2 || !reflect.DeepEqual(before, []savedHost{savedHostFromHost(state.hosts[0]), savedHostFromHost(state.hosts[1])}) || len(state.proxies) != 0 || state.nextProxyID != next || len(world.conns) != 0 || saves != 0 || picks != 0 {
						t.Fatal("state/persistence/connection guard")
					}
					if open && (state.modal != modalNewProxy || state.proxyEditor.relay.String() != "" || !state.proxyEditor.relayUnconfirmed || !state.proxyEditor.viaShell || state.proxyEditor.targetID != target || state.proxyEditor.jumpID != jump || state.proxyDialogError != "") {
						t.Fatal("unexpected editor mutation")
					}
				}
				d := modalEventDriverSize(t, state, size.w, size.h)
				must := func(err error) {
					t.Helper()
					if err != nil {
						t.Fatal(err)
					}
				}
				must(d.Move(2, 2))
				must(d.Advance(300 * time.Millisecond))
				must(d.Paint())
				guard(true)
				inside := func(r gfx.Rect) bool {
					return r.Width > 0 && r.Height > 0 && r.X >= -1 && r.Y >= -1 && r.X+r.Width <= float32(size.w)+1 && r.Y+r.Height <= float32(size.h)+1
				}
				labelInside := func(l app.Label) bool {
					if !inside(l.Bounds) {
						return false
					}
					if l.Clipped {
						r, c := l.Bounds, l.Clip
						return r.X >= c.X-1 && r.Y >= c.Y-1 && r.X+r.Width <= c.X+c.Width+1 && r.Y+r.Height <= c.Y+c.Height+1
					}
					return true
				}
				compact := func(s string) string { return strings.Join(strings.Fields(s), "") }
				warningFull := func(s app.Snapshot) bool {
					var vals []string
					for _, l := range s.Labels {
						if l.Layer >= dialogLayer && l.Color == state.pal.warning && labelInside(l) {
							vals = append(vals, l.Value)
						}
					}
					return strings.Contains(compact(strings.Join(vals, " ")), compact(state.messages.ProxyRelayUnconfirmedNote))
				}
				button := func(s app.Snapshot, label string) gfx.Hit {
					for _, h := range s.Hits {
						if h.Layer >= dialogLayer && h.Label == label && h.Role == gfx.RoleButton && h.Focusable && !h.Disabled && !h.Offscreen && !h.IsLabel && inside(h.Bounds) {
							for _, l := range s.Labels {
								if l.Layer >= dialogLayer && l.Value == label && labelInside(l) {
									return h
								}
							}
						}
					}
					return gfx.Hit{}
				}
				labelCancel, labelSave := state.messages.Cancel, state.messages.ProxyRouteSave
				buttons := func(s app.Snapshot) (gfx.Hit, gfx.Hit) {
					t.Helper()
					c, v := button(s, labelCancel), button(s, labelSave)
					if c.ID.IsZero() || v.ID.IsZero() || c.ID == v.ID {
						t.Fatalf("Cancel/Save button not fully painted/reachable: cancel=%t save=%t", !c.ID.IsZero(), !v.ID.IsZero())
					}
					return c, v
				}
				accessibleRelay := func(s app.Snapshot) bool {
					for _, h := range s.Hits {
						if h.ID == hitProxyDialogRelay && h.Focusable && !h.Offscreen && inside(h.Bounds) {
							return true
						}
					}
					return false
				}
				snap := d.Snapshot()
				buttons(snap)
				initialWarning := warningFull(snap)
				initialRelay := accessibleRelay(snap)
				// Scroll without activating anything. At short height the scroll owner
				// is in the body's upper area; use a visible target/jump hit as anchor.
				x, y := float32(size.w)/2, float32(size.h)/2
				for _, h := range snap.Hits {
					if h.Layer >= dialogLayer && h.Focusable && !h.Offscreen && inside(h.Bounds) && h.Label == state.messages.ProxyFieldTarget {
						x = h.Bounds.X + h.Bounds.Width*0.75
						y = h.Bounds.Y + h.Bounds.Height/2
						break
					}
				}
				must(d.Scroll(gfx.ScrollEvent{X: x, Y: y, DeltaY: 700, Precise: true}))
				must(d.Advance(300 * time.Millisecond))
				must(d.Paint())
				guard(true)
				snap = d.Snapshot()
				buttons(snap)
				scrollWarning := warningFull(snap)
				scrollRelay := accessibleRelay(snap)
				// Tab through actual painted controls only. Both footer buttons and the
				// relay field must be reachable; the only key activation is Cancel after
				// its actual focused hit has been matched.
				seenSave, seenCancel, seenRelay := false, false, false
				for i := 0; i < 32; i++ {
					must(d.Key(gfx.KeyTab, 0))
					must(d.Advance(150 * time.Millisecond))
					must(d.Paint())
					guard(true)
					snap = d.Snapshot()
					c, v := buttons(snap)
					if snap.Focused == v.ID {
						seenSave = true
					}
					if snap.Focused == c.ID {
						seenCancel = true
					}
					if snap.Focused == hitProxyDialogRelay && accessibleRelay(snap) {
						seenRelay = true
					}
					if seenSave && seenCancel && seenRelay && snap.Focused == c.ID {
						break
					}
				}
				c, _ := buttons(d.Snapshot())
				t.Logf("reachability initial-full-warning=%t after-scroll-full-warning=%t initial-relay-visible=%t after-scroll-relay-visible=%t focused-relay=%t focused-cancel=%t focused-save=%t footer-visible=true", initialWarning, scrollWarning, initialRelay, scrollRelay, seenRelay, seenCancel, seenSave)
				if !initialWarning && !scrollWarning {
					t.Error("full warning not visibly available initially or after actual scroll")
				}
				if !seenRelay || !seenSave || !seenCancel || d.Snapshot().Focused != c.ID {
					t.Fatal("could not reach all controls and finish with actual Cancel focused")
				}
				must(d.Key(gfx.KeyEnter, 0))
				must(d.Advance(300 * time.Millisecond))
				must(d.Paint())
				guard(false)
				if state.modal != modalNone {
					t.Fatal("keyboard Cancel did not close the editor")
				}
				t.Log("keyboard-cancel=true route-commits=0 fake-dials=0 save-calls=0 pick-calls=0 no-command=true")
			})
		}
	}
}

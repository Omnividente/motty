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
	"github.com/vivaui/viva/ui"
	"motty/internal/i18n"
)

// Read-only characterization of an open editor warning. All endpoints are
// synthetic .invalid markers; no route exists or is committed. The relay input
// is left empty: no command is entered, accepted, launched or run anywhere.
func TestReviewRelayApprovalWarningPaint(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.English, i18n.Russian} {
		for _, size := range []struct {
			w, h int
			px   interfaceTextSize
		}{{1400, 900, 14}, {820, 580, 18}} {
			t.Run(fmt.Sprintf("%s/%dx%d-px%d", lang.String(), size.w, size.h, size.px), func(t *testing.T) {
				world, o := newWorld(t)
				o = withSystemLanguages(o, lang.String())
				// Replace the stock test endpoints with reserved artificial markers.
				if err := saveState(o.StatePath, savedState{Hosts: []savedHost{
					{Label: "Fixture target", Address: "target.invalid", User: "fixture", Port: 22},
					{Label: "Fixture jump", Address: "jump.invalid", User: "fixture", Port: 22},
				}}); err != nil {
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
				// Present only the editor state that the new warning is conditional on.
				// Deliberately do not use load/reset (they seed a relay command), import,
				// save, or a connection path.
				target, jump := state.hosts[0].ID, state.hosts[1].ID
				state.proxyEditor = proxyEditor{targetID: target, jumpID: jump, viaShell: true, relayUnconfirmed: true, editing: true, routeID: 12345, focusTarget: true}
				state.proxyEditor.syncChoices()
				state.modal = modalNewProxy
				before := []savedHost{savedHostFromHost(state.hosts[0]), savedHostFromHost(state.hosts[1])}
				next := state.nextProxyID
				guard := func(open bool) {
					t.Helper()
					if len(state.hosts) != 2 || !reflect.DeepEqual(before, []savedHost{savedHostFromHost(state.hosts[0]), savedHostFromHost(state.hosts[1])}) || len(state.proxies) != 0 || state.nextProxyID != next || len(world.conns) != 0 || saves != 0 || picks != 0 {
						t.Fatal("source-only fixture changed hosts/routes or I/O counters")
					}
					if open && (state.modal != modalNewProxy || !state.proxyEditor.relayUnconfirmed || !state.proxyEditor.viaShell || state.proxyEditor.relay.String() != "" || state.proxyEditor.targetID != target || state.proxyEditor.jumpID != jump || state.proxyDialogError != "") {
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
				want := state.messages.ProxyRelayUnconfirmedNote
				if want == "" {
					t.Fatal("empty warning catalog")
				}
				compact := func(s string) string { return strings.Join(strings.Fields(s), "") }
				match := func(s string) bool { return strings.Contains(compact(s), compact(want)) }
				inside := func(r gfx.Rect, l app.Label) bool {
					if r.Width <= 0 || r.Height <= 0 || r.X < -1 || r.Y < -1 || r.X+r.Width > float32(size.w)+1 || r.Y+r.Height > float32(size.h)+1 {
						return false
					}
					if l.Clipped {
						c := l.Clip
						if r.X < c.X-1 || r.Y < c.Y-1 || r.X+r.Width > c.X+c.Width+1 || r.Y+r.Height > c.Y+c.Height+1 {
							return false
						}
					}
					return true
				}
				tipLabel := func(l app.Label) bool { return l.Layer == tooltipLayer || l.Layer == ui.TooltipLayer }
				tooltips := func(s app.Snapshot) (string, bool) {
					var labels []string
					for _, l := range s.Labels {
						if tipLabel(l) && inside(l.Bounds, l) {
							labels = append(labels, l.Value)
						}
					}
					text := strings.Join(labels, " ")
					return text, match(text)
				}
				snap := d.Snapshot()
				var painted, whole []string
				var lines []gfx.Rect
				for _, l := range snap.Labels {
					if l.Layer >= dialogLayer && !tipLabel(l) && l.Color == state.pal.warning && l.Value != "" {
						whole = append(whole, l.Value)
						vis := inside(l.Bounds, l)
						t.Logf("warning-line text=%q bounds=%.1f,%.1f,%.1f,%.1f fully-visible=%t clipped=%t", l.Value, l.Bounds.X, l.Bounds.Y, l.Bounds.Width, l.Bounds.Height, vis, l.Clipped)
						if vis {
							painted = append(painted, l.Value)
							lines = append(lines, l.Bounds)
						}
					}
				}
				if len(whole) == 0 {
					t.Fatal("could not find warning-color painted labels; oracle inconclusive")
				}
				if !strings.HasPrefix(compact(want), strings.TrimSuffix(compact(whole[0]), "…")) {
					t.Fatalf("warning-color label did not originate from expected warning: %q", whole[0])
				}
				t.Logf("catalog=%q", want)
				paintFull := match(strings.Join(painted, " "))
				emittedFull := match(strings.Join(whole, " "))
				overlap := func(a, b gfx.Rect) bool {
					return a.X < b.X+b.Width && b.X < a.X+a.Width && a.Y < b.Y+b.Height && b.Y < a.Y+a.Height
				}
				fullHit, focusableFullHit := false, false
				var extraHover []gfx.Rect
				for _, h := range snap.Hits {
					if h.Layer < dialogLayer {
						continue
					}
					texts := []string{h.Label, h.Value, h.Hint, h.Description}
					full := false
					for _, s := range texts {
						if match(s) {
							full = true
						}
					}
					if full {
						fullHit = true
						focusableFullHit = focusableFullHit || h.Focusable
						t.Logf("full-note-in-hit=true focusable=%t is-label=%t bounds=%.1f,%.1f,%.1f,%.1f", h.Focusable, h.IsLabel, h.Bounds.X, h.Bounds.Y, h.Bounds.Width, h.Bounds.Height)
						if h.Bounds.Width > 0 && h.Bounds.Height > 0 {
							extraHover = append(extraHover, h.Bounds)
						}
					}
					// Hover other hits overlapping the visible warning, plus the editor's
					// existing relay help icon: never click or activate them.
					if h.ID == hitProxyDialogViaHelp && h.Bounds.Width > 0 && h.Bounds.Height > 0 {
						extraHover = append(extraHover, h.Bounds)
					}
					if h.Hint != "" || h.Description != "" {
						for _, r := range lines {
							if overlap(h.Bounds, r) && h.Bounds.Width > 0 && h.Bounds.Height > 0 {
								extraHover = append(extraHover, h.Bounds)
								break
							}
						}
					}
				}
				hoverFull := false
				for i, r := range append(lines, extraHover...) {
					must(d.Move(2, 2))
					must(d.Advance(300 * time.Millisecond))
					must(d.Move(r.X+r.Width/2, r.Y+r.Height/2))
					must(d.Advance(state.Theme().TooltipDelay + 300*time.Millisecond))
					must(d.Paint())
					guard(true)
					text, full := tooltips(d.Snapshot())
					hoverFull = hoverFull || full
					t.Logf("hover[%d] full-note=%t tooltip-label-count-present=%t", i, full, text != "")
				}
				must(d.Move(2, 2))
				must(d.Advance(300 * time.Millisecond))
				// Safe Tab only: no Enter, clicks on controls, submit, or edits. Check all
				// distinct focus targets until the cycle repeats, or a bounded 16 steps.
				focusSeen := map[gfx.ID]bool{}
				focusFull := false
				for i := 0; i < 16; i++ {
					must(d.Key(gfx.KeyTab, 0))
					must(d.Advance(state.Theme().TooltipDelay + 300*time.Millisecond))
					must(d.Paint())
					guard(true)
					curr := d.Snapshot()
					_, full := tooltips(curr)
					focusFull = focusFull || full
					for _, h := range curr.Hits {
						if h.ID == curr.Focused && h.Focusable {
							for _, s := range []string{h.Label, h.Hint, h.Description, h.Value} {
								focusFull = focusFull || match(s)
							}
						}
					}
					if focusSeen[curr.Focused] {
						break
					}
					focusSeen[curr.Focused] = true
				}
				t.Logf("summary visible-lines=%d emitted-lines=%d full-visible=%t full-emitted=%t full-hit=%t focusable-full-hit=%t hover-full=%t focus-full=%t distinct-focuses=%d", len(lines), len(whole), paintFull, emittedFull, fullHit, focusableFullHit, hoverFull, focusFull, len(focusSeen))
				// Cancel via the ordinary cancellation path, not Submit. No operation
				// (including route creation/modification or connection) is exercised.
				state.clickProxyDialog(hitProxyDialogCancel)
				must(d.Paint())
				guard(false)
				if state.modal != modalNone {
					t.Fatal("Cancel failed to close synthetic editor")
				}
				t.Logf("guard cancelled=true committed-routes=0 fake-dials=%d save-calls=%d pick-calls=%d no-command=true", len(world.conns), saves, picks)
				if !paintFull && !hoverFull && !focusFull && !fullHit {
					t.Errorf("full warning not visibly present or exposed through inspected hover/focus/hit paths")
				}
			})
		}
	}
}

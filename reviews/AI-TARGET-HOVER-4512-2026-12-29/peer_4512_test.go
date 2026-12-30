package workbench

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"motty/internal/i18n"
	"motty/internal/sshconn"
	layoutcore "motty/internal/workspace"
)

func TestPeer4512ApproachRU(t *testing.T) {
	for _, mode := range []string{"drawer", "detached"} {
		t.Run(mode, func(t *testing.T) {
			run := func(state *State) {
				withModel(t, state) // temporary DB selection only; no prompt, model invocation or transport
				state.setLanguage(i18n.Russian)
				const tabName = "Проверка длинного имени рабочей вкладки для двух независимых терминалов"
				const suffix = " · вся вкладка (2)"
				ws, one := addConnectedTestSession(t, state, 71, "Альфа", "192.0.2.71")
				one.term = newTerminal(80, 24)
				one.term.shell = &fakeShell{}
				one.term.live = true
				p, ok := state.deck.Pane(ws, state.deck.ActivePane(ws))
				if !ok {
					t.Fatal("missing first pane")
				}
				second, err := state.deck.Split(ws, p.ID, layoutcore.Horizontal)
				if err != nil {
					t.Fatal(err)
				}
				host := Host{ID: 72, Label: "Бета", Address: "192.0.2.72", User: "fixture", Port: 22}
				state.hosts = append(state.hosts, host)
				term := newTerminal(80, 24)
				term.shell = &fakeShell{}
				term.live = true
				state.sessions = append(state.sessions, Session{ID: 72, HostID: 72, Title: host.Label, Address: host.Address, host: host, phase: sshconn.PhaseConnected, term: term})
				if err := state.deck.Bind(ws, second, layoutcore.SessionID(72)); err != nil {
					t.Fatal(err)
				}
				if err := state.deck.Rename(ws, tabName); err != nil {
					t.Fatal(err)
				}
				if err := state.deck.SetNamed(ws, true); err != nil {
					t.Fatal(err)
				}
				addReadyTargetSession(t, state, 73, "Гамма", "192.0.2.73") // ready but not inside group
				state.aiSetSelected(nil)
				state.setAIPanelOpen(true)
				var view *headless.Session
				var win gfx.Rect
				if mode == "drawer" {
					view = openWorkbenchHeadless(t, state)
					win = gfx.Rect{Width: 800, Height: 600}
					if err := view.Resize(800, 600); err != nil {
						t.Fatal(err)
					}
				} else {
					if !state.detachSidePanelAt(sidePanelAssistant, nil) {
						t.Fatal("detach failed")
					}
					w := state.moduleWindows.panels[sidePanelAssistant]
					if w == nil || w.closed {
						t.Fatal("no detached window")
					}
					view, err = headless.Open(w.config(520, 720, nil), nil, headless.Options{Scale: 1})
					if err != nil {
						t.Fatal(err)
					}
					defer view.Close()
					win = gfx.Rect{Width: 520, Height: 720}
				}
				settle := func() {
					t.Helper()
					if err := view.Frame(); err != nil {
						t.Fatal(err)
					}
					if err := view.Advance(350 * time.Millisecond); err != nil {
						t.Fatal(err)
					}
					if err := view.Frame(); err != nil {
						t.Fatal(err)
					}
				}
				settle()
				if mode == "drawer" && state.ai.panel.mode != aiPanelDrawer {
					t.Fatal("not a drawer")
				}
				hit := func(id gfx.ID) gfx.Hit {
					t.Helper()
					h, ok := detachedHitByID(view, id)
					if !ok || h.Offscreen || h.Disabled || h.Bounds.Width <= 0 || !rectContains(win, h.Bounds) {
						t.Fatalf("unavailable row %v: %+v", id, h)
					}
					return h
				}
				move := func(x, y float32) {
					t.Helper()
					if err := view.Move(x, y); err != nil {
						t.Fatal(err)
					}
					settle()
				}
				click := func(id gfx.ID) {
					t.Helper()
					h := hit(id)
					if err := view.Click(h.Bounds.X+h.Bounds.Width/2, h.Bounds.Y+h.Bounds.Height/2); err != nil {
						t.Fatal(err)
					}
					settle()
				}
				selected := func(stage string, want ...uint32) {
					t.Helper()
					if got := state.aiSelectedIDs(); !slices.Equal(got, want) {
						t.Fatalf("%s selected=%v want=%v", stage, got, want)
					}
					t.Logf("%s selection=%v", stage, want)
				}
				click(hitAITarget)
				if !state.ai.panel.targetOpen {
					t.Fatal("popup did not open")
				}
				selected("opened")
				move(4, 4)
				gid := hitAITargetTabs.At(int(ws))
				group := hit(gid)
				n, ok := strings.CutSuffix(group.Label, ":"+tabName+suffix)
				if !ok {
					t.Fatalf("unexpected group label %q", group.Label)
				}
				num, err := strconv.Atoi(n)
				if err != nil || num != 1 || strconv.Itoa(num) != n {
					t.Fatalf("not a positive tab number %q", n)
				}
				groupWant := fmt.Sprintf("%d:%s%s", num, tabName, suffix)
				const ordinaryWant = "Альфа · 192.0.2.71 · Подключено"
				isNear := func(a, b float32) bool { return a-b < 1.1 && b-a < 1.1 }
				rowEvidence := false
				ss := view.Snapshot()
				for i, tx := range ss.Texts {
					if tx.Layer != group.Layer || !isNear(tx.Bounds.Y, group.Bounds.Y) || tx.Bounds.X < group.Bounds.X || !strings.HasPrefix(tx.Value, n+":") {
						continue
					}
					width := ss.TextWidths[i]
					elided := strings.HasSuffix(tx.Value, "…") && !strings.HasSuffix(tx.Value, suffix) && strings.HasPrefix(groupWant, strings.TrimSuffix(tx.Value, "…"))
					clipped := tx.Value == groupWant && width > tx.Bounds.Width+2
					for _, l := range ss.Labels {
						if l.Layer == group.Layer && l.Value == tx.Value && l.Color.Alpha > 0 && isNear(l.Bounds.Y, tx.Bounds.Y) {
							rowEvidence = elided || clipped
							break
						}
					}
					t.Logf("row=%q bounds=%v layer=%d measured=%.2f clip=%v:%v elided=%v clipped=%v hit=%v hint=%q", tx.Value, tx.Bounds, tx.Layer, width, tx.HasClip, tx.ClipOf, elided, clipped, group.Bounds, group.Hint)
				}
				if !rowEvidence {
					t.Fatal("no rendered clipped/ellipsized group label")
				}
				tip := func(stage string) string {
					t.Helper()
					snap := view.Snapshot()
					var out []string
					for _, l := range snap.Labels {
						if l.Layer != tooltipLayer || l.Value == "" || l.Color.Alpha == 0 {
							continue
						}
						if !rectContains(win, l.Bounds) || (l.Clipped && !rectContains(l.Clip, l.Bounds)) {
							t.Errorf("%s tooltip label clipped or off-window: %q %+v clip=%v/%v win=%v", stage, l.Value, l.Bounds, l.Clipped, l.Clip, win)
						}
						// Cross-check rendered labels with canvas text metrics so a stored full string in a too-small box cannot pass.
						fits := false
						for i, tx := range snap.Texts {
							if tx.Layer == tooltipLayer && tx.Value == l.Value && isNear(tx.Bounds.Y, l.Bounds.Y) && snap.TextWidths[i] > 0 && snap.TextWidths[i] <= tx.Bounds.Width+1.1 {
								fits = true
								break
							}
						}
						if !fits {
							t.Errorf("%s tooltip text not measured inside its own box: %q label=%v", stage, l.Value, l.Bounds)
						}
						out = append(out, l.Value)
						t.Logf("%s tooltip line=%q bounds=%v clip=%v/%v layer=%d", stage, l.Value, l.Bounds, l.Clipped, l.Clip, l.Layer)
					}
					return strings.Join(out, " ")
				}
				if got := tip("away"); got != "" {
					t.Fatalf("tooltip already present: %q", got)
				}
				t.Log("away: no tooltip labels")
				hover := func(id gfx.ID, want, stage string) {
					t.Helper()
					h := hit(id)
					move(h.Bounds.X+h.Bounds.Width/2, h.Bounds.Y+h.Bounds.Height/2)
					if view.Snapshot().Hovered != id {
						t.Fatalf("%s actual hovered=%v want=%v", stage, view.Snapshot().Hovered, id)
					}
					got := tip(stage)
					t.Logf("%s visible=%q expected=%q", stage, got, want)
					if got != want {
						t.Errorf("%s tooltip mismatch: got %q; want %q", stage, got, want)
					}
					if !state.ai.panel.targetOpen {
						t.Fatal("hover dismissed menu")
					}
				}
				hover(gid, groupWant, "group")
				selected("group-hover")
				move(4, 4)
				if got := tip("leave"); got != "" {
					t.Fatalf("tooltip remained after leave: %q", got)
				}
				t.Log("leave: no tooltip labels")
				selected("leave")
				hover(hitAITargets.At(71), ordinaryWant, "ordinary")
				selected("ordinary-hover")
				click(gid)
				selected("group-click", 71, 72)
				click(hitAITargets.At(71))
				selected("ordinary-click", 72)
				click(hitAITargets.At(0))
				selected("none-click")
				if state.ai.panel.targetOpen {
					t.Fatal("none did not close popup")
				}
			}
			if mode == "drawer" {
				dir := t.TempDir()
				state := newTestState(t, Options{StatePath: filepath.Join(dir, "state.json"), KnownHostsPath: filepath.Join(dir, "known_hosts")})
				run(state)
			} else {
				withRemoteWindowApplication(t, func(application *app.Application, _ *remoteWindowHost) {
					state, _, _ := newModuleWindowTestState(t, application)
					run(state)
				})
			}
		})
	}
}

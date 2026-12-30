package workbench

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"motty/internal/sshconn"
)

// Real production quick-connect, native headless click/paint/hover, and a
// stock fake transport that delivers a synthetic shell prompt. No network.
// Copy gates are independent of session membership and row/render gates.
func TestReviewSavedHostFilterCopy(t *testing.T) {
	type words struct{ only, all, empty string }
	cases := []struct {
		lang i18n.Language
		want words
	}{
		{i18n.English, words{"Show only connected saved hosts", "Show all saved hosts", "No connected hosts"}},
		{i18n.Russian, words{"Показать сохранённые хосты с подключением", "Показать все сохранённые хосты", "В списке нет хостов"}},
		{i18n.Chinese, words{"仅显示有活动连接的已保存主机", "显示全部已保存主机", "已保存主机均未连接"}},
		{i18n.TraditionalChinese, words{"僅顯示有活動連線的已儲存主機", "顯示全部已儲存主機", "已儲存主機均未連線"}},
	}
	for _, tc := range cases {
		t.Run(tc.lang.String(), func(t *testing.T) {
			world, o := newWorld(t)
			o.Invalidate = func() {}
			const saved = "Fixture saved host"
			if err := saveState(o.StatePath, savedState{Hosts: []savedHost{{Label: saved, Address: "192.0.2.61", Port: 22, User: "fixture"}}}); err != nil {
				t.Fatal(err)
			}
			s := newTestState(t, withSystemLanguages(o, tc.lang.String()))
			if s.language != tc.lang || len(s.hosts) != 1 || s.hosts[0].Label != saved || s.hosts[0].ID == 0 || len(s.sessions) != 0 {
				t.Fatal("seed/language guard")
			}
			// Use the ordinary host-page typed, unsaved SSH target; injected Dial
			// constructs only an in-memory fake. The saved host is a different address.
			typeSearch(s, "ssh fixture@192.0.2.62")
			driver := modalEventDriverSize(t, s, 1400, 900)
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			must(driver.Paint())
			clickPaintedHit(t, driver, hitConnectEmpty)
			if len(s.sessions) != 1 || len(world.configs) != 1 || world.configs[0].Host != "192.0.2.62" || !s.sessions[0].host.quickConnect || s.sessions[0].HostID != 0 || len(s.hosts) != 1 || s.activeSection != sectionTerminal {
				t.Fatalf("ordinary quick-connect guard: sessions=%d dials=%d saved=%d section=%v", len(s.sessions), len(world.configs), len(s.hosts), s.activeSection)
			}
			quickID := s.sessions[0].ID
			if !s.hostsPanel.open {
				s.Click(hitHostsPanel)
			}
			must(driver.Paint())
			if !s.hostsPanel.open || s.hostsPanel.connectedOnly {
				t.Fatal("panel not open/unfiltered")
			}
			makeLive := func(i int) {
				t.Helper()
				fake := world.conns[i]
				fake.set(func(st *sshconn.Status) { st.Phase = sshconn.PhaseConnected; st.ServerVersion = "SSH-2.0-Fixture" })
				s.Wake()
				fake.shell(t).say("$ ")
				s.Wake()
				if s.sessions[i].phase != sshconn.PhaseConnected || s.sessions[i].term == nil || !s.sessions[i].term.live || s.sessions[i].term.ended {
					t.Fatal("ordinary fake shell did not reach live terminal")
				}
				if light, _ := s.sessionLight(&s.sessions[i]); light != lightOn {
					t.Fatal("connected light off")
				}
			}
			mustPaint := func() { t.Helper(); must(driver.Paint()) }
			cleared := func() { t.Helper(); must(driver.Move(8, 8)); mustPaint() }
			// Observe actual label and tooltip, not merely the catalog value.
			button := func(tag string, desired string, filtered bool) {
				t.Helper()
				// Clicking hides the tooltip until the pointer leaves the just-clicked control.
				cleared()
				mustPaint()
				h, ok := hitByIDSnapshot(driver.Snapshot().Hits, hitHostsPanelConnected)
				if !ok || h.Disabled || h.IsLabel || h.Bounds.Width <= 0 || h.Bounds.Height <= 0 || s.hostsPanel.connectedOnly != filtered {
					t.Fatalf("%s toggle missing/state wrong", tag)
				}
				local := s.messages.HostsPanel.OnlyConnected
				if filtered {
					local = s.messages.HostsPanel.ShowAll
				}
				if h.Label != local || !strings.Contains(h.Hint, local) {
					t.Fatalf("%s rendered label/hint=%q/%q not current catalog %q", tag, h.Label, h.Hint, local)
				}
				must(driver.Move(h.Bounds.X+h.Bounds.Width/2, h.Bounds.Y+h.Bounds.Height/2))
				must(driver.Advance(s.Theme().TooltipDelay + 200*time.Millisecond))
				tip := ""
				for _, v := range driver.Snapshot().Labels {
					if v.Layer >= tooltipLayer {
						tip += v.Value
					}
				}
				flat := func(v string) string { return strings.Join(strings.Fields(v), "") }
				if !strings.Contains(flat(tip), flat(local)) {
					t.Fatalf("%s actual hover=%q, want %q", tag, tip, local)
				}
				t.Logf("BUTTON %s filtered=%t drawnTip=%q hit=%q", tag, filtered, tip, h.Label)
				if h.Label != desired {
					t.Errorf("COPY %s got=%q want=%q", tag, h.Label, desired)
				}
				cleared()
			}
			// Check visible text within the actual panel body. Empty copy must fit
			// at original default width. Record geometric values for narrow replay.
			rows := func(tag string, wantRows, wantLive, wantDials int, empty bool) {
				t.Helper()
				mustPaint()
				p := &s.hostsPanel
				actual := hostsPanelHostLabels(s)
				want := []string(nil)
				if wantRows == 1 {
					want = []string{saved}
				}
				if !slices.Equal(actual, want) {
					t.Fatalf("%s rows=%v want=%v", tag, actual, want)
				}
				if len(world.configs) != wantDials || len(world.conns) != wantDials || len(s.sessions) != wantDials || len(s.hosts) != 1 || s.hosts[0].Label != saved || s.sessions[0].HostID != 0 || s.sessions[0].ID != quickID || s.activeSessionID != s.sessions[len(s.sessions)-1].ID || s.modal != modalNone {
					t.Fatalf("%s dial/catalog/active-session guard", tag)
				}
				live := 0
				for i := range s.sessions {
					v := &s.sessions[i]
					kind, _ := s.sessionLight(v)
					if kind == lightOn {
						live++
					}
					if i > 0 && v.HostID != s.hosts[0].ID {
						t.Fatalf("%s saved tab host mismatch", tag)
					}
				}
				if live != wantLive {
					t.Fatalf("%s live=%d want=%d", tag, live, wantLive)
				}
				var texts []string
				emptyFound := false
				savedFound := false
				var textW, room float32
				for _, v := range driver.Snapshot().Labels {
					if v.Layer >= tooltipLayer || v.Bounds.X >= p.body.X+p.body.Width || v.Bounds.X+v.Bounds.Width <= p.body.X || v.Bounds.Y < p.body.Y || v.Bounds.Y > p.body.Y+p.body.Height {
						continue
					}
					texts = append(texts, v.Value)
					if v.Value == saved {
						savedFound = true
					}
					if v.Value == s.messages.HostsPanel.NoConnected {
						emptyFound = true
						var metrics gfx.Canvas
						textW = metrics.TextWidthWeight(v.Value, v.FontSize, v.Weight)
						room = p.body.X + p.body.Width - v.Bounds.X
						if v.Clipped {
							room = min(room, v.Clip.X+v.Clip.Width-v.Bounds.X)
						}
						if textW > room+1 {
							t.Errorf("WIDTH %s visible=%g need=%g", tag, room, textW)
						}
					}
				}
				if emptyFound != empty || savedFound != (wantRows == 1) {
					t.Fatalf("%s drawn panel labels=%q rows=%v emptyFound=%v", tag, texts, actual, emptyFound)
				}
				t.Logf("ROW %s filtered=%t live=%d tabs=%d saved=1 savedRows=%d painted=%q emptyWidth=%.2f room=%.2f fakeDials=%d", tag, p.connectedOnly, live, len(s.sessions), len(actual), texts, textW, room, len(world.configs))
				if empty && s.messages.HostsPanel.NoConnected != tc.want.empty {
					t.Errorf("COPY %s drawn=%q want=%q", tag, s.messages.HostsPanel.NoConnected, tc.want.empty)
				}
			}
			toggle := func() { t.Helper(); cleared(); clickPaintedHit(t, driver, hitHostsPanelConnected); mustPaint() }
			rows("unfiltered-no-live", 1, 0, 1, false)
			button("unfiltered", tc.want.only, false)
			toggle()
			rows("filtered-no-live", 0, 0, 1, true)
			button("filtered", tc.want.all, true)
			makeLive(0)
			rows("filtered-live-quick-only", 0, 1, 1, true)
			toggle()
			rows("unfiltered-live-quick-only", 1, 1, 1, false)
			// Two real session records for the same saved host; two fake transports,
			// individually advanced to live status. A filtered catalog row is unique.
			for i := 1; i <= 2; i++ {
				s.openParsedHost(s.hosts[0], false, true)
				if len(s.sessions) != i+1 || len(world.conns) != i+1 {
					t.Fatal("separate saved tab guard")
				}
				makeLive(i)
				if i == 1 {
					toggle()
				}
				rows(fmt.Sprintf("filtered-%d-saved-tabs", i), 1, i+1, i+1, false)
			}
			toggle()
			rows("unfiltered-final", 1, 3, 3, false)
		})
	}
}

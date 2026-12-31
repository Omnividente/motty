package workbench

import (
	"slices"
	"testing"

	"motty/internal/i18n"
	"motty/internal/sshconn"
)

// Safeguard against describing all saved hosts as disconnected while a
// connected host is simply outside the current text/protocol filter.
// This is an extra source-headless control, using one stock in-memory
// fake connection and no network. Search is entered with UI events;
// the protocol filter state is injected directly.
func TestReviewSavedHostFilterEmptyScope(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese} {
		t.Run(lang.String(), func(t *testing.T) {
			w, o := newWorld(t)
			o.Invalidate = func() {}
			s := newTestState(t, withSystemLanguages(o, lang.String()))
			openHostsPanelForTest(t, s)
			if s.language != lang || len(w.configs) != 1 || len(s.hosts) != 3 || len(s.sessions) != 1 || s.sessions[0].HostID != s.hosts[0].ID {
				t.Fatal("saved fixture setup")
			}
			id := s.sessions[0].ID
			fake := w.conns[0]
			fake.set(func(st *sshconn.Status) { st.Phase = sshconn.PhaseConnected; st.ServerVersion = "SSH-2.0-Fixture" })
			s.Wake()
			fake.shell(t).say("$ ")
			s.Wake()
			if !s.anyHostConnected() || !s.hostConnected(s.hosts[0]) || !s.sessions[0].term.live || s.sessions[0].term.ended {
				t.Fatal("saved fixture not connected")
			}
			drv := modalEventDriverSize(t, s, 1400, 900)
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			must(drv.Paint())
			clickPaintedHit(t, drv, hitHostsPanelConnected)
			must(drv.Paint())
			check := func(tag string, wantRows []string, wantEmpty string) {
				t.Helper()
				must(drv.Paint())
				p := &s.hostsPanel
				if len(w.conns) != 1 || w.conns[0] != fake || !p.connectedOnly || len(w.configs) != 1 || len(s.sessions) != 1 || s.sessions[0].ID != id || s.activeSessionID != id || s.sessions[0].HostID != s.hosts[0].ID || s.sessions[0].term == nil || !s.sessions[0].term.live || s.sessions[0].term.ended || !s.anyHostConnected() || !s.hostConnected(s.hosts[0]) || len(s.hosts) != 3 || !slices.Equal(hostsPanelHostLabels(s), wantRows) || s.hostsPanelQuickConnectPreview().isTemporary {
					t.Fatalf("%s scope guard rows=%v filtered=%t connected=%t previewTemporary=%t", tag, hostsPanelHostLabels(s), p.connectedOnly, s.anyHostConnected(), s.hostsPanelQuickConnectPreview().isTemporary)
				}
				found, wrong, hosts := 0, 0, 0
				for _, v := range drv.Snapshot().Labels {
					if v.Layer >= tooltipLayer || v.Bounds.X >= p.body.Right() || v.Bounds.X+v.Bounds.Width <= p.body.X || v.Bounds.Y < p.body.Y || v.Bounds.Y >= p.body.Bottom() {
						continue
					}
					if wantEmpty != "" && v.Value == wantEmpty {
						found++
					}
					if (v.Value == s.messages.HostsPanel.NoConnected || v.Value == s.messages.NoMatches) && v.Value != wantEmpty {
						wrong++
					}
					if v.Value == s.hosts[0].Label {
						hosts++
					}
				}
				if hosts != len(wantRows) || wrong != 0 || (wantEmpty != "" && found != 1) {
					t.Fatalf("%s empty=%q found=%d opposite=%d paintedHosts=%d", tag, wantEmpty, found, wrong, hosts)
				}
				t.Logf("SCOPE %s liveSaved=true rows=%d text=%q paintedExpected=%d paintedOpposite=%d paintedHost=%d sameSession=true fakeDials=%d", tag, len(wantRows), wantEmpty, found, wrong, hosts, len(w.configs))
			}
			check("connected-visible", []string{s.hosts[0].Label}, "")
			clickPaintedHit(t, drv, hitHostsPanelSearch)
			must(drv.Type("absent fixture row"))
			if s.hostsPanel.search.Text() != "absent fixture row" {
				t.Fatalf("typed search=%q", s.hostsPanel.search.Text())
			}
			check("typed-search-no-match", nil, s.messages.NoMatches)
			// Protocol-only guard; setting this field does not open or dial a host.
			s.hostsPanel.search.SetText("")
			s.hostsPanel.stale = true
			check("text-reset", []string{s.hosts[0].Label}, "")
			s.hostsPanel.kind = connectionTelnet
			s.hostsPanel.stale = true
			check("protocol-no-match", nil, s.messages.NoMatches)
			s.hostsPanel.kind = connectionAll
			s.hostsPanel.stale = true
			check("protocol-reset", []string{s.hosts[0].Label}, "")
		})
	}
}

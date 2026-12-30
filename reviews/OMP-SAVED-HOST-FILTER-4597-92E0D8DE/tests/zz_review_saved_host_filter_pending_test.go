package workbench

import (
	"slices"
	"testing"

	"motty/internal/i18n"
	"motty/internal/sshconn"
)

// The protocol transport reports connected before the terminal receives its
// first output. At that boundary the status-light filter intentionally omits
// the saved host. The empty copy must describe the list rather than claim
// that the transport is disconnected. All connection activity is simulated
// by the stock in-memory transport, and the same session enters the
// connected host list after one synthetic shell prompt.
func TestReviewSavedHostFilterPendingShell(t *testing.T) {
	for _, tc := range []struct {
		lang  i18n.Language
		empty string
	}{
		{i18n.English, "No matching hosts"},
		{i18n.Russian, "В списке нет хостов"},
		{i18n.Chinese, "没有符合条件的主机"},
		{i18n.TraditionalChinese, "沒有符合條件的主機"},
	} {
		t.Run(tc.lang.String(), func(t *testing.T) {
			w, o := newWorld(t)
			o.Invalidate = func() {}
			s := newTestState(t, withSystemLanguages(o, tc.lang.String()))
			openHostsPanelForTest(t, s)
			if s.language != tc.lang || len(w.configs) != 1 || len(s.hosts) != 3 || len(s.sessions) != 1 || s.sessions[0].HostID != s.hosts[0].ID || s.sessions[0].term == nil {
				t.Fatal("saved fixture setup")
			}
			id := s.sessions[0].ID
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
			check := func(tag string, transport, pending, live bool) {
				t.Helper()
				must(drv.Paint())
				p := &s.hostsPanel
				sess := &s.sessions[0]
				wantRows := []string(nil)
				if live {
					wantRows = []string{s.hosts[0].Label}
				}
				if !p.connectedOnly || len(w.configs) != 1 || len(s.sessions) != 1 || len(s.hosts) != 3 ||
					sess.ID != id || s.activeSessionID != id || sess.HostID != s.hosts[0].ID || sess.term == nil || sess.term.ended ||
					(sess.phase == sshconn.PhaseConnected) != transport || sess.shellPending() != pending || sess.term.live != live ||
					s.hostConnected(s.hosts[0]) != live || s.anyHostConnected() != live ||
					!slices.Equal(hostsPanelHostLabels(s), wantRows) {
					t.Fatalf("%s guard transport=%v shellPending=%t live=%t hostConnected=%t rows=%v filtered=%t", tag, sess.phase, sess.shellPending(), sess.term.live, s.hostConnected(s.hosts[0]), hostsPanelHostLabels(s), p.connectedOnly)
				}
				found, hostFound := 0, 0
				painted := ""
				for _, v := range drv.Snapshot().Labels {
					if v.Layer >= tooltipLayer || v.Bounds.X >= p.body.Right() || v.Bounds.X+v.Bounds.Width <= p.body.X || v.Bounds.Y < p.body.Y || v.Bounds.Y >= p.body.Bottom() {
						continue
					}
					if v.Value == s.messages.HostsPanel.NoConnected {
						found++
						painted = v.Value
					}
					if v.Value == s.hosts[0].Label {
						hostFound++
					}
				}
				if (!live && (found != 1 || hostFound != 0)) || (live && (found != 0 || hostFound != 1)) {
					t.Fatalf("%s paintedEmpty=%d paintedHost=%d", tag, found, hostFound)
				}
				t.Logf("PENDING %s transportConnected=%t shellPending=%t terminalLive=%t hostConnected=%t rows=%d text=%q fakeDials=%d", tag, transport, pending, live, s.hostConnected(s.hosts[0]), len(wantRows), painted, len(w.configs))
				if !live && painted != tc.empty {
					t.Errorf("PENDING_COPY %s got=%q want=%q", tag, painted, tc.empty)
				}
			}
			check("before-transport", false, false, false)
			fake := w.conns[0]
			fake.set(func(st *sshconn.Status) { st.Phase = sshconn.PhaseConnected; st.ServerVersion = "SSH-2.0-Fixture" })
			s.Wake()
			shell := fake.shell(t)
			check("transport-before-output", true, true, false)
			shell.say("$ ")
			s.Wake()
			check("after-first-output", true, false, true)
		})
	}
}

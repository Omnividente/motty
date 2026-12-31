//go:build darwin || windows || linux

package workbench

import (
	"github.com/vivaui/viva/gfx"
	"motty/internal/sessionlog"
	"testing"
	"time"
)

func TestReviewSessionLogSearchPaint(t *testing.T) {
	for _, c := range []struct{ name, query, target string }{
		{"ru-host-exact", "Сервер", "Сервер-Ёж"},
		{"ru-host-lower", "сервер", "Сервер-Ёж"},
		{"ru-yo-lower", "ёж", "Сервер-Ёж"},
		{"ascii-lower", "server", "Server-Test"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var now time.Duration
			_, o := sessionLogTestOptions(t, &now)
			state := newTestState(t, withSystemLanguages(o, "ru"))
			if state.language.String() != "ru" {
				t.Fatalf("language=%s", state.language.String())
			}
			for i, name := range []string{"Сервер-Ёж", "Server-Test"} {
				rec := sessionlog.Record{ID: []string{"test-a", "test-b"}[i], RunID: state.sessionLogs.runID, Host: name, Protocol: sessionlog.ProtocolSSH, StartedAt: state.wallNow()}
				if e := state.sessionLogs.store.Start(rec); e != nil {
					t.Fatal(e)
				}
			}
			state.openSessionLogs()
			v := &state.sessionLogs.view
			wait := func(q string) {
				t.Helper()
				until := time.Now().Add(5 * time.Second)
				for time.Now().Before(until) {
					state.Wake()
					if v.loaded && !v.loading && v.appliedSearch == q {
						return
					}
					time.Sleep(time.Millisecond * 5)
				}
				t.Fatalf("not settled: %q", q)
			}
			wait("")
			if v.matched != 2 {
				t.Fatalf("setup: %d", v.matched)
			}
			win := gridPageWindow(t, state, gfx.Size{Width: 1400, Height: 900})
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			must(win.Rest())
			h, ok := hitByIDSnapshot(win.Snapshot().Hits, hitSessionLogsSearch)
			if !ok {
				t.Fatal("no painted search input")
			}
			drv := win.Driver()
			must(drv.Click(h.Bounds.X+h.Bounds.Width/2, h.Bounds.Y+h.Bounds.Height/2))
			must(drv.Type(c.query))
			wait(c.query)
			must(drv.Paint())
			must(win.Rest())
			row, empty := false, false
			for _, l := range win.Snapshot().Texts {
				if l.Value == c.target {
					row = true
				}
				if l.Value == state.messages.SessionLogs.NoMatches {
					empty = true
				}
			}
			t.Logf("case=%s typed=%q rows=%d matched=%d total=%d paintedRow=%t paintedNoMatches=%t", c.name, v.search.String(), len(v.rows), v.matched, v.total, row, empty)
			if v.search.String() != c.query || v.total != 2 || v.matched != 1 || len(v.rows) != 1 || !row || empty {
				t.Error("expected one matching row after typing")
			}
		})
	}
}

package workbench

import (
	"fmt"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"motty/internal/sshconn"
	"path/filepath"
	"strings"
	"testing"
)

// Independent observation of the normal connecting -> authenticating transition.
// Do not force session.stage or err, change trust settings, or call a real dialer.
func TestObserveHostKeyDisclosureInNaturalConnectionPaint(t *testing.T) {
	for _, c := range []struct {
		lang                     i18n.Language
		tag                      string
		width, height            int
		size                     interfaceTextSize
		login, known, stateWords string
	}{
		{i18n.English, "EN", 1400, 900, interfaceTextSizeDefault, "Trying your keys and ssh-agent", "Matches the key saved in known_hosts", "auto-trusted and saved"},
		{i18n.Russian, "RU", 1400, 900, interfaceTextSizeDefault, "Попытка входа с вашими ключами и через ssh-agent", "Совпадает с ключом, сохранённым в known_hosts", "автоматически принят и сохранён"},
		{i18n.Russian, "RU", 820, 580, interfaceTextSizeMax, "Попытка входа с вашими ключами и через ssh-agent", "Совпадает с ключом, сохранённым в known_hosts", "автоматически принят и сохранён"},
	} {
		for _, auto := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%dx%d/%dpx/auto=%v", c.tag, c.width, c.height, c.size, auto), func(t *testing.T) {
				w, opts := newWorld(t)
				opts.AIStorePath = filepath.Join(t.TempDir(), "ai.db")
				state := newTestState(t, opts)
				defer state.setInterfaceTextSize(state.interfaceTextSize)
				state.setLanguage(c.lang)
				state.setInterfaceTextSize(c.size)
				view := openWorkbenchHeadless(t, state)
				if err := view.Resize(c.width, c.height); err != nil {
					t.Fatal(err)
				}
				fake := connect(t, state, w)
				if len(w.conns) != 1 || len(state.sessions) != 1 {
					t.Fatal("missing fake connection")
				}
				// The stock fixture has a 43-character invented printable fingerprint payload.
				key := testHostKey
				if len(strings.TrimPrefix(key.Fingerprint, "SHA256:")) != 43 {
					t.Fatal("invalid fixture length")
				}
				key.AutoTrusted = true
				fake.set(func(s *sshconn.Status) {
					s.Phase = sshconn.PhaseAuthenticating
					if auto {
						s.HostKey = key
					}
				})
				state.Wake()
				session := &state.sessions[0]
				if session.phase != sshconn.PhaseAuthenticating || session.err != nil || !state.showsProgress(session) {
					t.Fatalf("unreachable progress card: phase=%v err=%v", session.phase, session.err)
				}
				hs := session.details[stageHostKey]
				if auto {
					if !strings.Contains(hs, c.stateWords) || !strings.Contains(hs, key.Type+" "+key.Fingerprint) {
						t.Fatalf("wrong auto saved backing: %q", hs)
					}
				} else if hs != c.known {
					t.Fatalf("wrong known backing: %q", hs)
				}
				if err := view.Frame(); err != nil {
					t.Fatal(err)
				}
				snap := view.Snapshot()
				hit, ok := hitByIDSnapshot(snap.Hits, hitConnLog)
				if !ok || hit.Offscreen || hit.Disabled {
					t.Fatal("connection progress card is not on screen")
				}
				win := gfx.Rect{Width: float32(c.width), Height: float32(c.height)}
				if !rectContains(win, hit.Bounds) {
					t.Fatalf("Show Log not visible: %+v", hit)
				}
				var foundLogin bool
				var keyRows []string
				var labelRows []string
				for _, l := range snap.Labels {
					if l.Value == "" {
						continue
					}
					labelRows = append(labelRows, l.Value)
				}
				var drawRows []string
				for i, tx := range snap.Texts {
					if tx.Value == "" {
						continue
					}
					drawRows = append(drawRows, tx.Value)
					if strings.Contains(tx.Value, "SHA256:") || strings.Contains(tx.Value, "known_hosts") || strings.Contains(tx.Value, "Новый хост") || strings.Contains(tx.Value, "New host") || strings.Contains(tx.Value, c.stateWords) {
						keyRows = append(keyRows, tx.Value)
					}
					if tx.Value != c.login && !(strings.HasSuffix(tx.Value, "…") && len([]rune(tx.Value)) > 7 && strings.HasPrefix(c.login, strings.TrimSuffix(tx.Value, "…"))) {
						continue
					}
					if i >= len(snap.TextWidths) {
						t.Fatal("missing renderer measurement")
					}
					measured := snap.TextWidths[i]
					if measured <= 0 || measured > tx.Bounds.Width+1.5 || !rectContains(win, tx.Bounds) {
						t.Fatalf("login draw outside box: measured=%.2f bounds=%+v", measured, tx.Bounds)
					}
					matches := 0
					for _, l := range snap.Labels {
						if l.Value == tx.Value && l.Layer == tx.Layer && l.Bounds.Width > 0 && l.Bounds.Height > 0 && rectContains(win, l.Bounds) && (!l.Clipped || rectContains(l.Clip, l.Bounds)) {
							matches++
						}
					}
					if matches != 1 {
						t.Fatalf("visible login label matches=%d", matches)
					}
					t.Logf("actual painted login row=%q glyphWidth=%.2f bounds=%+v", tx.Value, measured, tx.Bounds)
					foundLogin = true
				}
				t.Logf("phase=%v stage=%d actualDisplayStage=%d hostKeyBacking=%q auto=%v known=%v allPaintedLabels=%q allDrawText=%q hostKeyDraws=%q", session.phase, session.stage, connectionDisplayStage(session), hs, auto, !auto, labelRows, drawRows, keyRows)
				if !foundLogin || connectionDisplayStage(session) != stageLogin {
					t.Fatalf("natural current card does not show expected login row")
				}
				log := string(appendConnectionLog(nil, session))
				fullLine := "Auto-trusted and saved new host key: " + key.Type + " " + key.Fingerprint
				expect := 0
				if auto {
					expect = 1
				}
				if strings.Count(log, fullLine) != expect || len(w.configs) != 1 {
					t.Fatalf("log or fake dial count changed: count=%d fakeDials=%d", strings.Count(log, fullLine), len(w.configs))
				}
				t.Logf("autoSavedFullDiagnosticCount=%d fakeDials=%d noRealConnections=true", strings.Count(log, fullLine), len(w.configs))
			})
		}
	}
}

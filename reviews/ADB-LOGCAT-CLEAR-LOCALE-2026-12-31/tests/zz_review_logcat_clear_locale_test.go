//go:build darwin || linux || windows

package workbench

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"motty/internal/adb"
	"motty/internal/i18n"
	"motty/internal/sshconn"
)

// Same connected fake session and Logcat entry point as the stock headless test.
// Only the toolbar's open-confirmation and the dialog's Cancel buttons are pressed.
func TestReviewLogcatClearLocale(t *testing.T) {
	langs := []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese}
	for _, size := range []struct {
		w, h int
		px   interfaceTextSize
	}{{1400, 900, 14}, {820, 580, 18}} {
		for _, from := range langs {
			for _, to := range langs {
				if from == to {
					continue
				}
				t.Run(fmt.Sprintf("%dx%d-px%d/%s-to-%s", size.w, size.h, size.px, from.String(), to.String()), func(t *testing.T) {
					world, o := newWorld(t)
					o = withSystemLanguages(o, from.String())
					o.Group = NewGroup()
					o.Invalidate = func() {}
					st := newTestState(t, o)
					o.WindowID = 2
					other := newTestState(t, o)
					other.Click(hitSettings)
					other.selectSettingsCategory(settingsAppearance)
					for i := 0; other.interfaceTextSize < size.px && i < 8; i++ {
						other.Click(hitSettingsTextSizeUp)
					}
					other.selectSettingsCategory(settingsGeneral)
					if st.language != from || other.language != from || st.interfaceTextSize != size.px || other.interfaceTextSize != size.px {
						t.Fatal("language/font precondition")
					}
					fake := connect(t, st, world)
					fake.set(func(s *sshconn.Status) {
						s.Phase = sshconn.PhaseConnected
						s.ServerVersion = "SSH-2.0-Test"
						s.Method = "password"
					})
					st.Wake()
					fake.shell(t).say("\x1b[0m")
					st.Wake()
					var streams, clears atomic.Int32
					conn := &fakeADBLogcatConn{fakeConn: fake,
						streamFn: func(ctx context.Context, _ adb.LogcatOptions, _ int, started func(), line func([]byte) bool) error {
							streams.Add(1)
							if started != nil {
								started()
							}
							line([]byte("12-24 20:45:01.100  1000  1001 I Demo: filtered-out review line\n"))
							line([]byte("12-24 20:45:01.200  1000  1001 E Demo: visible review line\n"))
							<-ctx.Done()
							return ctx.Err()
						},
						clearFn: func(context.Context, adb.LogcatBuffer) error { clears.Add(1); return nil }}
					const device = "synthetic-device"
					s, ok := st.sessionByIDPointer(st.activeSessionID)
					if !ok {
						t.Fatal("session missing")
					}
					s.host.Protocol = protocolADB
					s.host.Address = device
					s.conn = conn
					s.phase = sshconn.PhaseConnected
					if !st.clickRemoteLogs(hitServerLogs) {
						t.Fatal("Logcat toolbar route")
					}
					t.Cleanup(func() { st.closeRemoteLogs(s) })
					v := s.remoteLogs
					waitForCondition(t, 2*time.Second, func() bool {
						if v == nil || v.buffer == nil {
							return false
						}
						v.buffer.snapshot(&v.snapshot)
						return len(v.snapshot.lines) == 2
					}, "two synthetic lines")
					lc, buf := v.logcat, v.buffer
					if lc.buffer != adb.LogcatBufferDefault {
						t.Fatal("default buffer precondition")
					}
					lc.minLevel = logcatLevelError
					v.updateMatches()
					if !slices.Equal(v.matches, []int{1}) {
						t.Fatalf("filter matches %v", v.matches)
					}
					lines := slices.Clone(v.snapshot.lines)
					id := s.ID
					d := modalEventDriverSize(t, st, size.w, size.h)
					must := func(err error) {
						t.Helper()
						if err != nil {
							t.Fatal(err)
						}
					}
					must(d.Advance(300 * time.Millisecond))
					guard := func() {
						t.Helper()
						cur, found := st.sessionByIDPointer(id)
						if !found || cur != s || s.conn != conn || s.phase != sshconn.PhaseConnected || s.host.Address != device || s.remoteLogs != v || v.buffer != buf || v.logcat != lc || lc.buffer != adb.LogcatBufferDefault || lc.minLevel != logcatLevelError || !slices.Equal(v.matches, []int{1}) || !slices.Equal(v.snapshot.lines, lines) || lc.clearing || clears.Load() != 0 || streams.Load() != 1 || len(world.conns) != 1 {
							t.Fatal("capture/session/filter/fake counters changed")
						}
					}
					guard()
					click := func(id gfx.ID) { t.Helper(); clickPaintedHit(t, d, id); must(d.Advance(300 * time.Millisecond)) }
					// Compare the entire warning, strictly in paint order. Only line-wrap
					// boundaries can consume a space (or none, for CJK); interior characters
					// and punctuation stay exact.
					containsWrapped := func(parts []string, want string) bool {
						for i := range parts {
							rest := want
							for _, p := range parts[i:] {
								if p == "" {
									continue
								}
								if !strings.HasPrefix(rest, p) {
									break
								}
								rest = strings.TrimPrefix(rest, p)
								if rest == "" {
									return true
								}
								rest = strings.TrimPrefix(rest, " ")
							}
						}
						return false
					}
					check := func(stage string, lang, prior i18n.Language, switched bool) {
						t.Helper()
						guard()
						snap := d.Snapshot()
						if st.modal != modalForm || !st.form.danger || st.form.initial != hitFormCancel || snap.Focused != hitFormCancel {
							t.Fatal("confirmation/safe focus guard")
						}
						hit := func(id gfx.ID) string {
							for _, h := range snap.Hits {
								if h.ID == id && !h.IsLabel && !h.Backdrop && h.Bounds.Width > 0 && h.Bounds.Height > 0 {
									return h.Label
								}
							}
							return ""
						}
						m := i18n.For(lang)
						mr := m.RemoteLogs
						old := i18n.For(prior).RemoteLogs
						desc := fmt.Sprintf(mr.LogcatClearDescriptionFmt, device, mr.LogcatBufferDefault)
						oldDesc := fmt.Sprintf(old.LogcatClearDescriptionFmt, device, old.LogcatBufferDefault)
						var visible []string
						for _, l := range snap.Labels {
							if l.Layer < dialogLayer || l.Layer >= tooltipLayer || l.Bounds.Width <= 0 || l.Bounds.Height <= 0 || l.Value == "" {
								continue
							}
							b := l.Bounds
							if b.X < -1 || b.Y < -1 || b.X+b.Width > float32(size.w)+1 || b.Y+b.Height > float32(size.h)+1 {
								continue
							}
							if l.Clipped {
								c := l.Clip
								if b.X < c.X-1 || b.Y < c.Y-1 || b.X+b.Width > c.X+c.Width+1 || b.Y+b.Height > c.Y+c.Height+1 {
									continue
								}
							}
							visible = append(visible, l.Value)
						}
						renderedLabel := func(str string) int {
							n := 0
							for _, v := range visible {
								if v == str {
									n++
								}
							}
							return n
						}
						title := st.form.title == mr.LogcatClear && renderedLabel(mr.LogcatClear) >= 2
						warning := st.form.description == desc && containsWrapped(visible, desc)
						submit := st.form.submit == mr.LogcatClear && hit(hitFormSubmit) == mr.LogcatClear
						cancel := hit(hitFormCancel) == m.Cancel && renderedLabel(m.Cancel) >= 1
						stale := switched && st.form.title == old.LogcatClear && st.form.description == oldDesc && hit(hitFormSubmit) == old.LogcatClear && containsWrapped(visible, oldDesc)
						t.Logf("stage=%s locale=%s title=%t full-warning=%t submit=%t cancel=%t old-trio=%t focused-cancel=true clear-calls=%d", stage, lang.String(), title, warning, submit, cancel, stale, clears.Load())
						if !title || !warning || !submit || !cancel || stale {
							t.Errorf("%s unexpected labels: model=%q | %q | %q; paint=%q; submit=%q cancel=%q", stage, st.form.title, st.form.description, st.form.submit, visible, hit(hitFormSubmit), hit(hitFormCancel))
						}
					}
					click(hitLogcatClear)
					check("open", from, from, false)
					clickSettingsChoice(t, other, other.settingsLanguageLabel(to))
					// The fake Invalidate callback has no scheduler. Force a new real frame in
					// the first window before comparing its paint and hit records.
					must(d.Paint())
					must(d.Advance(300 * time.Millisecond))
					if st.language != to || other.language != to {
						t.Fatal("second-window changed language did not propagate")
					}
					check("switch", to, from, true)
					click(hitFormCancel)
					if st.modal != modalNone {
						t.Fatal("Cancel did not close")
					}
					guard()
					click(hitLogcatClear)
					check("reopen", to, from, false)
					click(hitFormCancel)
					if st.modal != modalNone {
						t.Fatal("fresh Cancel did not close")
					}
					guard()
					t.Log("two actual Cancels; capture unchanged: session, target, buffer, two entries, Error filter with one hidden entry; fake streams=1; device clear calls=0")
				})
			}
		}
	}
}

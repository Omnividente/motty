package workbench

import (
	"fmt"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"testing"
)

// Windowed status line only. A synthetic RDP peer supplies the picture. The
// native window manager and physical taskbar do not participate.
func TestRelease24RussianRDPStrip(t *testing.T) {
	state, session, _, _, _ := followState(t, 1, false, gfx.Size{Width: 1400, Height: 900})
	state.setLanguage(i18n.Russian)
	driver := desktopDriver(t, state)
	for _, wantReleased := range []bool{false, true, false} {
		if session.desk.released != wantReleased {
			state.toggleCapture(session.desk)
		}
		if err := repaintDesktopDriver(driver, state); err != nil {
			t.Fatal(err)
		}
		s := driver.Snapshot()
		want := "Клавиатура на сервере · %s — вернуть в Motty"
		other := "Клавиатура в Motty · %s — передать серверу"
		if wantReleased {
			want, other = other, want
		}
		want, other = fmt.Sprintf(want, desktopEscapeChord), fmt.Sprintf(other, desktopEscapeChord)
		got, old := 0, 0
		for _, l := range s.Labels {
			if l.Value == other {
				old++
			}
			if l.Value != want {
				continue
			}
			b := l.Bounds
			if b.Width <= 0 || b.Height <= 0 || b.X < 0 || b.Y < 0 || b.X+b.Width > float32(s.Width)+1 || b.Y+b.Height > float32(s.Height)+1 {
				t.Fatalf("label bounds %+v outside %dx%d", b, s.Width, s.Height)
			}
			got++
		}
		if got != 1 || old != 0 || session.desk.released != wantReleased {
			t.Fatalf("windowed: hint=%q matches=%d opposite=%d released=%t", want, got, old, session.desk.released)
		}
		t.Logf("windowed %dx%d released=%t full=%q oppositeCount=%d", s.Width, s.Height, wantReleased, want, old)
	}
}

package workbench

import (
	"fmt"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Uses only the saved-flag, no actual secret or clipboard. A driver Tab focuses
// Scan/Paste without invoking either; Remove/Keep only toggles the unsaved draft.
func TestReviewRDP820Scrollbar(t *testing.T) {
	for _, saved := range []bool{false, true} {
		t.Run(fmt.Sprintf("saved-%v", saved), func(t *testing.T) {
			world, opts := newWorld(t)
			s := newTestState(t, opts)
			s.setLanguage(i18n.Russian)
			defer s.setInterfaceTextSize(s.interfaceTextSize)
			s.setInterfaceTextSize(interfaceTextSizeMax)
			v := modalEventDriverSize(t, s, 820, 580)
			s.openHostDialog()
			s.editor.setProtocol(protocolRDP)
			s.editor.appendTOTP = true
			s.editor.otpSaved = saved
			if err := v.Advance(time.Second); err != nil {
				t.Fatal(err)
			}
			paint := func() {
				t.Helper()
				if err := v.Paint(); err != nil {
					t.Fatal(err)
				}
			}
			paint()
			f := &s.editor.form
			bottom := func() float32 {
				r := f.body.otp.paste.Rect()
				if saved {
					r = f.body.otp.remove.Rect()
				}
				return r.Y + r.Height
			}
			dy := bottom() - (f.viewport.Y + f.viewport.Height) + 5
			if dy > 0 {
				if err := v.Scroll(gfx.ScrollEvent{X: f.viewport.X + f.viewport.Width/2, Y: f.viewport.Y + f.viewport.Height/2, DeltaY: dy, Precise: true}); err != nil {
					t.Fatal(err)
				}
				if err := v.Pump(); err != nil {
					t.Fatal(err)
				}
				paint()
			}
			faces := func() {
				t.Helper()
				scan, paste, bar := paintedHit(t, v, hitDialogOTPScan), paintedHit(t, v, hitDialogOTPPaste), paintedHit(t, v, hitHostFormScrollbar)
				buttons := []gfx.Hit{scan, paste}
				if saved {
					buttons = append(buttons, paintedHit(t, v, hitDialogOTPRemove))
				} else {
					for _, h := range v.Snapshot().Hits {
						if h.ID == hitDialogOTPRemove && !h.IsLabel && h.Bounds.Width > 0 {
							t.Fatal("remove exposed without saved flag")
						}
					}
				}
				checkButtonLabels(t, v, f.viewport, buttons...)
				for _, h := range buttons {
					if rectsOverlap(h.Bounds, bar.Bounds) {
						t.Errorf("%q overlaps scrollbar: %v vs %v", h.Label, h.Bounds, bar.Bounds)
					}
				}
				t.Logf("scan=%+v paste=%+v wrapped=%v bar=%+v group=%+v", scan.Bounds, paste.Bounds, paste.Bounds.Y > scan.Bounds.Y, bar.Bounds, f.body.group.Rect())
				if bottom() > f.body.group.Rect().Y {
					t.Errorf("OTP below group: bottom=%v, group=%v", bottom(), f.body.group.Rect())
				}
			}
			faces()
			clickPaintedHit(t, v, hitDialogOTP)
			paint()
			key := func(k gfx.Key) {
				t.Helper()
				if err := v.Key(k, 0); err != nil {
					t.Fatal(err)
				}
				if err := v.Pump(); err != nil {
					t.Fatal(err)
				}
				paint()
			}
			for _, id := range []gfx.ID{hitDialogOTPScan, hitDialogOTPPaste} {
				key(gfx.KeyTab)
				if got := v.Snapshot().Focused; got != id {
					t.Fatalf("focus=%v want %v", got, id)
				}
			}
			if saved {
				key(gfx.KeyTab)
				if v.Snapshot().Focused != hitDialogOTPRemove {
					t.Fatal("Remove missing from focus order")
				}
				key(gfx.KeySpace)
				if !s.editor.otpRemove {
					t.Fatal("Space did not select Remove")
				}
				faces()
				clickPaintedHit(t, v, hitDialogOTPRemove)
				paint()
				if s.editor.otpRemove {
					t.Fatal("pointer Keep did not restore draft")
				}
			}
			if len(world.configs) != 0 || len(world.conns) != 0 || s.modal != modalNewHost || s.editor.value(fieldOTP) != "" {
				t.Fatal("unexpected dial or draft")
			}
		})
	}
}

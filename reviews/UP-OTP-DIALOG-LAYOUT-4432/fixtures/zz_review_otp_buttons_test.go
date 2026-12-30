package workbench

import (
	"fmt"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Every profile is test-only. otpSaved is a synthetic availability flag;
// no actual secret is created or read. Do not exercise Scan/Paste/Save/Test.
func TestOTPRemoveKeepReview(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.English, i18n.Chinese, i18n.TraditionalChinese, i18n.Russian} {
		for _, size := range []interfaceTextSize{interfaceTextSizeDefault, interfaceTextSizeMax} {
			for _, w := range []int{760, 1000, 1400} {
				for _, rdp := range []bool{false, true} {
					scope := "SSH"
					if rdp {
						scope = "RDP"
					}
					t.Run(fmt.Sprintf("%s/%d/%d/%s", lang, size, w, scope), func(t *testing.T) {
						world, opts := newWorld(t)
						state := newTestState(t, opts)
						state.setLanguage(lang)
						defer state.setInterfaceTextSize(state.interfaceTextSize)
						state.setInterfaceTextSize(size)
						state.openHostDialog()
						if rdp {
							state.editor.setProtocol(protocolRDP)
							state.editor.appendTOTP = true
						} else {
							state.Click(hitDialogOTPSection)
						}
						driver := modalEventDriverSize(t, state, w, 1200)
						paint := func() {
							t.Helper()
							if err := driver.Paint(); err != nil {
								t.Fatal(err)
							}
						}
						paint()
						for _, h := range driver.Snapshot().Hits {
							if h.ID == hitDialogOTPRemove && !h.IsLabel && h.Bounds.Width > 0 {
								t.Fatal("Remove present without a saved OTP flag")
							}
						}
						state.editor.otpSaved = true
						if err := driver.Advance(time.Second); err != nil {
							t.Fatal(err)
						}
						paint()
						// If the RDP/stacked layout is taller, reveal the row using the
						// actual form's scroll event, not by moving its hit box.
						reveal := func() {
							t.Helper()
							view := state.editor.form.viewport
							r := state.editor.form.body.otp.remove.Rect()
							dy := r.Y + r.Height - (view.Y + view.Height) + 8
							if dy > 0 {
								if err := driver.Scroll(gfx.ScrollEvent{X: view.X + view.Width/2, Y: view.Y + view.Height/2, DeltaY: dy, Precise: true}); err != nil {
									t.Fatal(err)
								}
								if err := driver.Pump(); err != nil {
									t.Fatal(err)
								}
								paint()
							}
						}
						reveal()
						hostCount := len(state.hosts)
						checkDraft := func(want bool) {
							t.Helper()
							if state.editor.otpRemove != want || !state.editor.otpSaved || state.modal != modalNewHost || state.editor.value(fieldOTP) != "" || len(world.configs) != 0 || len(world.conns) != 0 || len(state.hosts) != hostCount {
								t.Fatalf("wrong draft/modal/host count or dial: remove=%t saved=%t modal=%v hosts=%d dials=%d", state.editor.otpRemove, state.editor.otpSaved, state.modal, len(state.hosts), len(world.configs))
							}
						}
						checkFace := func(t *testing.T) {
							t.Helper()
							scan := paintedHit(t, driver, hitDialogOTPScan)
							paste := paintedHit(t, driver, hitDialogOTPPaste)
							action := paintedHit(t, driver, hitDialogOTPRemove)
							want := state.messages.Tools.OTPRemove
							if state.editor.otpRemove {
								want = state.messages.Tools.OTPKeep
							}
							if action.Label != want || scan.Label != state.messages.Tools.OTPScan || paste.Label != state.messages.Tools.OTPPaste {
								t.Errorf("unexpected localized label, action=%q want %q", action.Label, want)
							}
							checkButtonLabels(t, driver, state.editor.form.viewport, scan, paste, action)
							// Log intrinsic visual text width and actual clip for the action,
							// not just its advertised semantic name.
							frame := driver.Snapshot()
							for i, tx := range frame.Texts {
								if tx.Value == want && rectsOverlap(action.Bounds, tx.Bounds) {
									t.Logf("face=%q field=%s hit=(%.2f,%.2f %.2fx%.2f) scan_y=%.2f paste_y=%.2f viewport=(%.2f,%.2f %.2fx%.2f) text_width=%.2f clip=(%.2f,%.2f %.2fx%.2f)", want, scope, action.Bounds.X, action.Bounds.Y, action.Bounds.Width, action.Bounds.Height, scan.Bounds.Y, paste.Bounds.Y, state.editor.form.viewport.X, state.editor.form.viewport.Y, state.editor.form.viewport.Width, state.editor.form.viewport.Height, frame.TextWidths[i], tx.ClipOf.X, tx.ClipOf.Y, tx.ClipOf.Width, tx.ClipOf.Height)
									break
								}
							}
						}
						checkDraft(false)
						t.Run("remove_layout", checkFace)
						// Use the focused OTP field as a real keyboard entry point and traverse
						// via Tab. Do not activate Scan or Paste; no clipboard or files touched.
						clickPaintedHit(t, driver, hitDialogOTP)
						paint()
						tabs := 0
						for driver.Snapshot().Focused != hitDialogOTPRemove && tabs < 50 {
							if err := driver.Key(gfx.KeyTab, 0); err != nil {
								t.Fatal(err)
							}
							if err := driver.Pump(); err != nil {
								t.Fatal(err)
							}
							paint()
							tabs++
						}
						if driver.Snapshot().Focused != hitDialogOTPRemove {
							t.Fatalf("Remove not reached by Tab in %d steps", tabs)
						}
						t.Logf("Tab reached remove in %d steps", tabs)
						if err := driver.Key(gfx.KeySpace, 0); err != nil {
							t.Fatal(err)
						}
						if err := driver.Pump(); err != nil {
							t.Fatal(err)
						}
						paint()
						checkDraft(true)
						t.Run("keep_layout", checkFace)
						if err := driver.Key(gfx.KeyEnter, 0); err != nil {
							t.Fatal(err)
						}
						if err := driver.Pump(); err != nil {
							t.Fatal(err)
						}
						paint()
						checkDraft(false)
						// Both labels are one reversible in-memory decision before Save.
						// Choose a point within the visible part even on the failing base.
						clickAction := func() {
							t.Helper()
							h := paintedHit(t, driver, hitDialogOTPRemove).Bounds
							v := state.editor.form.viewport
							x0 := max(h.X, v.X)
							x1 := min(h.X+h.Width, v.X+v.Width)
							y0 := max(h.Y, v.Y)
							y1 := min(h.Y+h.Height, v.Y+v.Height)
							if x1 <= x0 || y1 <= y0 {
								t.Fatalf("no visible portion for pointer action %v vs %v", h, v)
							}
							if err := driver.Click((x0+x1)/2, (y0+y1)/2); err != nil {
								t.Fatal(err)
							}
							if err := driver.Pump(); err != nil {
								t.Fatal(err)
							}
							paint()
						}
						clickAction()
						checkDraft(true)
						clickAction()
						checkDraft(false)
						t.Log("keyboard Space and Enter, pointer Remove and Keep toggled draft only; no real secret, dial or host save")
					})
				}
			}
		}
	}
}

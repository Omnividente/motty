package workbench

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"motty/internal/i18n"
)

// Separate, observation-only captures. Geometry verdict comes from
// TestLocalizedDialogButtons and TestOTPRemoveKeepReview, not these outputs.
func TestOTPRemoveKeepPictures(t *testing.T) {
	out := os.Getenv("OTP_REVIEW_OUTPUT")
	if out == "" {
		t.Fatal("scratch-only output directory must be specified")
	}
	for _, pair := range []struct {
		name   string
		remove bool
	}{{"remove", false}, {"keep", true}} {
		t.Run(pair.name, func(t *testing.T) {
			s := newTestState(t, testOptions(t))
			s.setLanguage(i18n.Russian)
			defer s.setInterfaceTextSize(s.interfaceTextSize)
			s.setInterfaceTextSize(interfaceTextSizeMax)
			s.openHostDialog()
			s.editor.otpSaved = true
			s.editor.otpRemove = pair.remove
			s.Click(hitDialogOTPSection)
			v, err := headless.Open(s.WindowConfig(app.Config{Title: "OTP layout check", Width: 1000, Height: 1200, Tree: Tree(), Paint: s.Paint, OnPointer: s.Pointer, OnKey: s.Key, OnScroll: s.Scroll}), new(gfx.Canvas), headless.Options{Scale: 1})
			if err != nil {
				t.Fatal(err)
			}
			defer v.Close()
			if err = v.Rest(); err != nil {
				t.Fatal(err)
			}
			field := paintedHit(t, v.Driver(), hitDialogOTP)
			scan := paintedHit(t, v.Driver(), hitDialogOTPScan)
			action := paintedHit(t, v.Driver(), hitDialogOTPRemove)
			if action.Label == "" {
				t.Fatal("missing action")
			}
			total, err := v.Image()
			if err != nil {
				t.Fatal(err)
			}
			save := func(name string, img image.Image) {
				f, err := os.Create(filepath.Join(out, name))
				if err != nil {
					t.Fatal(err)
				}
				if err = png.Encode(f, img); err != nil {
					f.Close()
					t.Fatal(err)
				}
				if err = f.Close(); err != nil {
					t.Fatal(err)
				}
			}
			view := s.editor.form.viewport
			// Exact crop from generated RGBA. No resampling/overpainting. Keep
			// enough context to see the viewport boundary and all OTP actions.
			rect := image.Rect(int(math.Floor(float64(view.X)))-4, int(math.Floor(float64(min(field.Bounds.Y, scan.Bounds.Y))))-4, int(math.Ceil(float64(view.X+view.Width)))+4, int(math.Ceil(float64(max(scan.Bounds.Y+scan.Bounds.Height, action.Bounds.Y+action.Bounds.Height))))+6).Intersect(total.Bounds())
			if rect.Empty() {
				t.Fatal("empty crop")
			}
			name := fmt.Sprintf("%s-ru-max-1000", pair.name)
			save(name+"-full.png", total)
			save(name+"-crop.png", total.SubImage(rect))
			t.Logf("frame=%v crop=%v viewport=%v action=%q %v", total.Bounds(), rect, view, action.Label, action.Bounds)
		})
	}
}

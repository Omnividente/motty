//go:build !js

package workbench

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/configstore"
	"motty/internal/i18n"
	"motty/internal/sshconn"
)

func busyPaintInside(outer, inner gfx.Rect) bool {
	const epsilon = .05
	return inner.Width > 0 && inner.Height > 0 &&
		inner.X+epsilon >= outer.X && inner.Y+epsilon >= outer.Y &&
		inner.X+inner.Width <= outer.X+outer.Width+epsilon &&
		inner.Y+inner.Height <= outer.Y+outer.Height+epsilon
}

func busyPaintVisible(frame gfx.Rect, l app.Label) bool {
	return busyPaintInside(frame, l.Bounds) && (!l.Clipped || busyPaintInside(l.Clip, l.Bounds))
}

// LabelAligned moves the text origin but preserves the entire texture box's
// width. Use the actual frame Label to establish drawn text, then correlate
// its exact origin/value/layer/style with the canvas entry to measure the
// proportional text advance, not the unused transparent remainder of its box.
func busyPaintLabelAdvance(snap app.Snapshot, l app.Label) (gfx.Rect, int) {
	closeTo := func(a, b float32) bool { return a-b <= .05 && b-a <= .05 }
	var advance gfx.Rect
	count := 0
	for i, txt := range snap.Texts {
		if txt.Value != l.Value || txt.Layer != l.Layer ||
			!closeTo(txt.Style.Size, l.FontSize) || !closeTo(txt.Style.Weight, l.Weight) ||
			txt.Style.Face != l.Face || txt.Style.Italic != l.Italic || txt.Style.Mono ||
			!closeTo(txt.Bounds.X, l.Bounds.X+l.OriginX) || !closeTo(txt.Bounds.Y, l.Bounds.Y+l.OriginY) ||
			i >= len(snap.TextWidths) || snap.TextWidths[i] <= 0 || snap.TextWidths[i] > txt.Bounds.Width+.05 {
			continue
		}
		count++
		advance = gfx.Rect{X: txt.Bounds.X, Y: txt.Bounds.Y, Width: snap.TextWidths[i], Height: txt.Bounds.Height}
	}
	return advance, count
}

func busyPaintNormalize(s string) string { return strings.Join(strings.Fields(s), " ") }

// This is a render-only proxy for the new startup loadBusy notice. The
// representative error follows the exact source formatting of the stock
// exclusive-lock test path (configstore.readSchema -> storeError, modernc.org/
// sqlite v1.62.0), including the errors.Join newline. No DB lock is acquired,
// no command or Retry action is invoked, no actual user profile is accessed.
func TestBusyNoticeRecoveryGuidancePaint(t *testing.T) {
	diagnostic := fmt.Errorf("config store: read schema: %w",
		errors.Join(configstore.ErrBusy, errors.New("database is locked (5) (SQLITE_BUSY)")))
	for _, tc := range []struct {
		name          string
		language      i18n.Language
		width, height int
		textSize      interfaceTextSize
		keep, release string
	}{
		{"EN_default_1400x900", i18n.English, 1400, 900, interfaceTextSizeDefault,
			"Your hosts and settings have not been changed, and Motty will not save over them while locked.",
			"Retry once the other process releases the file."},
		{"RU_default_1400x900", i18n.Russian, 1400, 900, interfaceTextSizeDefault,
			"Ваши хосты и настройки не изменены, и Motty не перезапишет их, пока блокировка действует.",
			"Повторите попытку после освобождения файла."},
		{"RU_max_820x580", i18n.Russian, 820, 580, interfaceTextSizeMax,
			"Ваши хосты и настройки не изменены, и Motty не перезапишет их, пока блокировка действует.",
			"Повторите попытку после освобождения файла."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := freshOptions(t)
			o.StatePath = filepath.Join(filepath.Dir(o.KnownHostsPath), "config.db")
			// Registered before the state's cleanup but after the temp-dir
			// cleanup. Compare only the disposable fixture's own DB.
			var setupBytes []byte
			t.Cleanup(func() {
				if setupBytes == nil {
					return
				}
				after, err := os.ReadFile(o.StatePath)
				if err != nil || !bytes.Equal(after, setupBytes) {
					t.Errorf("disposable fixture DB altered during shutdown: err=%v", err)
				} else {
					t.Logf("disposable fixture DB unchanged after shutdown (%d bytes, SHA256 %x)", len(after), sha256.Sum256(after))
				}
			})
			dials, clips := 0, 0
			o.Dial = func(sshconn.Config) Connection { dials++; return &fakeConn{} }
			o.SetClipboardText = func(string) error { clips++; return errors.New("unexpected clipboard write") }
			o.ClipboardText = func() (string, error) { clips++; return "", errors.New("unexpected clipboard read") }
			s := newTestState(t, o) // ordinary disposable fixture only
			s.setLanguage(tc.language)
			previous := s.interfaceTextSize
			defer s.setInterfaceTextSize(previous)
			s.setInterfaceTextSize(tc.textSize)
			initialStore := s.persisted.store // no DB/storage mutation is requested by this test
			var err error
			setupBytes, err = os.ReadFile(o.StatePath)
			if err != nil || len(setupBytes) == 0 || initialStore == nil {
				t.Fatalf("disposable fixture setup unavailable: %v", err)
			}
			s.explainStateFile(loadReport{outcome: loadBusy, err: diagnostic})
			if !s.saveBlocked || s.modal != modalStateNotice || !s.stateNotice.busy || s.stateNotice.file != "config.db" ||
				s.stateNotice.busyError != diagnostic.Error() || s.profileRetry != nil {
				t.Fatal("synthetic notice initialization")
			}

			d := modalEventDriverSize(t, s, tc.width, tc.height)
			if err := d.Paint(); err != nil {
				t.Fatal(err)
			}
			snap := d.Snapshot()
			frame := gfx.Rect{Width: float32(snap.Width), Height: float32(snap.Height)}
			m := i18n.For(tc.language)
			wantBody := fmt.Sprintf(m.StateBusyBodyFmt, "config.db", diagnostic.Error())
			if s.stateNotice.body != wantBody || s.language != tc.language || s.interfaceTextSize != tc.textSize {
				t.Fatal("wrong synthetic diagnostic/language/text-size source")
			}
			t.Logf("frame=%dx%d; interface body=%d; diagnostic=%q; catalog body=%q", snap.Width, snap.Height, s.interfaceTextSize, diagnostic.Error(), wantBody)

			var retry, okay gfx.Hit
			retryCount, okayCount := 0, 0
			for _, h := range snap.Hits {
				if h.IsLabel {
					continue
				}
				if h.ID == hitStateNoticeRetry {
					retry = h
					retryCount++
				}
				if h.ID == hitStateNoticeOK {
					okay = h
					okayCount++
				}
			}
			t.Logf("Retry hit: count=%d bounds=%+v layer=%d label=%q role=%v disabled=%t offscreen=%t focusable=%t; OK hit count=%d bounds=%+v label=%q",
				retryCount, retry.Bounds, retry.Layer, retry.Label, retry.Role, retry.Disabled, retry.Offscreen, retry.Focusable, okayCount, okay.Bounds, okay.Label)
			if retryCount != 1 || okayCount != 1 || !busyPaintInside(frame, retry.Bounds) || !busyPaintInside(frame, okay.Bounds) ||
				retry.Label != m.StateBusyRetry || retry.Role != gfx.RoleButton || retry.Disabled || retry.Offscreen || !retry.Focusable ||
				retry.Layer < dialogLayer || okay.Layer < dialogLayer {
				t.Fatal("expected fully in-frame enabled Retry and footer control hits")
			}

			visibleRetryLabel, visibleOkayLabel, accessRetry := false, false, false
			footerTop := min(retry.Bounds.Y, okay.Bounds.Y)
			var bodyLines []app.Label
			for _, l := range snap.Labels {
				// Snapshot.Labels contains actual draw labels, not the pre-clip
				// canvas paragraph or accessibility text. Capture every modal
				// line with layer/rectangle/clip/paint order for review.
				if l.Layer < dialogLayer || l.Value == "" {
					continue
				}
				visible := busyPaintVisible(frame, l)
				t.Logf("draw: layer=%d shapesBefore=%d font=%.2f origin=(%.2f,%.2f) bounds=%+v clipped=%t clip=%+v fully-in-frame-and-clip=%t text=%q",
					l.Layer, l.ShapesBefore, l.FontSize, l.OriginX, l.OriginY, l.Bounds, l.Clipped, l.Clip, visible, l.Value)
				if visible && (l.Value == m.StateBusyRetry || l.Value == m.StateNoticeOK) {
					advance, count := busyPaintLabelAdvance(snap, l)
					hit := retry
					if l.Value == m.StateNoticeOK {
						hit = okay
					}
					fits := count == 1 && advance.Width <= l.Bounds.Width+.75 && busyPaintInside(hit.Bounds, advance) &&
						busyPaintInside(frame, advance) && (!l.Clipped || busyPaintInside(l.Clip, advance))
					t.Logf("footer drawn caption %q: matched canvas advances=%d measured rectangle=%+v hit=%+v fits=%t", l.Value, count, advance, hit.Bounds, fits)
					if l.Value == m.StateBusyRetry && fits {
						visibleRetryLabel = true
					}
					if l.Value == m.StateNoticeOK && fits {
						visibleOkayLabel = true
					}
				}
				// The body is painted above the footer. The header's title
				// may be included as a harmless prefix; it cannot supply
				// either exact recovery sentence or the complete body.
				if visible && l.Bounds.Y+l.Bounds.Height <= footerTop+.05 {
					bodyLines = append(bodyLines, l)
				}
			}
			for _, n := range d.Accessibility() {
				if n.ID != hitStateNoticeRetry {
					continue
				}
				t.Logf("Retry accessibility: label=%q role=%v bounds=%+v focusable=%t disabled=%t focused=%t",
					n.Label, n.Role, n.Bounds, n.Focusable, n.Disabled, n.Focused)
				if n.Label == m.StateBusyRetry && n.Role == gfx.RoleButton && !n.Disabled && n.Focusable && busyPaintInside(frame, n.Bounds) {
					accessRetry = true
				}
			}
			if !visibleRetryLabel || !visibleOkayLabel || !accessRetry {
				t.Fatalf("positive visible footer/accessibility controls: Retry label=%t OK label=%t Retry access=%t", visibleRetryLabel, visibleOkayLabel, accessRetry)
			}

			sort.SliceStable(bodyLines, func(i, j int) bool {
				if bodyLines[i].Bounds.Y == bodyLines[j].Bounds.Y {
					return bodyLines[i].Bounds.X < bodyLines[j].Bounds.X
				}
				return bodyLines[i].Bounds.Y < bodyLines[j].Bounds.Y
			})
			rows := make([]string, len(bodyLines))
			for i, l := range bodyLines {
				rows[i] = l.Value
			}
			drawn := busyPaintNormalize(strings.Join(rows, " "))
			keep := strings.Contains(drawn, busyPaintNormalize(tc.keep))
			release := strings.Contains(drawn, busyPaintNormalize(tc.release))
			full := strings.Contains(drawn, busyPaintNormalize(wantBody))
			t.Logf("actual whole line labels above footer=%q; full body=%t; not-overwritten guidance=%t; release-before-Retry guidance=%t; Retry visible/in-bounds/access=%t",
				rows, full, keep, release, visibleRetryLabel && accessRetry)
			if !s.saveBlocked || !s.stateNotice.busy || s.modal != modalStateNotice || s.stateNotice.busyError != diagnostic.Error() ||
				s.stateNotice.file != "config.db" || s.persisted.store != initialStore || s.profileRetry != nil || dials != 0 || clips != 0 {
				t.Fatal("paint altered synthetic notice/store state or requested a Retry/external action")
			}
			after, err := os.ReadFile(o.StatePath)
			if err != nil || !bytes.Equal(after, setupBytes) {
				t.Errorf("disposable fixture DB altered by paint: err=%v", err)
			} else {
				t.Logf("disposable fixture DB unchanged after paint (%d bytes, SHA256 %x)", len(after), sha256.Sum256(after))
			}
			if !keep || !release {
				t.Errorf("actual recovery guidance incomplete: not-overwritten=%t release-before-Retry=%t", keep, release)
			}
		})
	}
}

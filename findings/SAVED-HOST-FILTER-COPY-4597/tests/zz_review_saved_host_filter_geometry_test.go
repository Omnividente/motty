package workbench

import (
	"fmt"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"testing"
)

// Reports both shape-box and padded-panel limits for the actual painted empty
// label, using the same Canvas.TextWidthStyle oracle as upstream layout tests.
// Strict gate: candidate must not introduce clipping where the original fits
// or increase the overflow for a size that was too narrow already.
func TestReviewSavedHostFilterEmptyGeometry(t *testing.T) {
	for _, tc := range []struct {
		l   i18n.Language
		old string
	}{
		{i18n.English, "No connected sessions"}, {i18n.Russian, "Нет подключённых сеансов"},
		{i18n.Chinese, "没有已连接的会话"}, {i18n.TraditionalChinese, "沒有已連線的工作階段"},
	} {
		t.Run(tc.l.String(), func(t *testing.T) {
			w, o := newWorld(t)
			s := newTestState(t, withSystemLanguages(o, tc.l.String()))
			openHostsPanelForTest(t, s)
			s.Click(hitHostsPanelConnected)
			if !s.hostsPanel.connectedOnly || s.language != tc.l || len(w.configs) != 1 {
				t.Fatal("setup")
			}
			defer s.setInterfaceTextSize(interfaceTextSizeDefault)
			for _, pw := range []float32{hostsPanelMinWidth, hostsPanelDefaultWidth} {
				for _, sz := range []interfaceTextSize{14, 18} {
					s.hostsPanel.width = pw
					s.setInterfaceTextSize(sz)
					t.Run(fmt.Sprintf("panel-%.0f/body-%d", pw, sz), func(t *testing.T) {
						var c gfx.Canvas
						s.Paint(&c, gfx.Size{Width: 1400, Height: 900})
						p := s.hostsPanel.body
						if p.Width != pw {
							t.Fatalf("actual panel width %.2f want %.2f", p.Width, pw)
						}
						want := s.messages.HostsPanel.NoConnected
						found := 0
						for _, v := range c.Texts() {
							if v.Value != want || v.Bounds.Y < p.Y || v.Bounds.Y >= p.Bottom() {
								continue
							}
							found++
							used := c.TextWidthStyle(want, v.Style)
							oldUsed := c.TextWidthStyle(tc.old, v.Style)
							room := p.Width - 32
							effective := min(v.Bounds.Width, p.Right()-v.Bounds.X)
							if v.HasClip {
								effective = min(effective, v.ClipOf.Right()-v.Bounds.X)
							}
							t.Logf("GEOMETRY text=%q size=%.2f need=%.2f oldNeed=%.2f paddedRoom=%.2f actualBox=%.2f effective=%.2f", want, v.Style.Size, used, oldUsed, room, v.Bounds.Width, effective)
							if used > room+0.5 && used > oldUsed+0.5 {
								t.Errorf("narrow copy worsens width: current %.2f prior %.2f available %.2f", used, oldUsed, room)
							}
							if used <= room+0.5 && used > effective+1 {
								t.Errorf("glyphs clipped despite sufficient padded room: %.2f vs %.2f", used, effective)
							}
						}
						if found != 1 || len(w.configs) != 1 {
							t.Fatalf("visible complete unique text=%d setup fake dials=%d", found, len(w.configs))
						}
					})
				}
			}
		})
	}
}

package workbench

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Read only the painted search results, not the echoed search-box text or
// private index cache. All profiles/records in this scenario are local fixtures.
func TestRetentionSearchIndependentS3(t *testing.T) {
	var calls atomic.Int32
	reject := func(context.Context, string, string) (net.Conn, error) {
		calls.Add(1)
		return nil, fmt.Errorf("offline fixture")
	}
	old := http.DefaultTransport
	transport := &http.Transport{DialContext: reject, DialTLSContext: reject}
	http.DefaultTransport = transport
	t.Cleanup(func() {
		http.DefaultTransport = old
		transport.CloseIdleConnections()
		if n := calls.Load(); n != 0 {
			t.Errorf("unexpected HTTP transport dials: %d", n)
		}
	})
	for _, lang := range []i18n.Language{i18n.Russian, i18n.English} {
		t.Run(lang.String(), func(t *testing.T) {
			w, o := newWorld(t)
			o.Group = NewGroup()
			a := newTestState(t, o)
			s3 := syncState{kind: syncS3, s3: s3Settings{endpoint: "https://fixture.invalid", bucket: "fixture"}, id: "fixture-s3", revision: 1, manual: true}
			a.sync = s3
			a.chooseLanguage(lang)
			if err := a.saveWithResult(); err != nil {
				t.Fatal(err)
			}
			b := newTestState(t, o)
			a.Click(hitSettings)
			b.Click(hitSettings)
			b.selectSettingsCategory(settingsBackup)
			b.selectSettingsTab(settingsTabBackupSync)
			q := a.messages.Tools.SyncKeep
			typeInto(a, hitSettingsSearch, q)
			z := gfx.Size{Width: 1400, Height: 900}
			paints := func() (bool, bool) {
				var c gfx.Canvas
				a.Paint(&c, z)
				menu := false
				for _, h := range c.Hits() {
					if h.ID.Scope() == hitSettingsResultList && h.Label == q && !h.Offscreen && !h.IsLabel && h.Bounds.Width > 0 && h.Bounds.Height > 0 && rectContains(gfx.Rect{Width: z.Width, Height: z.Height}, h.Bounds) {
						labelPainted := false
						for _, x := range c.Texts() {
							if rectContains(h.Bounds, x.Bounds) && (!x.HasClip || rectContains(x.ClipOf, x.Bounds)) && strings.HasPrefix(x.Value, string([]rune(q)[:5])) {
								labelPainted = true
							}
						}
						if !labelPainted {
							t.Fatal("menu hit has no matching title text inside it")
						}
						menu = true
					}
				}
				var page gfx.Canvas
				b.Paint(&page, gfx.Size{Width: 1400, Height: 3000})
				_, row := hitByID(&page, hitSyncKeepValue)
				if a.settings.search.String() != q {
					t.Fatal("query changed")
				}
				return menu, row
			}
			expect := func(stage string, want bool) {
				t.Helper()
				menu, row := paints()
				t.Logf("stage=%s expected=%t menu=%t row=%t", stage, want, menu, row)
				if row != want || menu != want {
					t.Errorf("stage=%s expected=%t menu=%t row=%t", stage, want, menu, row)
				}
			}
			expect("S3", true)
			var controls gfx.Canvas
			b.Paint(&controls, gfx.Size{Width: 1400, Height: 3000})
			if h, ok := hitByID(&controls, hitSyncStop); !ok || h.Offscreen {
				t.Fatal("stop not offered")
			}
			b.Click(hitSyncStop)
			if a.sync.configured() || b.sync.configured() || len(b.syncInactive) != 1 || b.syncInactive[0].id != s3.id {
				t.Fatal("stop did not preserve the inactive S3 profile")
			}
			expect("clicked-stop", false)
			// Only the local save portion of a service change. Do not activate/test
			// either service, since activation would contact it.
			gist := syncState{kind: syncGist, id: "fixture-gist", manual: true, revision: 1}
			if err := b.commitSyncTargets(gist, b.syncInactive, nil); err != nil {
				t.Fatal(err)
			}
			if !a.sync.configured() || a.sync.kind != syncGist {
				t.Fatal("Gist not delivered")
			}
			expect("configured-gist", false)
			a.clearSettingsSearch()
			typeInto(a, hitSettingsSearch, q)
			expect("fresh-gist-control", false)
			if err := b.commitSyncTargets(s3, []syncState{gist}, nil); err != nil {
				t.Fatal(err)
			}
			if !a.sync.configured() || a.sync.kind != syncS3 {
				t.Fatal("S3 not delivered")
			}
			expect("configured-gist-to-S3", true)
			a.clearSettingsSearch()
			typeInto(a, hitSettingsSearch, q)
			expect("fresh-S3-control", true)
			if !a.sync.manual || !b.sync.manual || a.sync.working || b.sync.working || a.sync.timer != nil || b.sync.timer != nil || len(w.configs) != 0 || a.syncKeepCount() != 10 || b.syncKeepCount() != 10 {
				t.Fatal("unexpected sync state, dial or changed old-copy count")
			}
			t.Logf("controls count=10 active=S3 inactive=Gist manual=true HTTP-dials=%d fake-SSH-dials=%d", calls.Load(), len(w.configs))
		})
	}
}

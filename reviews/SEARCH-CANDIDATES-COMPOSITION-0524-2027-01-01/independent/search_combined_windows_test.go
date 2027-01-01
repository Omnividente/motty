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

// Five untouched live queries share one local profile and receive changes from
// a sixth window. This checks both warmed search behaviors on the same updates.
// Only local state commits are used; a provider is never contacted.
func TestCombinedSearchReaderWindows(t *testing.T) {
	var dials atomic.Int32
	reject := func(context.Context, string, string) (net.Conn, error) {
		dials.Add(1)
		return nil, fmt.Errorf("offline fixture")
	}
	orig := http.DefaultTransport
	tr := &http.Transport{DialContext: reject, DialTLSContext: reject}
	http.DefaultTransport = tr
	t.Cleanup(func() {
		http.DefaultTransport = orig
		tr.CloseIdleConnections()
		if dials.Load() != 0 {
			t.Errorf("unexpected HTTP dials: %d", dials.Load())
		}
	})
	for _, lang := range []i18n.Language{i18n.Russian, i18n.English, i18n.Chinese, i18n.TraditionalChinese} {
		t.Run(lang.String(), func(t *testing.T) {
			w, o := newWorld(t)
			o.Group = NewGroup()
			off := lang == i18n.Russian || lang == i18n.TraditionalChinese
			if err := saveState(o.StatePath, savedState{TerminalWordWrapOff: off, TerminalScrollbarSize: "thin", SyncKeepVersions: 17}); err != nil {
				t.Fatal(err)
			}
			b := newTestState(t, o)
			dav := syncState{kind: syncWebDAV, id: "local-dav", revision: 1, manual: true, url: "https://dav.invalid/item"}
			s3 := syncState{kind: syncS3, id: "local-s3", revision: 2, manual: true, s3: s3Settings{endpoint: "https://s3.invalid", bucket: "example"}}
			gist := syncState{kind: syncGist, id: "local-gist", revision: 3, manual: true}
			b.sync = dav
			b.chooseLanguage(lang)
			if err := b.saveWithResult(); err != nil {
				t.Fatal(err)
			}
			b.Click(hitSettings)
			b.selectSettingsCategory(settingsBackup)
			b.selectSettingsTab(settingsTabBackupSync)
			qs := []string{b.messages.Tools.SyncKeep, "горизонтальная прокрутка", "Shift колесо", "Shift+колесо", b.messages.SettingsTerminalScrollbarSize}
			as := make([]*State, len(qs))
			z := gfx.Size{Width: 1136, Height: 728}
			for i, q := range qs {
				a := newTestState(t, o)
				as[i] = a
				a.Click(hitSettings)
				var c gfx.Canvas
				a.Paint(&c, z)
				typeInto(a, hitSettingsSearch, q)
			}
			for step, stage := range []string{"initial-webdav", "to-s3", "stop", "to-gist", "to-webdav", "return-s3"} {
				var err error
				switch step {
				case 1:
					err = b.commitSyncTargets(s3, []syncState{dav}, nil)
				case 2:
					var c gfx.Canvas
					b.Paint(&c, gfx.Size{Width: 1400, Height: 3000})
					h, ok := hitByID(&c, hitSyncStop)
					if !ok || h.Offscreen {
						t.Fatal("no stop control")
					}
					b.Click(hitSyncStop)
				case 3:
					err = b.commitSyncTargets(gist, []syncState{s3, dav}, nil)
				case 4:
					err = b.commitSyncTargets(dav, []syncState{gist, s3}, nil)
				case 5:
					err = b.commitSyncTargets(s3, []syncState{gist, dav}, nil)
				}
				if err != nil {
					t.Fatal(err)
				}
				wantKeep := step != 2 && step != 3
				var back gfx.Canvas
				b.Paint(&back, gfx.Size{Width: 1400, Height: 3000})
				_, visible := hitByID(&back, hitSyncKeepValue)
				if visible != wantKeep {
					t.Fatalf("%s actual retention row=%t", stage, visible)
				}
				counts := [5]int{}
				for i, a := range as {
					if a.settings.search.String() != qs[i] || a.language != lang || a.sync.configured() != b.sync.configured() || a.sync.id != b.sync.id {
						t.Fatalf("%s reader %d lost query or profile", stage, i)
					}
					var c gfx.Canvas
					a.Paint(&c, z)
					want := false
					label := ""
					switch i {
					case 0:
						want = wantKeep
						label = b.messages.Tools.SyncKeep
					case 4:
						want = true
						label = b.messages.SettingsTerminalScrollbarSize
					default:
						want = lang == i18n.Russian
						label = b.messages.Tools.MenuWordWrap
					}
					var n int
					for _, h := range c.Hits() {
						if h.ID.Scope() == hitSettingsResultList && !h.IsLabel && !h.Offscreen && h.Label == label && h.Bounds.Height > 0 {
							// The visible hit must contain a title fragment, not just an accessibility label.
							paint := false
							for _, txt := range c.Texts() {
								fragment := strings.TrimSuffix(strings.TrimSuffix(txt.Value, "…"), "...")
								if len([]rune(fragment)) >= 2 && strings.HasPrefix(label, fragment) && rectContains(h.Bounds, txt.Bounds) && (!txt.HasClip || rectContains(txt.ClipOf, txt.Bounds)) {
									if i == 0 && step == 0 {
										t.Logf("title language=%s actual=%q full=%q", lang, txt.Value, label)
									}
									paint = true
									break
								}
							}
							if !paint {
								t.Fatalf("%s reader %d no visible title in matching result", stage, i)
							}
							n++
						}
					}
					counts[i] = n
					if (n == 1) != want || n > 1 {
						t.Fatalf("%s reader %d painted=%d expected=%t", stage, i, n, want)
					}
					if a.syncKeepCount() != 17 || a.terminalWordWrapOff != off || a.terminalScrollbarSize != scrollbarThin || len(a.sessions) != 0 || len(w.configs) != 0 || a.sync.working || a.sync.timer != nil {
						t.Fatalf("%s reader %d unintended changes", stage, i)
					}
				}
				disk, _, e := loadState(o.StatePath)
				if e != nil || disk.SyncKeepVersions != 17 || disk.TerminalWordWrapOff != off || disk.TerminalScrollbarSize != "thin" || dials.Load() != 0 {
					t.Fatal("persistent setting or transport changed unexpectedly")
				}
				t.Logf("stage=%s language=%s current=%t rows=%v five-queries-unchanged=true saved=17/%t/thin HTTP=%d fake-SSH=%d", stage, lang, visible, counts, off, dials.Load(), len(w.configs))
			}
			for i, a := range as {
				expect := i == 0 || i == 4 || lang == i18n.Russian
				a.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: hitSettingsSearch})
				var c gfx.Canvas
				for range 4 {
					c.Reset()
					a.Paint(&c, z)
				}
				if expect {
					if a.settings.search.String() != "" {
						t.Fatal("Enter did not navigate")
					}
					switch i {
					case 0:
						h, ok := hitByID(&c, hitSyncKeepValue)
						if !ok || h.Offscreen || a.settingsCategory != settingsBackup || a.settings.locate != b.messages.Tools.SyncKeep {
							t.Fatal("retention not reached")
						}
					case 4:
						if a.settingsCategory != settingsTerminal || a.settings.locate != b.messages.SettingsTerminalScrollbarSize || !settingsTexts(&c)[b.messages.SettingsTerminalScrollbarSize] {
							t.Fatal("width not reached")
						}
					default:
						h, ok := hitByID(&c, hitSettingsWordWrap)
						if !ok || h.Offscreen || a.settingsCategory != settingsTerminal || a.settings.locate != b.messages.Tools.MenuWordWrap {
							t.Fatal("wrap not reached")
						}
					}
				} else if a.settings.search.String() != qs[i] || a.settings.locate != "" {
					t.Fatal("foreign alias navigated")
				}
			}
			disk, _, err := loadState(o.StatePath)
			if err != nil || disk.SyncKeepVersions != 17 || disk.TerminalWordWrapOff != off || disk.TerminalScrollbarSize != "thin" || len(w.configs) != 0 || dials.Load() != 0 {
				t.Fatal("Enter unexpectedly saved or dialed")
			}
			t.Logf("enter language=%s retention=true width=true wrap=%t persisted=17/%t/thin HTTP=%d fake-SSH=%d", lang, lang == i18n.Russian, off, dials.Load(), len(w.configs))
		})
	}
}

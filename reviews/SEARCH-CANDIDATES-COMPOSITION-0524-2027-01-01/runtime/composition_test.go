package workbench

import (
	"fmt"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Active search text is not touched while a second window commits ordinary,
// inert local target changes. This test never uploads/restores/removes data.
func TestCompositionWrapQueryWhileBackupChanges(t *testing.T) {
	keepNoHTTP(t)
	for _, l := range []i18n.Language{i18n.Russian, i18n.English} {
		for i, query := range []string{"горизонтальная прокрутка", "Shift колесо", "Shift+колесо"} {
			t.Run(fmt.Sprintf("%s/%d", l, i), func(t *testing.T) {
				w, o := newWorld(t)
				o.Group = NewGroup()
				a := newTestState(t, o)
				dav, s3 := keepTarget(syncWebDAV), keepTarget(syncS3)
				dav.id = "fixture-dav"
				s3.id = "fixture-s3"
				a.sync = dav
				a.chooseLanguage(l)
				a.terminalWordWrapOff = i%2 == 1
				a.terminalScrollbarSize = scrollbarThin
				if err := a.saveWithResult(); err != nil {
					t.Fatal(err)
				}
				b := newTestState(t, o)
				a.Click(hitSettings)
				b.Click(hitSettings)
				b.selectSettingsCategory(settingsBackup)
				b.selectSettingsTab(settingsTabBackupSync)
				z := gfx.Size{Width: 1400, Height: 900}
				typeInto(a, hitSettingsSearch, query)
				stage := func(label string, wantKeep bool) {
					t.Helper()
					c := keepPaint(a, z)
					if a.settings.search.String() != query {
						t.Fatal("query overwritten")
					}
					wantMatch := l == i18n.Russian
					if a.settings.count != map[bool]int{true: 1, false: 0}[wantMatch] {
						t.Fatalf("%s result count %d", label, a.settings.count)
					}
					if wantMatch {
						e := a.settings.results[0]
						hit, ok := hitByID(c, hitSettingsResultList.At(0))
						if !ok || hit.Offscreen || hit.Label != a.messages.Tools.MenuWordWrap || e.category != settingsTerminal || e.tab != settingsTabTerminalDisplay || e.anchor != a.messages.Tools.MenuWordWrap {
							t.Fatalf("%s wrong first visible result", label)
						}
					}
					p := keepPaint(b, gfx.Size{Width: 1400, Height: 3000})
					_, row := hitByID(p, hitSyncKeepValue)
					if row != wantKeep || a.sync.configured() != wantKeep {
						t.Fatalf("%s backup row/config=%t/%t", label, row, a.sync.configured())
					}
					t.Logf("stage=%s locale=%s query=%q search_count=%d first_wrap=%t backup_row=%t", label, l, query, a.settings.count, wantMatch, row)
				}
				stage("WebDAV", true)
				if err := b.commitSyncTargets(s3, []syncState{dav}, nil); err != nil {
					t.Fatal(err)
				}
				if a.sync.kind != syncS3 {
					t.Fatal("S3 not delivered")
				}
				stage("S3", true)
				b.Click(hitSyncStop)
				stage("clicked-stop", false)
				if err := b.commitSyncTargets(dav, []syncState{s3}, nil); err != nil {
					t.Fatal(err)
				}
				stage("back-WebDAV", true)
				if l == i18n.Russian {
					if !a.Key(gfx.KeyEvent{Key: gfx.KeyEnter, Target: hitSettingsSearch}).Handled {
						t.Fatal("Enter ignored")
					}
					var c *gfx.Canvas
					for range 3 {
						c = keepPaint(a, z)
					}
					h, ok := hitByID(c, hitSettingsWordWrap)
					if !ok || h.Offscreen || h.Checked == a.terminalWordWrapOff || a.settingsCategory != settingsTerminal || a.settingsSubTab() != settingsTabTerminalDisplay || a.settings.locate != a.messages.Tools.MenuWordWrap {
						t.Fatal("Enter didn't reveal the same wrap toggle")
					}
				}
				p, _, err := loadState(o.StatePath)
				if err != nil || p.Sync == nil || p.Sync.ID != dav.id || p.TerminalScrollbarSize != "thin" || p.TerminalWordWrapOff != (i%2 == 1) || a.syncKeepCount() != 10 || b.syncKeepCount() != 10 || a.sync.working || b.sync.working || a.sync.timer != nil || b.sync.timer != nil || len(w.configs) != 0 || len(a.sessions) != 0 || len(b.sessions) != 0 {
					t.Fatal("isolated profile or session guard failed")
				}
				t.Logf("guard locale=%s query=%q wrap_off=%t scrollbar=thin count=10 final=WebDAV sessions=0 fake_dials=0", l, query, p.TerminalWordWrapOff)
			})
		}
	}
}

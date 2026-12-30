package workbench

import (
	"github.com/vivaui/viva/gfx"
	"golang.org/x/crypto/ssh"
	"io"
	"motty/internal/i18n"
	"motty/internal/sshconn"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSFTPItemsLocaleObservation(t *testing.T) {
	for _, mode := range []string{"embedded-list", "embedded-selected"} {
		t.Run(mode, func(t *testing.T) {
			// Isolated local home; never operate on the user's actual files/profile.
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			world := newAgentWorld(t)
			file := filepath.Join(world.server.root, "only.txt")
			if err := os.WriteFile(file, []byte("synthetic\n"), 0600); err != nil {
				t.Fatal(err)
			}
			// Accept an inert terminal shell; execute no host commands.
			world.server.shellHandler = func(ch ssh.Channel) { _, _ = io.WriteString(ch, "\x1b[0m"); _, _ = io.Copy(io.Discard, ch) }
			saveAgentState(t, world, false)
			opt := testOptions(t)
			opt.KnownHostsPath = world.options.KnownHostsPath
			opt.StatePath = world.options.StatePath
			opt.Keystore = world.keys
			opt.Group = NewGroup()
			opt.Invalidate = func() {}
			opt.Dial = nil // use the actual production connection
			opt.WindowID = 1
			owner := newTestState(t, opt)
			opt.WindowID = 2
			other := newTestState(t, opt)
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			if owner.language != i18n.English || other.language != i18n.English || len(owner.hosts) != 1 {
				t.Fatal("unexpected initial configuration")
			}
			// Open the saved loopback host through the production double-click route.
			openHost(owner)
			waitUntil(t, owner, "loopback shell", func() bool {
				s, ok := owner.sessionByIDPointer(owner.activeSessionID)
				return ok && s.phase == sshconn.PhaseConnected && s.term != nil && s.term.shell != nil && !owner.showsProgress(s) && owner.activeSection == sectionTerminal && owner.modal == modalNone
			})
			s, _ := owner.sessionByIDPointer(owner.activeSessionID)
			drv := modalEventDriverSize(t, owner, 1400, 900)
			must(drv.Paint())
			if owner.filesPanelShown() {
				t.Fatal("unexpected initially open Files panel")
			}
			// Press the actual enabled Files action after the terminal takes over from the connection-progress page.
			h := hitOf(t, drv, hitSFTPOpen)
			t.Logf("Files action label=%q disabled=%t section=%d connected=%t hasServer=%t", h.Label, h.Disabled, owner.activeSection, s.phase == sshconn.PhaseConnected, s.hasServer())
			if h.Disabled {
				t.Fatal("disabled Files control")
			}
			clickPaintedHit(t, drv, hitSFTPOpen)
			if !owner.filesPanelShown() {
				t.Fatal("Files action dispatch did not open panel")
			}
			s, _ = owner.sessionByIDPointer(owner.activeSessionID)
			waitSFTP(t, owner, s, func(v *sftpView) bool { return !v.busy && len(v.rows) == 1 })
			v := s.files
			if v.path != world.server.root || v.rows[0].entry.Name != "only.txt" || v.local || v.approximate {
				t.Fatalf("unexpected remote listing %q: %v", v.path, v.rows)
			}
			must(drv.Paint())
			if mode == "embedded-selected" {
				clickPaintedHit(t, drv, sftpListRowID(t, &v.sftpFolder, 0))
				must(drv.Paint())
				if selectedSFTPCount(v) != 1 {
					t.Fatal("row was not selected")
				}
			}
			refresh := hitSFTPRefresh
			if mode == "workspace" {
				if h := hitOf(t, drv, hitSFTPDetachPanel); h.Disabled {
					t.Fatal("disabled file manager control")
				}
				clickPaintedHit(t, drv, hitSFTPDetachPanel)
				must(drv.Paint())
				w := owner.sftpWorkspace
				if w == nil {
					t.Fatal("file manager not open")
				}
				waitUntil(t, owner, "workspace one file", func() bool {
					tab := w.visibleTabOn(1)
					if tab == nil || !tab.ready() || tab.view.busy || len(tab.view.rows) != 1 {
						return false
					}
					v = tab.view
					return v.rows[0].entry.Name == "only.txt"
				})
				if v.detached != w || owner.activeSection != sectionSFTP {
					t.Fatal("not docked dual-pane workspace")
				}
				refresh = sftpWindowRefresh[1]
				must(drv.Paint())
			}
			readCount := func(phase string) {
				t.Helper()
				must(drv.Paint())
				// Paint the same live production State afresh, to distinguish a
				// cached Driver snapshot from what the window actually declares.
				var canvas gfx.Canvas
				owner.Paint(&canvas, gfx.Size{Width: 1400, Height: 900})
				var labels, headers []string
				fileSeen := false
				wantHeader := "Name"
				if owner.language == i18n.Russian {
					wantHeader = "Имя"
				}
				for _, txt := range canvas.Texts() {
					if txt.Value == "1 items" || txt.Value == "Элементов: 1" || strings.HasPrefix(txt.Value, "1 items ·") || strings.HasPrefix(txt.Value, "Элементов: 1 ·") {
						labels = append(labels, txt.Value)
					}
					if txt.Value == wantHeader || strings.HasPrefix(txt.Value, wantHeader+" ") {
						headers = append(headers, txt.Value)
					}
					if txt.Value == "only.txt" {
						fileSeen = true
					}
				}
				var snap []string
				for _, txt := range drv.Snapshot().Texts {
					if txt.Value == "1 items" || txt.Value == "Элементов: 1" || strings.HasPrefix(txt.Value, "1 items ·") || strings.HasPrefix(txt.Value, "Элементов: 1 ·") {
						snap = append(snap, txt.Value)
					}
				}
				if len(labels) != 1 || len(headers) == 0 || !fileSeen || (mode == "workspace" && owner.activeSection != sectionSFTP) || (mode != "workspace" && owner.activeSection != sectionTerminal) {
					t.Fatalf("%s ambiguous/missing fresh count %q header %q fileSeen=%t activeSection=%d modal=%d format=%q driver count=%q", phase, labels, headers, fileSeen, owner.activeSection, owner.modal, owner.messages.SFTPItemsFmt, snap)
				}
				expectedCount := "1 items"
				if owner.language == i18n.Russian {
					expectedCount = "Элементов: 1"
				}
				if len(snap) != 1 || labels[0] != expectedCount || snap[0] != expectedCount {
					t.Fatalf("%s incorrect in-view count: paint=%v snapshot=%v want=%q", phase, labels, snap, expectedCount)
				}
				if phase == "immediate" {
					wantSel := 0
					if mode == "embedded-selected" {
						wantSel = 1
					}
					if selectedSFTPCount(v) != wantSel {
						t.Fatal("language change disturbed selection")
					}
				}
				if len(v.rows) != 1 || v.rows[0].entry.Name != "only.txt" || v.errorText != "" {
					t.Fatal("remote list changed")
				}
				t.Logf("%s language=%s fresh-text=%q driver-text=%q column=%q entries=%d selected=%d listID=%d navigationID=%d format=%q", phase, owner.language, labels[0], snap, headers[0], len(v.rows), selectedSFTPCount(v), v.acceptedListID, v.navigationID, owner.messages.SFTPItemsFmt)
			}
			readCount("before")
			accepted, navigate := v.acceptedListID, v.navigationID
			conns, _ := world.server.counts()
			other.Click(hitSettings)
			clickSettingsChoice(t, other, other.settingsLanguageLabel(i18n.Russian))
			if owner.language != i18n.Russian || other.language != i18n.Russian {
				t.Fatalf("cross-window setting reload failed owner=%s other=%s; group=%d", owner.language, other.language, len(opt.Group.members))
			}
			readCount("immediate")
			if v.acceptedListID != accepted || v.navigationID != navigate {
				t.Fatal("language change triggered a new listing")
			}
			// Refresh on the actual toolbar when it fits, otherwise through its
			// normal More overflow menu. Opening More does not change selection.
			must(drv.Paint())
			visible := false
			for _, h := range drv.Snapshot().Hits {
				if h.ID == refresh && !h.Disabled && !h.IsLabel && h.Bounds.Width > 0 {
					visible = true
				}
			}
			if visible {
				clickPaintedHit(t, drv, refresh)
				t.Log("refresh via painted toolbar")
			} else {
				more := hitSFTPHeaderMore
				if mode == "workspace" {
					more = sftpWindowMore[1]
				}
				clickPaintedHit(t, drv, more)
				must(drv.Paint())
				row := sidebarMenuRow(t, drv, owner.messages.SFTPRefresh)
				if row.Disabled {
					t.Fatal("disabled refresh menu item")
				}
				clickSidebarHit(t, drv, row)
				t.Logf("refresh via painted More item %q", owner.messages.SFTPRefresh)
			}
			waitUntil(t, owner, "fresh listing", func() bool {
				return !v.busy && len(v.prefetching) == 0 && v.navigationID > navigate && v.acceptedListID > accepted && len(v.rows) == 1
			})
			readCount("refreshed")
			after, _ := world.server.counts()
			t.Logf("real loopback SSH connections before/after language and refresh: %d/%d", conns, after)
			data, err := os.ReadFile(file)
			must(err)
			files, err := os.ReadDir(world.server.root)
			must(err)
			if string(data) != "synthetic\n" || len(files) != 1 || files[0].Name() != "only.txt" {
				t.Fatal("server fixture mutated")
			}
			t.Log("server temp root unchanged; no filesystem writes or ACL actions requested")
		})
	}
}

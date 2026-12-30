package workbench

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
	"golang.org/x/crypto/ssh"
	"motty/internal/i18n"
	"motty/internal/sshconn"
)

// Independent observation of the composed status scope excluded by #4439.
// All files and the SSH server are synthetic and local to this test.
func TestEmbeddedSFTPComposedStatusLocaleObservation(t *testing.T) {
	for _, recursive := range []bool{false, true} {
		name := "filter"
		if recursive {
			name = "recursive-search"
		}
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			world := newAgentWorld(t)
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			root := world.server.root
			must(os.Mkdir(filepath.Join(root, "nested"), 0700))
			files := []string{"keep-alpha.txt", "other.txt", "nested/keep-beta.txt", "nested/other.log"}
			for _, name := range files {
				must(os.WriteFile(filepath.Join(root, name), []byte("synthetic\n"), 0600))
			}
			world.server.shellHandler = func(ch ssh.Channel) {
				_, _ = io.WriteString(ch, "\x1b[0m")
				_, _ = io.Copy(io.Discard, ch)
			}
			saveAgentState(t, world, false)
			opt := testOptions(t)
			opt.KnownHostsPath = world.options.KnownHostsPath
			opt.StatePath = world.options.StatePath
			opt.Keystore = world.keys
			opt.Group = NewGroup()
			opt.Invalidate = func() {}
			opt.Dial = nil
			opt.WindowID = 1
			owner := newTestState(t, opt)
			opt.WindowID = 2
			other := newTestState(t, opt)
			if owner.language != i18n.English || other.language != i18n.English || len(owner.hosts) != 1 {
				t.Fatal("unexpected initial configuration")
			}
			openHost(owner)
			waitUntil(t, owner, "loopback shell", func() bool {
				s, ok := owner.sessionByIDPointer(owner.activeSessionID)
				return ok && s.phase == sshconn.PhaseConnected && s.term != nil && s.term.shell != nil && !owner.showsProgress(s) && owner.activeSection == sectionTerminal && owner.modal == modalNone
			})
			s, _ := owner.sessionByIDPointer(owner.activeSessionID)
			drv := modalEventDriverSize(t, owner, 1400, 900)
			must(drv.Paint())
			if owner.filesPanelShown() || hitOf(t, drv, hitSFTPOpen).Disabled {
				t.Fatal("unexpected initially open or disabled Files action")
			}
			clickPaintedHit(t, drv, hitSFTPOpen)
			s, _ = owner.sessionByIDPointer(owner.activeSessionID)
			waitSFTP(t, owner, s, func(v *sftpView) bool { return !v.busy && len(v.rows) == 3 })
			v := s.files
			folder := &v.sftpFolder
			if v.path != root || v.local || v.approximate || v.detached != nil {
				t.Fatal("not embedded standard remote SFTP")
			}
			must(drv.Paint())

			// Actual painted More > Filter action, as in the one-file probe.
			clickPaintedHit(t, drv, hitSFTPHeaderMore)
			must(drv.Paint())
			filterMenu := sidebarMenuRow(t, drv, owner.messages.Tools.FilesFilterLabel)
			if filterMenu.Disabled {
				t.Fatal("disabled Filter item")
			}
			clickSidebarHit(t, drv, filterMenu)
			must(drv.Paint())
			if !folder.filterOpen {
				t.Fatal("filter was not opened")
			}
			if recursive {
				if h := hitOf(t, drv, hitSFTPSearchToggle); h.Disabled {
					t.Fatal("disabled Include subfolders control")
				}
				clickPaintedHit(t, drv, hitSFTPSearchToggle)
				must(drv.Paint())
				if !folder.deep {
					t.Fatal("recursive search not enabled")
				}
			}
			// Stock text-event helper dispatches the same production sftpFilterText
			// input handler used by supported text input, rather than editing
			// result lists or preformatted status directly.
			const query = "keep-"
			replaceSFTPFilter(t, owner, s, false, query)

			wantNames := []string{"keep-alpha.txt"}
			if recursive {
				wantNames = append(wantNames, "keep-beta.txt")
			}
			checkResults := func() {
				t.Helper()
				if folder.filterInputEditor().String() != query || folder.filterError != "" || v.errorText != "" || v.path != root || owner.activeSection != sectionTerminal || len(folder.allRows) != 3 {
					t.Fatal("unexpected embedded filter context")
				}
				if recursive {
					sr := folder.search
					if sr == nil || !folder.searching() || sr.running || sr.failure != "" || sr.summary.RootErr != nil || sr.summary.Truncated || sr.summary.Failed != 0 || sr.matched != 2 || len(sr.items) != 5 || len(sr.rows) != 2 {
						t.Fatalf("unexpected completed search state (match/read/result): %v", folder.searching())
					}
					nestedSeen := false
					for _, item := range sr.items {
						if item.name == "keep-beta.txt" && item.dir == "nested" {
							nestedSeen = true
						}
					}
					if !nestedSeen {
						t.Fatal("nested match not read from nested directory")
					}
				} else if folder.searching() || len(folder.rows) != 1 || sftpVisibleRowCount(folder) != 3 {
					t.Fatal("unexpected direct filter count")
				}
				got := rowNames(folder.shownRows())
				sort.Strings(got)
				if !reflect.DeepEqual(got, wantNames) {
					t.Fatalf("shown names %v, want %v", got, wantNames)
				}
			}
			waitReady := func() {
				waitUntil(t, owner, "settled composed count", func() bool {
					if v.busy || len(v.prefetching) != 0 {
						return false
					}
					if recursive {
						return folder.search != nil && !folder.search.running
					}
					return true
				})
				checkResults()
			}
			waitReady()

			en, ru := i18n.For(i18n.English), i18n.For(i18n.Russian)
			english, russian := fmt.Sprintf(en.Tools.FilesFilterCountFmt, 1, 3), fmt.Sprintf(ru.Tools.FilesFilterCountFmt, 1, 3)
			if recursive {
				english, russian = fmt.Sprintf(en.Tools.FilesSearchDoneFmt, 2, 5), fmt.Sprintf(ru.Tools.FilesSearchDoneFmt, 2, 5)
			}
			if english == russian {
				t.Fatal("catalog controls unexpectedly identical")
			}
			readRendered := func(phase, expectedActual, expectedCurrent string) {
				t.Helper()
				must(drv.Paint())
				var canvas gfx.Canvas
				owner.Paint(&canvas, gfx.Size{Width: 1400, Height: 900})
				var actual, snapshot []string
				header := ""
				wantHeader := "Name"
				if owner.language == i18n.Russian {
					wantHeader = "Имя"
				}
				relevant := func(value string) bool {
					return value == english || value == russian || value == fmt.Sprintf(en.SFTPItemsFmt, 3) || value == fmt.Sprintf(ru.SFTPItemsFmt, 3)
				}
				for _, txt := range canvas.Texts() {
					if relevant(txt.Value) {
						actual = append(actual, txt.Value)
					}
					if txt.Value == wantHeader || strings.HasPrefix(txt.Value, wantHeader+" ") {
						header = txt.Value
					}
				}
				for _, txt := range drv.Snapshot().Texts {
					if relevant(txt.Value) {
						snapshot = append(snapshot, txt.Value)
					}
				}
				h, ok := hitByID(&canvas, contextID(hitSFTPFilterMatchCase))
				if !ok || h.Label != owner.messages.Tools.FilesFilterMatchCase {
					t.Fatalf("%s fresh locale Match case control not confirmed: %+v", phase, h)
				}
				// Recursive results intentionally omit the ordinary Name column
				// (declare SFTP panel branches on !searching). Verify a second
				// present and localized search control instead; after clear the
				// ordinary Name column is required again.
				searchControl := ""
				if folder.searching() {
					subfolders, found := hitByID(&canvas, contextID(hitSFTPSearchToggle))
					if !found || subfolders.Disabled || subfolders.Label != owner.messages.Tools.FilesSearchSubfolders {
						t.Fatalf("%s fresh locale Include subfolders control not confirmed: %+v", phase, subfolders)
					}
					searchControl = subfolders.Label
				} else if header == "" {
					t.Fatalf("%s ordinary fresh locale Name header not confirmed", phase)
				}
				if len(actual) != 1 || actual[0] != expectedActual || len(snapshot) != 1 || snapshot[0] != expectedActual {
					t.Fatalf("%s unexpected fresh/driver status %v/%v, expected %q (current catalog %q)", phase, actual, snapshot, expectedActual, expectedCurrent)
				}
				t.Logf("%s language=%s actual=%q current-catalog=%q driver=%q header=%q control=%q search-control=%q query=%q shown=%d listID=%d navigationID=%d", phase, owner.language, actual[0], expectedCurrent, snapshot[0], header, h.Label, searchControl, folder.filterInputEditor().String(), len(folder.shownRows()), v.acceptedListID, v.navigationID)
			}
			readRendered("initial-English-control", english, english)
			accepted, navigate := v.acceptedListID, v.navigationID
			search := folder.search
			connections, _ := world.server.counts()
			switchLanguage := func(lang i18n.Language) {
				t.Helper()
				if other.activeSection != sectionSettings {
					other.Click(hitSettings)
				}
				clickSettingsChoice(t, other, other.settingsLanguageLabel(lang))
				if owner.language != lang || other.language != lang || owner.activeSection != sectionTerminal {
					t.Fatal("cross-window Settings Choice did not preserve embedded terminal")
				}
			}
			switchLanguage(i18n.Russian)
			checkResults()
			readRendered("immediate-Russian-observation", english, russian)
			if v.acceptedListID != accepted || v.navigationID != navigate || folder.search != search {
				t.Fatal("language change reloaded listing/search")
			}
			after, _ := world.server.counts()
			if after != connections {
				t.Fatal("language change added SSH connection")
			}

			// Real explicit refresh via painted toolbar, or More overflow.
			must(drv.Paint())
			visible := false
			for _, h := range drv.Snapshot().Hits {
				if h.ID == hitSFTPRefresh && !h.Disabled && !h.IsLabel && h.Bounds.Width > 0 {
					visible = true
				}
			}
			if visible {
				clickPaintedHit(t, drv, hitSFTPRefresh)
			} else {
				clickPaintedHit(t, drv, hitSFTPHeaderMore)
				must(drv.Paint())
				row := sidebarMenuRow(t, drv, owner.messages.SFTPRefresh)
				if row.Disabled {
					t.Fatal("disabled refresh menu item")
				}
				clickSidebarHit(t, drv, row)
			}
			waitUntil(t, owner, "fresh listing", func() bool {
				return !v.busy && len(v.prefetching) == 0 && v.navigationID > navigate && v.acceptedListID > accepted
			})
			waitReady()
			if recursive && folder.search == search {
				t.Fatal("explicit refresh did not restart recursive search")
			}
			readRendered("after-explicit-refresh-Russian-control", russian, russian)

			accepted, navigate, search = v.acceptedListID, v.navigationID, folder.search
			switchLanguage(i18n.English)
			checkResults()
			readRendered("immediate-English-observation", russian, english)
			if v.acceptedListID != accepted || v.navigationID != navigate || folder.search != search {
				t.Fatal("reverse language switch reloaded listing/search")
			}

			// This is the production clear-action identity; no direct editor or
			// status assignment. The normal list remains in the current locale.
			owner.Click(hitSFTPFilterClear)
			must(drv.Paint())
			if folder.filterInputEditor().String() != "" || folder.searching() || len(folder.rows) != 3 || v.acceptedListID != accepted || v.navigationID != navigate {
				t.Fatal("clear filter did not reveal same listing")
			}
			ordinary := fmt.Sprintf(en.SFTPItemsFmt, 3)
			readRendered("after-clear-English-normal-count", ordinary, ordinary)
			after, _ = world.server.counts()
			if connections != 1 || after != connections {
				t.Fatalf("SSH connections %d/%d", connections, after)
			}
			t.Logf("real loopback SSH connections before/after switches+refresh+clear: %d/%d", connections, after)
			for _, name := range files {
				data, err := os.ReadFile(filepath.Join(root, name))
				must(err)
				if string(data) != "synthetic\n" {
					t.Fatal("server fixture mutated")
				}
			}
			var names []string
			must(filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if path != root {
					rel, err := filepath.Rel(root, path)
					if err != nil {
						return err
					}
					names = append(names, filepath.ToSlash(rel))
				}
				return nil
			}))
			sort.Strings(names)
			if !reflect.DeepEqual(names, []string{"keep-alpha.txt", "nested", "nested/keep-beta.txt", "nested/other.log", "other.txt"}) {
				t.Fatalf("fixture entries changed: %v", names)
			}
			t.Log("synthetic temporary server tree unchanged; no filesystem mutation or operations requested")
		})
	}
}

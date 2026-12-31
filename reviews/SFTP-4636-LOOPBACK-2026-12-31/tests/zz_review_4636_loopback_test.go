package workbench

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"

	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"golang.org/x/crypto/ssh"
	"motty/internal/i18n"
	"motty/internal/sshconn"
)

// A test-only counter attached immediately before the loopback SFTP server
// reads a request. Count channel creations and all request bytes, not payloads.
type review4636Channel struct {
	ssh.Channel
	readBytes *atomic.Uint64
}

func (c review4636Channel) Read(p []byte) (int, error) {
	n, err := c.Channel.Read(p)
	c.readBytes.Add(uint64(n))
	return n, err
}

// Regression predicate, identical on the two revisions. A mismatch in the
// status line does not short-circuit the separate selection/I/O/clear guards.
// All files and the SSH server are synthetic and local to this test.
func TestReview4636LoopbackSummary(t *testing.T) {
	for _, recursive := range []bool{false, true} {
		name := "filter"
		if recursive {
			name = "recursive-search"
		}
		for _, initial := range []i18n.Language{i18n.English, i18n.Russian} {
			target := i18n.Russian
			if initial == i18n.Russian {
				target = i18n.English
			}
			t.Run(name+"/"+initial.String()+"-to-"+target.String(), func(t *testing.T) {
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
				if initial != i18n.English {
					other.Click(hitSettings)
					clickSettingsChoice(t, other, other.settingsLanguageLabel(initial))
				}
				if owner.language != initial || other.language != initial {
					t.Fatal("initial supported switch failed")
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
				readRendered := func(phase, expectedActual string) {
					t.Helper()
					must(drv.Paint())
					var canvas gfx.Canvas
					owner.Paint(&canvas, gfx.Size{Width: 1400, Height: 900})
					interesting := map[string]bool{english: true, russian: true, fmt.Sprintf(en.SFTPItemsFmt, 1): true, fmt.Sprintf(ru.SFTPItemsFmt, 1): true, fmt.Sprintf(en.SFTPItemsFmt, 3): true, fmt.Sprintf(ru.SFTPItemsFmt, 3): true}
					var actual, snapshot []string
					for _, txt := range canvas.Texts() {
						if interesting[txt.Value] {
							actual = append(actual, txt.Value)
						}
					}
					for _, txt := range drv.Snapshot().Texts {
						if interesting[txt.Value] {
							snapshot = append(snapshot, txt.Value)
						}
					}
					h, ok := hitByID(&canvas, contextID(hitSFTPFilterMatchCase))
					if !ok || h.Label != owner.messages.Tools.FilesFilterMatchCase {
						t.Fatal("locale-sensitive control mismatch")
					}
					if len(actual) != 1 || !reflect.DeepEqual(actual, snapshot) {
						t.Fatalf("%s ambiguous paint: direct=%q driver=%q", phase, actual, snapshot)
					}
					t.Logf("stage=%s language=%s actual=%q expect=%q", phase, owner.language, actual[0], expectedActual)
					if actual[0] != expectedActual {
						t.Errorf("%s status %q != current catalog %q", phase, actual[0], expectedActual)
					}
				}
				summary := func(lang i18n.Language) string {
					if lang == i18n.English {
						return english
					}
					return russian
				}
				readRendered("initial-completed", summary(initial))
				type ioState struct {
					channels, bytes     uint64
					connections, active int
				}
				ioNow := func() ioState {
					n, a := world.server.counts()
					return ioState{world.server.review4636Channels.Load(), world.server.review4636Bytes.Load(), n, a}
				}
				settledIO := func() ioState {
					t.Helper()
					for i := 0; i < 20; i++ {
						s := ioNow()
						time.Sleep(20 * time.Millisecond)
						if s == ioNow() {
							return s
						}
					}
					t.Fatal("SFTP wire did not settle")
					return ioState{}
				}
				before := settledIO()
				if before.channels == 0 || before.bytes == 0 || before.connections != 1 {
					t.Fatal("wire counter not exercised before guard")
				}
				accepted, navigate, search := v.acceptedListID, v.navigationID, folder.search
				selection := func() []string {
					var picked []string
					for _, row := range folder.shownRows() {
						if row.selected {
							picked = append(picked, row.where+"/"+row.entry.Name)
						}
					}
					return picked
				}
				noRead := func(phase string, wantSelection []string) {
					t.Helper()
					checkResults()
					if v.acceptedListID != accepted || v.navigationID != navigate || folder.search != search || !reflect.DeepEqual(selection(), wantSelection) {
						t.Fatalf("%s list/navigation/search/selection changed", phase)
					}
					got := settledIO()
					if got != before {
						t.Fatalf("%s SFTP wire changed: %+v -> %+v", phase, before, got)
					}
					t.Logf("stage=%s selected=%d same-query=true same-directory=true same-list=true same-search=true extra-SFTP-bytes=0 extra-subsystem=0 same-SSH=true", phase, len(wantSelection))
				}
				switchLanguage := func(lang i18n.Language) {
					t.Helper()
					if other.activeSection != sectionSettings {
						other.Click(hitSettings)
					}
					clickSettingsChoice(t, other, other.settingsLanguageLabel(lang))
					if owner.language != lang || other.language != lang || owner.activeSection != sectionTerminal {
						t.Fatal("cross-window Settings Choice failed")
					}
				}
				beforeSel := selection()
				switchLanguage(target)
				readRendered("immediate-completed", summary(target))
				noRead("completed-switch", beforeSel)
				// An ordinary row press can legitimately replace a filter summary with
				// selected-item count. Test nonempty selection preservation independently.
				chosen := "keep-alpha.txt"
				if recursive {
					chosen = "keep-beta.txt"
				}
				chosenIndex := -1
				var wantSel []string
				for i, row := range folder.shownRows() {
					if row.entry.Name == chosen {
						chosenIndex = i
						wantSel = []string{row.where + "/" + row.entry.Name}
						break
					}
				}
				if chosenIndex < 0 {
					t.Fatal("selection target absent")
				}
				owner.Click(hitSFTPEntryList.At(chosenIndex - folder.first))
				must(drv.Paint())
				if !reflect.DeepEqual(selection(), wantSel) {
					t.Fatalf("row not selected: %q", selection())
				}
				switchLanguage(initial)
				noRead("selected-switch", wantSel)
				// This is the production clear-action identity; no direct editor or
				// status assignment. The normal list remains in the current locale.
				owner.Click(hitSFTPFilterClear)
				must(drv.Paint())
				if folder.filterInputEditor().String() != "" || folder.searching() || len(folder.rows) != 3 || v.acceptedListID != accepted || v.navigationID != navigate {
					t.Fatal("clear filter did not reveal same listing")
				}
				ordinary := fmt.Sprintf(i18n.For(initial).SFTPItemsFmt, 3)
				readRendered("reset-normal-count", ordinary)
				if got := settledIO(); got != before {
					t.Fatalf("clear did new SFTP I/O: %+v -> %+v", before, got)
				}
				t.Log("reset matched original three-row listing; no new SFTP request bytes or SSH connection")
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
}

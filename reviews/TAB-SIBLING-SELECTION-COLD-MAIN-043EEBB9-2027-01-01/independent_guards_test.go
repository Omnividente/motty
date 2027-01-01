package workbench

import (
	"fmt"
	"github.com/vivaui/viva/gfx"
	"os"
	"testing"
)

// Uses the packet's qa_cold_directory_test.go fixture. A late successful
// listing must not reapply the previous queued keys after the user dismisses
// the list or changes the prefix; a completed empty result has no row to select.
func TestIndependentTabColdGuards(t *testing.T) {
	for _, mode := range []string{"escape", "type", "empty"} {
		t.Run(mode, func(t *testing.T) {
			q := qaNewCold(t, false, true)
			q.firstToCold()
			q.tab()
			q.tab()
			if q.st.completion.list.chainTabs != 2 {
				t.Fatal("two key events must be pending")
			}
			want := qaP
			switch mode {
			case "escape":
				key(q.st, 0, gfx.KeyEvent{Key: gfx.KeyEscape})
				if q.st.completion.list.active {
					t.Fatal("Escape should dismiss loading menu")
				}
			case "type":
				typeTerminalText(q.st, "Н")
				want += "Н"
			case "empty":
				q.remote.mu.Lock()
				q.remote.entries[qaParent] = nil
				q.remote.mu.Unlock()
			}
			q.release(qaParent)
			q.await("actual read drained", func() bool { return q.pc.cache[qaParent].fetched })
			for i := 0; i < 12; i++ {
				q.st.Wake()
			}
			q.check(mode+"-settled", want, 0)
			if q.st.completion.list.chainTabs != 0 {
				t.Fatal("queued keys survived after cancellation or an empty result")
			}
			q.reads(qaRoot, qaParent)
		})
	}
}

// Three rows exercise the actual starting index and wrap separately from a
// two-row even/odd coincidence. No additional read may descend into a sibling.
func TestIndependentTabColdWrap(t *testing.T) {
	for _, n := range []int{1, 5, 7} {
		for _, cold := range []bool{false, true} {
			t.Run(fmt.Sprintf("count_%d_cold_%t", n, cold), func(t *testing.T) {
				q := qaNewCold(t, true, true)
				names := []string{"Архив", "Индекс", "Январь"}
				q.remote.mu.Lock()
				q.remote.entries[qaParent] = nil
				for _, name := range names {
					q.remote.entries[qaParent] = append(q.remote.entries[qaParent], workbenchFileInfo{name: name, mode: os.ModeDir | 0700})
				}
				q.remote.mu.Unlock()
				q.firstToCold()
				if cold {
					for i := 0; i < n; i++ {
						q.tab()
					}
					q.check("wrap-blocked", qaP, 0)
					q.assertCold(qaParent)
					if q.st.completion.list.chainTabs != n {
						t.Fatal("not all event Tabs were held")
					}
				}
				q.release(qaParent)
				q.await("three sibling rows", func() bool { return len(q.st.completion.list.candidates) == 3 && !q.st.completion.list.loading })
				if !cold {
					for i := 0; i < n; i++ {
						q.tab()
					}
				}
				for i := 0; i < 12; i++ {
					q.st.Wake()
				}
				q.check("wrap-settled", qaP+names[(n-1)%len(names)]+"/", 0)
				if q.st.completion.list.chainTabs != 0 {
					t.Fatal("residual sibling key")
				}
				q.reads(qaRoot, qaParent)
			})
		}
	}
}

// Hold the actual first edit's echo, queue two Tabs, then allow the echo and
// the later cold listing in separate steps. Not a real shell or service.
func TestIndependentTabSiblingEchoThenListing(t *testing.T) {
	q := qaNewCold(t, true, true)
	immediate := q.sh.onWrite
	defer func() { q.sh.onWrite = immediate }()
	q.sh.onWrite = func(p []byte) {
		// The actual edit here only appends the remaining part of "Проекты/".
		// Don't invent a full shell line or echo an edit before it has arrived.
		q.line += string(p)
	}
	q.tab()
	q.check("held-parent-echo", qaP, 0)
	afterFirst := q.sh.typed()
	q.tab()
	q.tab()
	q.check("two-keys-before-echo", qaP, 0)
	if q.sh.typed() != afterFirst || q.st.completion.list.chainTabs != 2 {
		t.Fatal("unexpected input before parent echo")
	}
	q.reads(qaRoot)
	q.sh.onWrite = immediate
	q.sh.say("\r$ " + q.line + "\x1b[K")
	q.await("actual child read after echo", func() bool { return q.remote.readCount(qaParent) == 1 })
	q.assertCold(qaParent)
	q.check("echo-in-but-read-held", qaP, 0)
	if q.sh.typed() != afterFirst {
		t.Fatal("edit before child listing")
	}
	q.release(qaParent)
	q.await("expected sibling after lookup", func() bool { return q.line == qaP+"Январь/" })
	for i := 0; i < 12; i++ {
		q.st.Wake()
	}
	q.check("echo-and-read-settled", qaP+"Январь/", 0)
	if q.st.completion.list.chainTabs != 0 || q.st.completion.list.cycle.index != 1 {
		t.Fatal("not fully consumed")
	}
	q.reads(qaRoot, qaParent)
}

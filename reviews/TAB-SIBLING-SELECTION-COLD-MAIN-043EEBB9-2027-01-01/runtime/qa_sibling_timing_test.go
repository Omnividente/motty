package workbench

import (
	"fmt"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
)

// Uses qaNewCold from qa_cold_directory_test.go. The root is uniquely
// matched; both names in the child directory are ordinary sibling folders.
// Compares the same key count forwarded to the workbench before or after
// the child listing result. No candidate index or queued count is assigned.
func TestQACyrillicSiblingTiming(t *testing.T) {
	for _, cold := range []bool{false, true} {
		for _, n := range []int{1, 2, 3} {
			t.Run(fmt.Sprintf("cold_%t_tabs_%d", cold, n), func(t *testing.T) {
				q := qaNewCold(t, true, true)
				q.firstToCold()
				list := &q.st.completion.list
				if cold {
					for i := 0; i < n; i++ {
						q.tab()
					}
					q.check("before-listing", qaP, 0)
					q.assertCold(qaParent)
					if list.chainTabs != n {
						t.Fatalf("registered forward Tabs %d != %d", list.chainTabs, n)
					}
				}
				q.release(qaParent)
				q.await("two rows", func() bool { return q.pc.cache[qaParent].fetched && len(list.candidates) == 2 && !list.loading })
				if !cold {
					for i := 0; i < n; i++ {
						q.tab()
					}
				}
				sess, _ := q.st.sessionByIDPointer(q.st.activeSessionID)
				q.await("complete first edit echo", func() bool { return list.cycle.active && !q.st.completionCycleEchoing(sess) })
				// Let subsequent read/echo notifications settle. No extra key is sent.
				for i := 0; i < 16; i++ {
					q.st.Wake()
					time.Sleep(time.Millisecond)
				}
				want := qaP + "Март/"
				if n%2 == 0 {
					want = qaP + "Январь/"
				}
				t.Logf("cold=%t tabs=%d line=%q index=%d pending=%d ordinary_cycle=%t", cold, n, q.line, list.cycle.index, list.chainTabs, list.cycle.active && !list.chain)
				q.reads(qaRoot, qaParent)
				q.check("settled", want, 0)
				if list.chainTabs != 0 || list.cycle.index != (n-1)%2 {
					t.Fatalf("settled index/pending=%d/%d want %d/0", list.cycle.index, list.chainTabs, (n-1)%2)
				}
			})
		}
	}
	t.Run("cancel_before_read", func(t *testing.T) {
		q := qaNewCold(t, true, true)
		q.firstToCold()
		q.tab()
		q.tab()
		q.assertCold(qaParent)
		key(q.st, 0, gfx.KeyEvent{Key: gfx.KeyEscape})
		q.st.Wake()
		q.release(qaParent)
		q.await("cancelled result drained", func() bool { return q.pc.cache[qaParent].fetched })
		for i := 0; i < 5; i++ {
			q.st.Wake()
		}
		q.check("cancelled", qaP, 0)
		if q.st.completion.list.chainTabs != 0 {
			t.Fatal("cancel left pending keys")
		}
		q.reads(qaRoot, qaParent)
	})
	t.Run("ready_backwards", func(t *testing.T) {
		q := qaNewCold(t, true, true)
		q.firstToCold()
		q.release(qaParent)
		q.await("ready siblings", func() bool { return q.pc.cache[qaParent].fetched && len(q.st.completion.list.candidates) == 2 })
		for i, name := range []string{"Январь/", "Март/"} {
			key(q.st, 0, gfx.KeyEvent{Key: gfx.KeyTab, Modifiers: gfx.ModifierShift})
			q.st.Wake()
			q.check(fmt.Sprintf("reverse-%d", i+1), qaP+name, 0)
		}
		q.reads(qaRoot, qaParent)
	})
}

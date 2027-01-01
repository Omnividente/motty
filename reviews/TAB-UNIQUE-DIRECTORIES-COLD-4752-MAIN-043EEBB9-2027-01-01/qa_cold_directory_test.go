package workbench

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/vivaui/viva/gfx"
	"motty/internal/sftpclient"
)

// The real asynchronous names-only Worker invokes ReadDir on a synthetic,
// gated backend. Its result must reach State.Wake through the normal channel.
// No cache entries, pending flags, results, suggestions, or shell echoes are
// injected into the completion controller. The fake shell echoes every edit.
type qaColdRig struct {
	t      *testing.T
	st     *State
	sh     *fakeShell
	pc     *pathCompletion
	remote *workbenchSFTPRemote
	line   string
	start  int
	gates  map[string]chan struct{}
	opened map[string]bool
	done   chan struct{}
}

const (
	qaRoot   = "/qa"
	qaParent = qaRoot + "/Проекты"
	qaChild  = qaParent + "/Черновики 2027"
	qaPrefix = "cd Пр"
	qaP      = "cd Проекты/"
	qaC      = "cd Проекты/Черновики\\ 2027/"
	qaL      = "cd Проекты/Черновики\\ 2027/Итоги/"
)

func qaNewCold(t *testing.T, sibling, cycle bool) *qaColdRig {
	t.Helper()
	st, sh, clock := shellSuggestionSession(t)
	sess, ok := st.sessionByIDPointer(st.activeSessionID)
	if !ok {
		t.Fatal("no session")
	}
	sess.term.folderIntegrationSeen = true
	sess.term.promptReturned = true
	sess.startDirectory = qaRoot
	st.history.tabCycle = cycle
	pc := st.pathCompletionFor(sess)
	if pc == nil {
		t.Fatal("no path completion")
	}
	if len(pc.cache) != 0 || len(pc.inflight) != 0 {
		t.Fatal("initial cache not cold")
	}
	pc.worker.Close()
	q := &qaColdRig{t: t, st: st, sh: sh, pc: pc, gates: map[string]chan struct{}{}, opened: map[string]bool{}, done: make(chan struct{})}
	tree := map[string][]string{qaRoot: {"Проекты"}, qaParent: {"Черновики 2027"}, qaChild: {"Итоги"}, qaChild + "/Итоги": {}}
	if sibling {
		tree[qaParent] = []string{"Январь", "Март"}
	}
	r := &workbenchSFTPRemote{cwd: qaRoot, entries: map[string][]os.FileInfo{}}
	q.remote = r
	for dir, names := range tree {
		q.gates[dir] = make(chan struct{})
		for _, name := range names {
			r.entries[dir] = append(r.entries[dir], workbenchFileInfo{name: name, mode: os.ModeDir | 0755})
		}
	}
	r.onRead = func(dir string) {
		if gate := q.gates[dir]; gate != nil {
			select {
			case <-gate:
			case <-q.done:
			}
		}
	}
	pc.worker = sftpclient.NewWorker(func() (sftpclient.Remote, error) { return r, nil }, func() {})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(q.done) }) })
	sh.onWrite = func(p []byte) {
		for _, c := range string(p) {
			switch c {
			case 0x15:
				q.line = ""
			case 0x7f, 0x08:
				if q.line != "" {
					_, n := utf8.DecodeLastRuneInString(q.line)
					q.line = q.line[:len(q.line)-n]
				}
			default:
				if c >= 0x20 {
					q.line += string(c)
				}
			}
		}
		sh.say("\r$ " + q.line + "\x1b[K")
	}
	clock(100 * time.Millisecond)
	q.start = len(sh.typed())
	typeTerminalText(st, qaPrefix)
	st.Wake()
	q.await("root lookup", func() bool { return r.readCount(qaRoot) == 1 })
	q.assertCold(qaRoot)
	q.release(qaRoot)
	q.await("first menu", func() bool {
		return st.completion.list.active && !st.completion.list.loading && len(st.completion.list.candidates) == 1
	})
	q.check("initial", qaPrefix, 0)
	return q
}
func (q *qaColdRig) await(label string, f func() bool) {
	q.t.Helper()
	end := time.Now().Add(2 * time.Second)
	for {
		q.st.Wake()
		if f() {
			return
		}
		if time.Now().After(end) {
			q.t.Fatalf("%s timeout: line=%q loading=%v candidates=%d", label, q.line, q.st.completion.list.loading, len(q.st.completion.list.candidates))
		}
		time.Sleep(time.Millisecond)
	}
}
func (q *qaColdRig) assertCold(dir string) {
	q.t.Helper()
	row := q.pc.cache[dir]
	if row == nil || row.fetched || !q.pc.inflight[dir] || q.remote.readCount(dir) != 1 {
		q.t.Fatalf("not cold/in-flight: directory=%q cached=%v inflight=%t reads=%d", dir, row, q.pc.inflight[dir], q.remote.readCount(dir))
	}
}
func (q *qaColdRig) release(dir string) {
	q.t.Helper()
	if q.opened[dir] {
		q.t.Fatal("duplicate release")
	}
	q.opened[dir] = true
	close(q.gates[dir])
}
func (q *qaColdRig) tab() { key(q.st, 0, gfx.KeyEvent{Key: gfx.KeyTab}); q.st.Wake() }
func (q *qaColdRig) check(label, line string, tabs int) {
	q.t.Helper()
	wire := q.sh.typed()[q.start:]
	gotTabs := strings.Count(wire, "\t")
	submit := strings.Count(wire, "\r") + strings.Count(wire, "\n")
	if q.line != line || !utf8.ValidString(q.line) || gotTabs != tabs || submit != 0 {
		q.t.Fatalf("%s line=%q tabs=%d submit=%d; want line=%q tabs=%d submit=0", label, q.line, gotTabs, submit, line, tabs)
	}
	q.t.Logf("stage=%s line=%q raw_tab=%d submit=%d", label, q.line, gotTabs, submit)
}
func (q *qaColdRig) reads(want ...string) {
	q.t.Helper()
	q.remote.mu.Lock()
	got := append([]string{}, q.remote.reads...)
	q.remote.mu.Unlock()
	if !reflect.DeepEqual(got, want) {
		q.t.Fatalf("reads=%q want=%q", got, want)
	}
	q.t.Logf("actual ordered ReadDir=%q", got)
}
func (q *qaColdRig) firstToCold() {
	q.t.Helper()
	q.tab()
	q.check("parent", qaP, 0)
	q.await("cold child lookup after confirmed parent echo", func() bool { return q.remote.readCount(qaParent) == 1 })
	q.assertCold(qaParent)
}
func TestQAColdCyrillicCompletion(t *testing.T) {
	for _, n := range []int{0, 1, 2} {
		t.Run(fmt.Sprintf("unique_queue_%d", n), func(t *testing.T) {
			q := qaNewCold(t, false, true)
			q.firstToCold()
			for i := 0; i < n; i++ {
				q.tab()
			}
			q.check("read-blocked", qaP, 0)
			q.assertCold(qaParent)
			q.reads(qaRoot, qaParent)
			q.release(qaParent)
			q.await("child result", func() bool { row := q.pc.cache[qaParent]; return row != nil && row.fetched })
			if n == 0 {
				q.check("result-without-key", qaP, 0)
				q.reads(qaRoot, qaParent)
				return
			}
			q.await("next child read", func() bool { return q.remote.readCount(qaChild) == 1 })
			q.assertCold(qaChild)
			q.check("first-result", qaC, 0)
			q.reads(qaRoot, qaParent, qaChild)
			q.release(qaChild)
			q.await("grandchild result", func() bool { return q.pc.cache[qaChild].fetched })
			if n == 1 {
				q.check("no-extra-key", qaC, 0)
				q.reads(qaRoot, qaParent, qaChild)
				return
			}
			q.await("leaf read", func() bool { return q.remote.readCount(qaChild+"/Итоги") == 1 })
			q.assertCold(qaChild + "/Итоги")
			q.check("second-result", qaL, 0)
			q.release(qaChild + "/Итоги")
			q.await("leaf drained", func() bool { return q.pc.cache[qaChild+"/Итоги"].fetched })
			q.check("empty-leaf", qaL, 0)
			q.reads(qaRoot, qaParent, qaChild, qaChild+"/Итоги")
		})
	}
	t.Run("cold_siblings", func(t *testing.T) {
		q := qaNewCold(t, true, true)
		q.firstToCold()
		q.tab()
		q.check("siblings-blocked", qaP, 0)
		q.assertCold(qaParent)
		q.release(qaParent)
		q.await("first sibling", func() bool { return q.line == qaP+"Март/" })
		q.check("first-sibling", qaP+"Март/", 0)
		if len(q.st.completion.list.candidates) != 2 {
			t.Fatalf("sibling candidate count=%d", len(q.st.completion.list.candidates))
		}
		q.tab()
		q.check("second-sibling", qaP+"Январь/", 0)
		q.tab()
		q.check("sibling-wrap", qaP+"Март/", 0)
		q.reads(qaRoot, qaParent)
	})
	t.Run("cycle_disabled", func(t *testing.T) {
		q := qaNewCold(t, false, false)
		before := len(q.sh.typed())
		q.tab()
		if sent := q.sh.typed()[before:]; sent != "\t" {
			t.Fatalf("disabled: sent %q want raw Tab only", sent)
		}
		q.check("cycle-off", qaPrefix, 1)
		q.reads(qaRoot)
	})
}

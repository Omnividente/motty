package workbench

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/vivaui/viva/gfx"
	"motty/internal/sftpclient"
)

// Only the Remote boundary is replaced. ReadDir enumerates a temporary on-disk
// tree after the test releases that request. No network or interactive shell.
type qaTabDisk struct {
	root    string
	started chan string
	gates   map[string]chan struct{}
	stop    chan struct{}
}

func (d *qaTabDisk) Getwd() (string, error) { return "/qa", nil }
func (d *qaTabDisk) Close() error           { return nil }
func (d *qaTabDisk) Open(string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("file content not available")
}
func (d *qaTabDisk) ReadDir(dir string) ([]os.FileInfo, error) {
	branch, ok := strings.CutPrefix(dir+"/", "/qa/")
	if !ok || strings.Contains(branch, "..") {
		return nil, fmt.Errorf("outside fixture")
	}
	if gate := d.gates[dir]; gate != nil {
		select {
		case d.started <- dir:
		case <-d.stop:
			return nil, io.EOF
		}
		select {
		case <-gate:
		case <-d.stop:
			return nil, io.EOF
		}
	}
	rows, err := os.ReadDir(filepath.Join(d.root, filepath.FromSlash(branch)))
	if err != nil {
		return nil, err
	}
	var infos []os.FileInfo
	for _, row := range rows {
		info, e := row.Info()
		if e != nil {
			return nil, e
		}
		infos = append(infos, info)
	}
	return infos, nil
}

func TestIndependentTabColdDisk(t *testing.T) {
	for _, mode := range []string{"unique", "siblings", "off", "siblings_two_cold", "siblings_two_ready"} {
		t.Run(mode, func(t *testing.T) {
			state, sh, advance := shellSuggestionSession(t)
			ss, ok := state.sessionByIDPointer(state.activeSessionID)
			if !ok {
				t.Fatal("session")
			}
			state.history.tabCycle = mode != "off"
			ss.term.folderIntegrationSeen = true
			ss.term.promptReturned = true
			ss.startDirectory = "/qa"
			pc := state.pathCompletionFor(ss)
			if pc == nil || len(pc.cache) != 0 {
				t.Fatal("fresh cache required")
			}
			d := &qaTabDisk{root: t.TempDir(), started: make(chan string, 8), stop: make(chan struct{}), gates: map[string]chan struct{}{}}
			defer close(d.stop)
			paths := []string{"Проекты/Черновики 2027/Итоги"}
			if strings.HasPrefix(mode, "siblings") {
				paths = append(paths, "Проекты/Архив")
			}
			for _, p := range paths {
				if e := os.MkdirAll(filepath.Join(d.root, p), 0700); e != nil {
					t.Fatal(e)
				}
			}
			const a = "/qa/Проекты"
			const b = a + "/Черновики 2027"
			const c = b + "/Итоги"
			for _, name := range []string{"/qa", a, b, c} {
				d.gates[name] = make(chan struct{})
			}
			if pc.worker != nil {
				pc.worker.Close()
			}
			pc.worker = sftpclient.NewWorker(func() (sftpclient.Remote, error) { return d, nil }, func() {})
			line := ""
			sh.onWrite = func(p []byte) {
				for _, r := range string(p) {
					switch r {
					case 0x15:
						line = ""
					case 0x7f, 0x08:
						if line != "" {
							_, n := utf8.DecodeLastRuneInString(line)
							line = line[:len(line)-n]
						}
					default:
						if r >= 32 {
							line += string(r)
						}
					}
				}
				sh.say("\r$ " + line + "\x1b[K")
			}
			until := func(desc string, ready func() bool) {
				t.Helper()
				end := time.Now().Add(4 * time.Second)
				for {
					state.Wake()
					if ready() {
						return
					}
					if time.Now().After(end) {
						t.Fatalf("%s timeout; line=%q list=%v loading=%v", desc, line, state.completion.list.active, state.completion.list.loading)
					}
					time.Sleep(time.Millisecond)
				}
			}
			start := func(dir string) {
				t.Helper()
				until("ReadDir "+dir, func() bool {
					select {
					case seen := <-d.started:
						if seen != dir {
							t.Fatalf("ReadDir %q, want %q", seen, dir)
						}
						return true
					default:
						return false
					}
				})
				e := pc.cache[dir]
				if e == nil || e.fetched || !pc.inflight[dir] {
					t.Fatalf("not cold at %q", dir)
				}
			}
			tab := func() { key(state, 0, gfx.KeyEvent{Key: gfx.KeyTab}) }
			wantLine := func(want string) {
				t.Helper()
				if line != want {
					t.Fatalf("got line %q, want %q", line, want)
				}
			}
			const prefix = "cd /qa/Пр"
			const first = "cd /qa/Проекты/"
			const second = first + "Черновики\\ 2027/"
			const third = second + "Итоги/"
			advance(100 * time.Millisecond)
			typeTerminalText(state, prefix)
			start("/qa")
			close(d.gates["/qa"])
			until("initial candidate", func() bool { return len(state.completion.list.candidates) == 1 && !state.completion.list.loading })
			before := len(sh.typed())
			tab()
			if mode == "off" {
				state.Wake()
				wantLine(prefix)
				if raw := sh.typed()[before:]; raw != "\t" {
					t.Fatalf("off sent %q", raw)
				}
				t.Logf("REVIEW off: raw Tab=1; shell line=%q; no submit", line)
				return
			}
			start(a)
			wantLine(first)
			if !state.completion.list.chain || !state.completion.list.loading {
				t.Fatal("not waiting on the child listing after echo")
			}
			if strings.HasPrefix(mode, "siblings_two") {
				cold := mode == "siblings_two_cold"
				if cold {
					tab()
					tab()
					for i := 0; i < 4; i++ {
						state.Wake()
						wantLine(first)
					}
					if state.completion.list.chainTabs != 2 {
						t.Fatal("both held keys must have registered")
					}
				}
				close(d.gates[a])
				until("both sibling rows", func() bool {
					return pc.cache[a].fetched && len(state.completion.list.candidates) == 2 && !state.completion.list.loading
				})
				if !cold {
					tab()
					state.Wake()
					tab()
				}
				until("settled sibling echo", func() bool { return state.completion.list.cycle.active && !state.completionCycleEchoing(ss) })
				for i := 0; i < 12; i++ {
					state.Wake()
				}
				if line != first+"Архив/" && line != second {
					t.Fatalf("invalid sibling line %q", line)
				}
				raw := sh.typed()[before:]
				if !utf8.ValidString(raw) || strings.ContainsAny(raw, "\t\r\n") {
					t.Fatalf("unexpected wire input %q", raw)
				}
				if !cold {
					wantLine(second)
				}
				t.Logf("REVIEW %s: two Tab key events after parent, inputs settled; shell line=%q; sibling index=%d; residual=%d; chain=%t; raw Tab=0; raw Enter=0", mode, line, state.completion.list.cycle.index, state.completion.list.chainTabs, state.completion.list.chain)
				return
			}
			tab()
			if mode == "unique" {
				tab()
			}
			n := 1
			if mode == "unique" {
				n = 2
			}
			for i := 0; i < 4; i++ {
				state.Wake()
				wantLine(first)
				if state.completion.list.chainTabs != n {
					t.Fatalf("held count=%d, want %d", state.completion.list.chainTabs, n)
				}
			}
			t.Logf("REVIEW %s: child ReadDir gated after echo; held=%d; shell line=%q", mode, n, line)
			close(d.gates[a])
			if mode == "unique" {
				start(b)
				wantLine(second)
				if !state.completion.list.loading || state.completion.list.chainTabs != 1 {
					t.Fatal("second lookup should hold one remaining press")
				}
				t.Logf("REVIEW unique: second ReadDir gated; held=1; shell line=%q", line)
				close(d.gates[b])
				start(c)
				wantLine(third)
				if state.completion.list.chainTabs != 0 {
					t.Fatal("unconsumed Tab")
				}
				close(d.gates[c])
				until("empty child", func() bool { return pc.cache[c].fetched })
				wantLine(third)
			} else {
				until("sibling row selected", func() bool { return line == first+"Архив/" && state.completion.list.cycle.active })
				state.Wake()
				if len(state.completion.list.candidates) != 2 || state.completion.list.chain {
					t.Fatal("expected sibling cycle")
				}
				tab()
				state.Wake()
				wantLine(second)
				if len(state.completion.list.candidates) != 2 || state.completion.list.chain {
					t.Fatal("Tab descended, should cycle siblings")
				}
			}
			raw := sh.typed()[before:]
			if !utf8.ValidString(raw) || strings.ContainsAny(raw, "\t\r\n") {
				t.Fatalf("unexpected wire input %q", raw)
			}
			t.Logf("REVIEW %s: final shell line=%q; raw Tab=0; raw Enter=0; wire UTF-8=valid", mode, line)
		})
	}
}

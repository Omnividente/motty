package workbench

import (
	"fmt"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func qa4754Wait(t *testing.T, s *State, label string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); {
		s.Wake()
		if ok() {
			return
		}
		time.Sleep(8 * time.Millisecond)
	}
	for i := range s.sessions {
		v := &s.sessions[i]
		if v.term != nil {
			t.Logf("wait state session=%d got_shell=%v integrated=%v prompt=%v observed_folder=%v", i, v.term.shell != nil, v.term.folderIntegrationSeen, v.term.promptStarted, v.localDirectory != "")
		}
	}
	t.Fatalf("did not observe %s", label)
}

func TestQA4754LocalShell(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("this measurement is for Linux Bash PTYs")
	}
	for _, p := range []restoreConnectPolicy{restoreConnectOff, restoreConnectActive, restoreConnectAll} {
		for _, c := range []struct {
			name           string
			remember, gone bool
		}{{"default", false, false}, {"last", true, false}, {"missing", true, true}} {
			t.Run(p.String()+"_"+c.name, func(t *testing.T) {
				base := realTempDir(t)
				home, project := filepath.Join(base, "home"), filepath.Join(base, "demo project")
				for _, d := range []string{home, project} {
					if err := os.Mkdir(d, 0700); err != nil {
						t.Fatal(err)
					}
				}
				t.Setenv("HOME", home)
				t.Setenv("SHELL", "/bin/bash")
				a, b := filepath.Join(base, "a.out"), filepath.Join(base, "b.out")
				t.Setenv("QA4754_A", a)
				t.Setenv("QA4754_B", b)
				t.Setenv("QA4754_PROJECT", project)
				world, o := newWorld(t)
				s := newTestState(t, o)
				if s.localStart != localStartHome {
					t.Fatal("default folder policy changed")
				}
				if c.remember {
					s.setLocalStartPolicy(localStartRemember)
				}
				s.localShell = "/bin/bash" // Explicit native shell in this disposable profile.
				s.restoreConnect = p
				s.Click(hitHostsLocalTerminal)
				if len(s.sessions) != 1 {
					t.Fatal("not one local tab")
				}
				t0 := &s.sessions[0]
				qa4754Wait(t, s, "initial integrated shell", func() bool { return t0.term != nil && t0.term.shell != nil && t0.term.folderIntegrationSeen })
				t0.term.send([]byte("test -n \"$BASH_VERSION\" && cd \"$QA4754_PROJECT\" && export QA4754_MARK=only_in_first_shell && { pwd -P; printf '%s\\n' \"$$\" \"$QA4754_MARK\"; } > \"$QA4754_A\"\n"))
				qa4754Wait(t, s, "actual pwd and trusted prompt after cd", func() bool {
					x, e := os.ReadFile(a)
					return e == nil && strings.HasSuffix(string(x), "only_in_first_shell\n") && t0.localDirectory == project && s.lastLocalDirectory == project
				})
				before, e := os.ReadFile(a)
				if e != nil {
					t.Fatal(e)
				}
				left := strings.Split(strings.TrimSpace(string(before)), "\n")
				if len(left) != 3 || left[0] != project || left[1] == "" || left[2] != "only_in_first_shell" {
					t.Fatal("wrong original pwd/pid/marker")
				}
				s.Close()
				saved, _, e := loadState(o.StatePath)
				if e != nil || len(saved.Sessions) != 1 || !saved.Sessions[0].Local || saved.Sessions[0].LocalDirectory != project || saved.LastLocalDirectory != project {
					t.Fatal("not a persisted local tab with its own trusted project folder")
				}
				if c.gone {
					if e := os.Rename(project, project+" moved"); e != nil {
						t.Fatal(e)
					}
				}
				s2 := newTestState(t, o)
				if len(s2.sessions) != 1 || !s2.sessions[0].restored || s2.restoreConnect != p || ((s2.localStart == localStartRemember) != c.remember) {
					t.Fatal("restore inputs did not survive re-open")
				}
				s2.PrepareInitialLocalSessions()
				t1 := &s2.sessions[0]
				qa4754Wait(t, s2, "new shell", func() bool { return t1.term != nil && t1.term.shell != nil })
				t1.term.send([]byte("test -n \"$BASH_VERSION\" && { pwd -P; printf '%s\\n' \"$$\" \"${QA4754_MARK-unset}\"; } > \"$QA4754_B\"\n"))
				qa4754Wait(t, s2, "fresh-shell pwd/pid/marker", func() bool { x, e := os.ReadFile(b); return e == nil && strings.HasSuffix(string(x), "unset\n") })
				after, e := os.ReadFile(b)
				if e != nil {
					t.Fatal(e)
				}
				right := strings.Split(strings.TrimSpace(string(after)), "\n")
				want, kind := home, "home"
				if c.remember && !c.gone {
					want, kind = project, "saved"
				}
				if len(right) != 3 || right[0] != want || right[1] == "" || right[1] == left[1] || right[2] != "unset" || len(world.conns) != 0 {
					t.Fatal("wrong reopened pwd/pid/marker or unexpected dial")
				}
				t.Logf("QA4754 lifecycle network_policy=%s folder=%s trusted_prompt=yes stored_per_tab=yes pwd=%s shell_pid_changed=yes marker_unset=yes fake_dials=0", p.String(), c.name, kind)
			})
		}
	}
}

func TestQA4754LocalSetting(t *testing.T) {
	for _, c := range []struct {
		l                     i18n.Language
		name, row, home, last string
	}{
		{i18n.English, "EN", "Local terminal folder", "Home folder", "Last folder"},
		{i18n.Russian, "RU", "Начальная папка локального терминала", "Домашняя папка", "Последняя папка"},
		{i18n.Chinese, "ZH", "本地终端起始位置", "始终主目录", "记住位置"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newTestState(t, testOptions(t))
			s.setLanguage(c.l)
			s.localShellMenu.loaded = true
			s.Click(hitSettings)
			size := gfx.Size{Width: 1400, Height: 900}
			if got := settingsSearchEnter(t, s, c.row, size); got != c.row || s.settingsCategory != settingsTerminal {
				t.Fatal("title search did not open the terminal setting")
			}
			var canvas gfx.Canvas
			s.Paint(&canvas, size)
			for _, opt := range []string{c.home, c.last} {
				if _, ok := settingsChoiceInRow(&canvas, c.row, opt); !ok {
					t.Fatalf("missing choice %q on located row", opt)
				}
			}
			if s.localStart != localStartHome {
				t.Fatal("initial choice not Home")
			}
			for _, opt := range []string{c.last, c.home} {
				clickSettingsChoiceInRow(t, s, c.row, opt)
				saved, _, err := loadState(s.options.StatePath)
				want := "home"
				if opt == c.last {
					want = "remember"
				}
				if err != nil || saved.LocalStart != want || s.localStart.String() != want {
					t.Fatal(fmt.Sprintf("choice did not persist %s", want))
				}
			}
			t.Logf("QA4754 settings lang=%s exact_title_first=yes located_terminal_row=yes both_choices=yes persisted_last_then_home=yes", c.name)
		})
	}
}

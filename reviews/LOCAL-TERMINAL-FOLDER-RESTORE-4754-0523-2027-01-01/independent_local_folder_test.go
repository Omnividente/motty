package workbench

import (
	"os"
	"path/filepath"
	"testing"

	"motty/internal/term"
)

// Two different tab folders and a third last-used folder make a global-only
// implementation observable. Inspect the launch selection before the first
// Wake; the separate Linux PTY exercise measures the shell's actual cwd.
func TestIndependent4754PerTab(t *testing.T) {
	a, b, c := realTempDir(t), realTempDir(t), realTempDir(t)
	for _, life := range []restoreConnectPolicy{restoreConnectOff, restoreConnectActive, restoreConnectAll} {
		for _, p := range []localStartPolicy{localStartHome, localStartRemember} {
			t.Run(life.String()+"_"+p.String(), func(t *testing.T) {
				world, opt := newWorld(t)
				data := savedState{LocalStart: p.String(), RestoreConnect: life.String(), LastLocalDirectory: c, Sessions: []savedSession{{Local: true, LocalDirectory: a}, {Local: true, LocalDirectory: b}}, ActiveSession: 1}
				if err := saveState(opt.StatePath, data); err != nil {
					t.Fatal(err)
				}
				s := newTestState(t, opt)
				if len(s.sessions) != 2 || s.sessions[0].localDirectory != a || s.sessions[1].localDirectory != b || s.lastLocalDirectory != c {
					t.Fatal("saved fixture did not round-trip")
				}
				s.PrepareInitialLocalSessions()
				for i, want := range []string{a, b} {
					tab := &s.sessions[i]
					conn, ok := tab.conn.(*localConn)
					if !ok || !conn.prepareOnWake || tab.restored {
						t.Fatal("expected prepared local terminal")
					}
					if p == localStartHome {
						want = ""
					}
					if tab.localDirectory != want || s.localConnection(tab, tab.host).dir != want {
						t.Fatal("wrong per-tab shell launch directory")
					}
				}
				if len(world.configs) != 0 {
					t.Fatal("unexpected network dial")
				}
				t.Logf("ROW restore=%s folder=%s tabs=2 prepared=2 per_tab=ok dials=0", life.String(), p.String())
			})
		}
	}
}

// New-tab selection receives the active local folder first, then the global
// last local folder. A remote tab's own path is not a local start folder.
func TestIndependent4754New(t *testing.T) {
	a, b := realTempDir(t), realTempDir(t)
	for _, tc := range []struct {
		name                string
		policy              localStartPolicy
		active              uint32
		local, global, want string
	}{
		{"home-local", localStartHome, 1, a, b, ""}, {"home-remote", localStartHome, 2, a, b, ""},
		{"last-local", localStartRemember, 1, a, b, a}, {"last-remote", localStartRemember, 2, a, b, b},
		{"last-empty-active-local", localStartRemember, 1, "", b, b}, {"last-no-active", localStartRemember, 0, a, b, b},
		{"last-no-history", localStartRemember, 0, "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &State{activeSessionID: tc.active, localStart: tc.policy, lastLocalDirectory: tc.global,
				sessions: []Session{{ID: 1, HostID: localHostID, localDirectory: tc.local}, {ID: 2, HostID: 10, startDirectory: "/remote/example"}}}
			got := s.newLocalTerminalDirectory()
			if got != tc.want || localStartupDirectory(got, "") != tc.want {
				t.Fatal("wrong new-tab launch folder")
			}
			t.Logf("ROW new=%s selected=ok", tc.name)
		})
	}
}

func TestIndependent4754Report(t *testing.T) {
	a, b := realTempDir(t), realTempDir(t)
	for _, tc := range []struct {
		name                             string
		integrated, prompt, replay, keep bool
	}{
		{"shell-prompt", true, true, false, false}, {"unintegrated", false, false, false, true},
		{"program-running", true, false, false, true}, {"panel-replay", true, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &State{lastLocalDirectory: a, sessions: []Session{{ID: 1, HostID: localHostID, localDirectory: a, term: &terminal{folderIntegrationSeen: tc.integrated, promptStarted: tc.prompt}}}}
			s.recordTerminalDirectory(1, term.Cwd{Path: b}, tc.replay)
			want := b
			if tc.keep {
				want = a
			}
			if s.sessions[0].localDirectory != want || s.lastLocalDirectory != want {
				t.Fatal("incorrect remembered folder")
			}
			t.Logf("ROW report=%s replacement=%t", tc.name, !tc.keep)
		})
	}
}

func TestIndependent4754Fallback(t *testing.T) {
	dir := realTempDir(t)
	file := filepath.Join(dir, "entry")
	if err := os.WriteFile(file, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, path, want string }{{"directory", dir, dir}, {"absent", filepath.Join(dir, "absent"), ""}, {"file", file, ""}, {"unspecified", "", ""}} {
		t.Run(tc.name, func(t *testing.T) {
			if localStartupDirectory(tc.path, "") != tc.want {
				t.Fatal("wrong effective launch directory")
			}
			t.Logf("ROW local_path=%s home_default=%t", tc.name, tc.want == "")
		})
	}
}

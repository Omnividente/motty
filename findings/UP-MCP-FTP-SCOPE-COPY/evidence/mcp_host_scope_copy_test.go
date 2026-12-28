package workbench

import (
	"fmt"
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/ai/gate"
	"motty/internal/ftpclient"
	"motty/internal/i18n"
)

// Join wrapped glyph runs, without assuming that Western or CJK wrap inserts a space.
func scopeUICompact(s string) string { return strings.Join(strings.Fields(s), "") }
func scopeUIPaint(s *State) (*gfx.Canvas, []string) {
	var c gfx.Canvas
	s.Paint(&c, gfx.Size{Width: 1600, Height: 3400})
	var out []string
	for _, text := range c.Texts() {
		out = append(out, text.Value)
	}
	return &c, out
}
func scopeUIHas(t *testing.T, paint []string, name, want string) {
	t.Helper()
	if want == "" || !strings.Contains(scopeUICompact(strings.Join(paint, " ")), scopeUICompact(want)) {
		t.Fatalf("%s not found in draw output: want %q; drawn %q", name, want, paint)
	}
}

func TestMCPHostScopeCopy(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese} {
		for _, kind := range []string{"FTP", "FTPS", "SSH"} {
			t.Run(lang.String()+"/"+kind, func(t *testing.T) {
				world, opts := newWorld(t)
				h := savedHost{ID: "scope-fixture", Label: "Scope fixture", Address: "example.invalid", Port: 21}
				state := savedState{}
				if kind == "SSH" {
					h.Protocol, h.Port = "", 22 // SSH is the empty protocol in Motty’s saved catalog.
					state.AgentHosts = []string{h.ID}
				} else {
					h.Protocol, h.FTPMode = "ftp", ftpclient.TLSOff
					if kind == "FTPS" {
						h.FTPMode = ftpclient.TLSRequired
					}
					state.AgentFTPHosts = []string{h.ID}
				}
				state.Hosts = []savedHost{h}
				if err := saveState(opts.StatePath, state); err != nil {
					t.Fatal(err)
				}
				s := newTestState(t, opts)
				s.setLanguage(lang)
				s.Click(hitSettings)
				s.selectSettingsCategory(settingsMCP)
				scopeUIPaint(s) // load the page before simulating cached mode values, not the service.
				m := s.messages.AISettings
				if len(s.agentHostLabels()) != 1 || !s.agentHosts[h.ID] || len(s.hosts) != 1 || s.hosts[0].isSSH() != (kind == "SSH") {
					t.Fatalf("bad one-host fixture: labels=%v grants=%v", s.agentHostLabels(), s.agentHosts)
				}
				for _, test := range []struct {
					name  string
					via   mcpVia
					body  string
					label string
				}{
					{"HTTP", mcpViaHTTP, m.MCPAllowAllBody, m.MCPModeAllowAll},
					{"stdio", mcpViaStdio, m.AgentAllowAllBody, m.AgentModeAllowAll},
				} {
					t.Run(test.name, func(t *testing.T) {
						s.ai.cfg.mcpVia = test.via
						s.ai.settings.mcpMode, s.ai.settings.agentMode = gate.ModeAsk, gate.ModeAsk
						clickSettingsChoice(t, s, test.label) // show the production confirmation without confirming it.
						_, texts := scopeUIPaint(s)
						// Only claim the visible scope-bearing passage, not the last advice line:
						// long localized dialog footers may be truncated by the layout.
						limit := strings.Index(test.body, "sudo")
						if limit < 0 {
							t.Fatal("missing confirmation marker")
						}
						scopeUIHas(t, texts, "confirmation through sudo", test.body[:limit+len("sudo")])
						if !strings.Contains(test.body, "SSH") {
							t.Fatal("confirmation is missing its SSH restriction")
						}
						s.aiCloseDialog()
						// Paint already-configured full-access warnings. No listener, credentials or grants are created.
						s.ai.settings.mcpMode, s.ai.settings.agentMode = gate.ModeAllowAll, gate.ModeAllowAll
						c, texts := scopeUIPaint(s)
						scopeUIHas(t, texts, "toggle", m.MCPEnableDesc)
						scopeUIHas(t, texts, "connection description", s.mcpViaDescription(test.via))
						scopeUIHas(t, texts, "HTTP warning", m.MCPAllowAllWarning)
						scopeUIHas(t, texts, "stdio warning", m.AgentAllowAllWarning)
						scopeUIHas(t, texts, "SSH terminal description", m.MCPHostTerminalsDesc)
						scopeUIHas(t, texts, "authorized count", fmt.Sprintf(m.AgentHostsCountFmt, 1))
						if _, ok := settingsChoiceInHits(c.Hits(), m.AgentHostsAll, true); !ok {
							t.Fatal("missing bulk SSH-only choice")
						}
						wantTerminal := m.MCPHostToolsNoHosts
						if kind == "SSH" {
							wantTerminal = m.MCPHostToolsOn
						}
						if !strings.Contains(strings.Join(texts, "\n"), "stdio\n"+wantTerminal) {
							t.Fatalf("stdio terminal availability not found next to status: %q, want %q", texts, wantTerminal)
						}
						if s.ai.settings.mcpEnabled || s.aiMCPReady() || len(world.conns) != 0 {
							t.Fatal("unexpected service/dial")
						}
						if kind == "FTP" {
							t.Logf("painted toggle=%q | connect=%q | banners http=%q / stdio=%q | confirmation=%q", m.MCPEnableDesc, s.mcpViaDescription(test.via), m.MCPAllowAllWarning, m.AgentAllowAllWarning, test.body[:limit+len("sudo")])
						}
						t.Run("toggleScope", func(t *testing.T) {
							if strings.Contains(m.MCPEnableDesc, "SSH") && !strings.Contains(m.MCPEnableDesc, "FTP") {
								t.Error("HTTP switch names only SSH hosts; FTP/FTPS are also eligible for files")
							}
						})
						t.Run("warningScope", func(t *testing.T) {
							warning := m.MCPAllowAllWarning
							if test.via == mcpViaStdio {
								warning = m.AgentAllowAllWarning
							}
							if !strings.Contains(warning, "SSH") {
								t.Error("persistent full-access warning gives remote terminal capabilities on authorized hosts without the SSH restriction shown by confirmation and terminal controls")
							}
						})
					})
				}
			})
		}
	}
}

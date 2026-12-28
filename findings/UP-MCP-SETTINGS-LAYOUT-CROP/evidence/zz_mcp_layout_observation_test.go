package workbench

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf8"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"motty/internal/ai/gate"
	"motty/internal/i18n"
)

// This is an observation fixture, not a proposed production patch or proof that
// every viewport must fit (there is a known width/scroll trade-off). A tall
// logical frame exposes both target rows without choosing any permissions.
func TestMCPPermissionLayoutObservation(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.English, i18n.Russian} {
		for _, width := range []int{1400, 760} {
			name := fmt.Sprintf("%s-%d", lang, width)
			t.Run(name, func(t *testing.T) {
				world, opts := newWorld(t)
				state := newTestState(t, opts)
				state.setLanguage(lang)
				// Synthetic saved test hosts/permissions, no actual connection,
				// no mode selection/approval, no HTTP or stdio service starts.
				state.Click(hitSettings)
				state.selectSettingsCategory(settingsMCP)
				state.ai.settings.mcpEnabled = false
				state.ai.settings.mcpMode = gate.ModeAllowAll
				state.ai.settings.agentMode = gate.ModeAllowAll
				hostID := ""
				for _, host := range state.hosts {
					if host.isSSH() && host.CatalogID != "" {
						hostID = host.CatalogID
						break
					}
				}
				if hostID == "" {
					t.Fatal("fixture lacks an SSH catalog entry")
				}
				state.agentHosts = map[string]bool{hostID: true}
				state.agentHostMode = agentHostModeFollow
				if len(state.agentHostLabels()) != 1 {
					t.Fatal("fixture host-count precondition")
				}
				m := state.messages.AISettings
				const height = 2800
				canvas := new(gfx.Canvas)
				v, err := headless.Open(state.WindowConfig(app.Config{
					Title: "Offline MCP layout", Width: width, Height: height, Tree: Tree(), Paint: state.Paint,
					OnPointer: state.Pointer, OnKey: state.Key, OnScroll: state.Scroll,
				}), canvas, headless.Options{Scale: 1})
				if err != nil {
					t.Fatal(err)
				}
				defer v.Close()
				if err = v.Rest(); err != nil {
					t.Fatal(err)
				}
				snap := v.Snapshot()
				if snap.Width != width || snap.Height != height {
					t.Fatalf("viewport mismatch %dx%d", snap.Width, snap.Height)
				}
				viewport, haveViewport := hitByIDSnapshot(snap.Hits, hitSettingsViewport)
				if haveViewport {
					pageWidth := min(settingsColumnMax, max(viewport.Bounds.Width-2*settingsPageMargin(viewport.Bounds.Width), 0))
					t.Logf("derived settings card width from actual viewport=%.1f", pageWidth)
				}
				t.Logf("viewport=%dx%d scale=1 settings viewport hit=%v %v; host count=%d, HTTP enabled=%t, selected mode=%v", snap.Width, snap.Height, haveViewport, viewport.Bounds, len(state.agentHostLabels()), state.ai.settings.mcpEnabled, state.ai.settings.agentMode)
				pad := state.Theme().Metrics.PadControlX
				overlaps := func(a, b gfx.Rect) bool {
					return a.X < b.X+b.Width && b.X < a.X+a.Width && a.Y < b.Y+b.Height && b.Y < a.Y+a.Height
				}
				for _, mode := range []gate.Mode{gate.ModeObserve, gate.ModeAsk, gate.ModeAllowAll} {
					label := state.aiAgentModeLabel(mode)
					hit, ok := settingsChoiceInHits(snap.Hits, label, true)
					if !ok {
						t.Errorf("missing stdio choice hit %q", label)
						continue
					}
					t.Logf("stdio choice %q hit=%v checked=%v disabled=%v pad=%v", label, hit.Bounds, hit.Checked, hit.Disabled, pad)
					matched := false
					for i, run := range snap.Texts {
						if run.Value != label || !overlaps(run.Bounds, hit.Bounds) {
							continue
						}
						natural := snap.TextWidths[i]
						t.Logf("  stdio raw %q bounds=%v natural=%.2f clip=%v hasClip=%v natural>hit=%t natural+pad>hit=%t", run.Value, run.Bounds, natural, run.ClipOf, run.HasClip, natural > hit.Bounds.Width+0.5, natural+2*pad > hit.Bounds.Width+0.5)
						matched = true
					}
					for _, drawn := range snap.Labels {
						if drawn.Value == label && overlaps(drawn.Bounds, hit.Bounds) {
							t.Logf("  stdio drawn %q bounds=%v clip=%v clipped=%v", drawn.Value, drawn.Bounds, drawn.Clip, drawn.Clipped)
						}
					}
					if !matched {
						t.Errorf("no matching raw text in stdio hit %q", label)
					}
				}
				selectHit, ok := hitByIDSnapshot(snap.Hits, hitAISetAgentHostsView)
				if !ok {
					t.Fatal("select-host button not painted")
				}
				t.Logf("host select %q bounds=%v disabled=%v", selectHit.Label, selectHit.Bounds, selectHit.Disabled)
				for _, label := range []string{m.AgentHostsNone, m.AgentHostsFollow, m.AgentHostsAll} {
					hit, ok := settingsChoiceInHits(snap.Hits, label, true)
					if !ok {
						t.Errorf("missing host scope choice %q", label)
						continue
					}
					t.Logf("host scope %q bounds=%v checked=%v", label, hit.Bounds, hit.Checked)
				}
				scopeTop, nextTop := float32(-1), float32(height)
				for _, run := range snap.Texts {
					if run.Value == m.MCPSecScope {
						scopeTop = run.Bounds.Y
						t.Logf("scope section %q bounds=%v", run.Value, run.Bounds)
					}
				}
				if scopeTop < 0 {
					t.Fatal("scope group heading not painted")
				}
				for _, run := range snap.Texts {
					if (run.Value == m.AgentTransfer || run.Value == m.MCPSecService) && run.Bounds.Y > scopeTop {
						nextTop = min(nextTop, run.Bounds.Y)
					}
				}
				if nextTop <= scopeTop || nextTop == float32(height) {
					t.Log("scope end inferred from viewport; transfer label may be clipped")
				}
				titleFound := false
				t.Logf("expected host title=%q; count description=%q; region Y %.1f..%.1f", m.AgentHosts, fmt.Sprintf(m.AgentHostsCountFmt, 1), scopeTop, nextTop)
				for i, run := range snap.Texts {
					if run.Bounds.Y <= scopeTop || run.Bounds.Y >= nextTop {
						continue
					}
					if run.Value == m.AgentHosts {
						titleFound = true
					}
					if run.Value == "" {
						continue
					}
					t.Logf("  scope raw %q runes=%d bounds=%v natural=%.2f clip=%v hasClip=%t", run.Value, utf8.RuneCountInString(run.Value), run.Bounds, snap.TextWidths[i], run.ClipOf, run.HasClip)
				}
				t.Logf("full raw host title observed=%t", titleFound)
				for _, drawn := range snap.Labels {
					if drawn.Bounds.Y <= scopeTop || drawn.Bounds.Y >= nextTop || drawn.Value == "" {
						continue
					}
					t.Logf("  scope drawn %q bounds=%v clip=%v clipped=%t", drawn.Value, drawn.Bounds, drawn.Clip, drawn.Clipped)
				}
				if out := os.Getenv("MOTTY_LAYOUT_OUT"); out != "" {
					if err := v.Screenshot(filepath.Join(out, name+".png")); err != nil {
						t.Errorf("screenshot: %v", err)
					}
				}
				if len(world.configs) != 0 || len(state.sessions) != 0 || state.ai.settings.mcpEnabled || state.ai.settings.agentMode != gate.ModeAllowAll || !state.agentHosts[hostID] || len(state.agentHosts) != 1 {
					t.Fatal("layout fixture unexpectedly changed connection/service/host state")
				}
				t.Log("zero SSH dials/sessions, HTTP service stays disabled; no mode/host control was activated")
			})
		}
	}
}

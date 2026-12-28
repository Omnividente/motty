package workbench

import (
	"context"
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"motty/internal/ai/agent"
	"motty/internal/ai/gate"
	"motty/internal/ai/llm"
	"motty/internal/ai/store"
	"motty/internal/ai/tools"
	"motty/internal/i18n"
)

// These bytes are independently asserted by the pure JSONL parser fixture
// in internal/ai/cli. Raw external detail is synthetic and nonsensitive.
const cursorLocaleRaw = "Blocked by Cursor CLI before reaching Motty (rejected; server=matched, tool=list_sessions): synthetic opaque detail: x%_42"

// The only provider is this in-memory event double. Its ordinary Stream path
// is forbidden; it does not invoke the application tool callback, request
// permission, spawn a process, or use a network/account.
type cursorLocaleEventProvider struct {
	t          *testing.T
	diagnostic string
	runs       int
}

func (*cursorLocaleEventProvider) Models(context.Context) ([]llm.ModelInfo, error) { return nil, nil }
func (p *cursorLocaleEventProvider) Stream(context.Context, llm.Request) (<-chan llm.Event, error) {
	p.t.Fatal("unexpected Stream")
	return nil, nil
}
func (p *cursorLocaleEventProvider) RunSession(_ context.Context, req llm.Request, _ func(context.Context, llm.ToolCall) gate.Result, emit func(llm.Event)) error {
	p.runs++
	if len(req.Tools) != 0 {
		p.t.Fatal("fake session must not offer tools")
	}
	emit(llm.Event{Kind: llm.EventToolBlocked, ToolCall: &llm.ToolCall{Name: tools.NameListSessions, Arguments: "{}"}, Text: p.diagnostic})
	emit(llm.Event{Kind: llm.EventText, Text: "Synthetic answer."})
	emit(llm.Event{Kind: llm.EventDone})
	return nil
}

func cursorLocaleDrawnLabel(snap app.Snapshot, value string) bool {
	for _, label := range snap.Labels {
		if label.Value == value {
			return true
		}
	}
	return false
}

// Read actual renderer labels, not catalog values or the hit's accessible
// text. The tool card's UI text uses a mono face, not the terminal grid's
// Label.Mono flag. A wrapped phrase may be split over several drawn labels;
// compare the semantic sequence ignoring whitespace at wrap boundaries. The
// separate output-hit/source/copy assertions preserve exact diagnostic bytes.
func cursorLocaleCompact(value string) string { return strings.Join(strings.Fields(value), "") }

func cursorLocaleOutputLabels(snap app.Snapshot, want string) []string {
	target := cursorLocaleCompact(want)
	for start := range snap.Labels {
		var got string
		var lines []string
		for i := start; i < len(snap.Labels); i++ {
			current := snap.Labels[i].Value
			got += cursorLocaleCompact(current)
			if !strings.HasPrefix(target, got) {
				break
			}
			lines = append(lines, current)
			if got == target {
				return lines
			}
		}
	}
	return nil
}

// Observation, not a patch or a fabricated failing fixture: all four locales
// actually paint their own status and controls, yet the complete app-owned
// English origin stays in the opaque tool output. Preserve those diagnostic
// bytes, clipboard, and history policy as positive controls.
func TestCursorBlockedCardLocaleSynthetic(t *testing.T) {
	for _, loc := range []struct {
		language i18n.Language
		status   string
	}{
		{i18n.English, "Declined"}, {i18n.Russian, "Отклонено"}, {i18n.Chinese, "已拒绝"}, {i18n.TraditionalChinese, "已拒絕"},
	} {
		t.Run(loc.language.String(), func(t *testing.T) {
			for _, scenario := range []struct{ name, supplied, actual string }{
				{"cursor", cursorLocaleRaw, cursorLocaleRaw},
				{"blank-cli-fallback", "", "Blocked by CLI before reaching Motty"},
			} {
				t.Run(scenario.name, func(t *testing.T) {
					state, _ := panelState(t, nil) // stock isolated fake shell and temporary DB only
					withModel(t, state)            // synthetic DB row, never the network/provider
					state.setLanguage(loc.language)
					state.setAIPanelOpen(true)
					state.ai.settings.keepHistory = true
					const question = "Synthetic question."
					run := &aiRun{open: -1, cancel: func() {}, providerKind: store.KindCursorCLI}
					state.ai.run = run
					state.aiAppendQuestion(question, "", "")
					state.ai.items[0].sentRun = run
					provider := &cursorLocaleEventProvider{t: t, diagnostic: scenario.supplied}
					var events []agent.Event
					msgs, err := agent.Run(t.Context(), agent.Config{Provider: provider, Model: "fixture", NoTools: true, Mode: agent.ModeAsk, MaxSteps: 1, RedactToolResults: true}, nil, question, func(event agent.Event) {
						events = append(events, event)
						state.aiEvent(run, event)
					})
					if err != nil || provider.runs != 1 {
						t.Fatalf("synthetic run error=%v calls=%d", err, provider.runs)
					}
					if len(events) != 4 || events[0].Kind != agent.EventToolStart || events[1].Kind != agent.EventToolDone || !events[1].Result.Denied || !events[1].Result.IsError || events[1].Result.Text != scenario.actual || events[0].Call.ID != "cli_blocked_1" || (events[1].Call.ID != events[0].Call.ID || events[1].Call.Name != events[0].Call.Name || len(events[1].Call.ExtraContent) != 0) || events[1].Call.Arguments != "{}" || events[1].Step != 1 || events[3].Kind != agent.EventDone || events[3].Step != 1 {
						t.Fatalf("unexpected synthetic emitted event sequence: %+v", events)
					}
					if len(msgs) != 2 || msgs[0].Role != llm.RoleUser || msgs[0].Text != question || msgs[1].Role != llm.RoleAssistant || msgs[1].Text != "Synthetic answer." || len(msgs[1].ToolCalls) != 0 {
						t.Fatalf("blocked card entered model history: %+v", msgs)
					}
					state.aiFinished(run, msgs, err)
					state.settleAIHistory()
					if len(state.ai.items) != 3 || state.ai.items[1].kind != aiTool || state.ai.items[1].status != aiToolDenied || state.ai.items[1].result != scenario.actual || len(state.ai.approvals) != 0 || state.ai.run != nil {
						t.Fatal("unexpected card or approval/run state")
					}
					db, err := state.aiStore()
					if err != nil {
						t.Fatal(err)
					}
					persisted, err := db.Messages(state.ai.conv)
					if err != nil || state.ai.conv <= 0 || len(persisted) != 2 || persisted[0].Role != string(llm.RoleUser) || persisted[0].Text != question || persisted[1].Role != string(llm.RoleAssistant) || persisted[1].Text != "Synthetic answer." || len(persisted[1].ToolJSON) != 0 {
						t.Fatalf("unexpected synthetic persisted messages (error=%v): %+v", err, persisted)
					}
					var copied string
					state.options.SetClipboardText = func(value string) error { copied = value; return nil }
					view := openWorkbenchHeadless(t, state)
					collapsed := sessionHit(t, view, hitAIRows.At(1))
					m := state.messages.AIPanel
					if collapsed.Expanded || collapsed.Value != loc.status || collapsed.Hint != m.ShowOutput || !cursorLocaleDrawnLabel(view.Snapshot(), loc.status) || !cursorLocaleDrawnLabel(view.Snapshot(), m.ShowOutput) {
						t.Fatalf("collapsed card status/controls not drawn: status=%q value=%q hint=%q", loc.status, collapsed.Value, collapsed.Hint)
					}
					t.Logf("collapsed actual status=%q, show=%q; cached raw preview=%q (visually ellipsized as needed)", loc.status, collapsed.Hint, state.ai.panel.rows[1].excerpt)
					clickRectCenter(t, view, collapsed.Bounds)
					expanded := sessionHit(t, view, hitAIRows.At(1))
					output := sessionHit(t, view, hitAIToolOutputText.At(1))
					if !expanded.Expanded || expanded.Value != loc.status || expanded.Hint != m.HideOutput || !cursorLocaleDrawnLabel(view.Snapshot(), loc.status) || !cursorLocaleDrawnLabel(view.Snapshot(), m.HideOutput) || output.Label != scenario.actual {
						t.Fatalf("expanded card status/controls/output mismatch: status=%q hint=%q", expanded.Value, expanded.Hint)
					}
					lines := cursorLocaleOutputLabels(view.Snapshot(), scenario.actual)
					if cursorLocaleCompact(strings.Join(lines, "")) != cursorLocaleCompact(scenario.actual) {
						t.Fatalf("drawn diagnostic lines=%q want %q", lines, scenario.actual)
					}
					t.Logf("expanded actual status=%q hide=%q raw drawn lines=%q", loc.status, expanded.Hint, lines)
					clickRectCenter(t, view, sessionHit(t, view, hitAIToolOutputCopy.At(1)).Bounds)
					if copied != scenario.actual || state.ai.items[1].result != scenario.actual || state.ai.panel.rows[1].copyOutput != scenario.actual || len(state.ai.approvals) != 0 {
						t.Fatal("raw diagnostic/copy or approval state changed")
					}
					clickRectCenter(t, view, sessionHit(t, view, hitAIRows.At(1)).Bounds)
					if sessionHit(t, view, hitAIRows.At(1)).Expanded {
						t.Fatal("card did not collapse")
					}
					t.Log("byte-exact synthetic output/copy, no approval, step/history controls PASS; two persisted user/assistant messages only")
				})
			}
		})
	}
}

// An ordinary denied tool card may contain any opaque output, even the same
// bytes as this app's diagnostic. A future localized summary must rely on
// explicit event metadata, not on inspecting the returned string.
func TestOrdinaryDeniedCardIdenticalOpaqueOutputSynthetic(t *testing.T) {
	state, _ := panelState(t, nil)
	withModel(t, state)
	state.setLanguage(i18n.Russian)
	run := &aiRun{open: -1, cancel: func() {}}
	state.ai.run = run
	call := llm.ToolCall{ID: "ordinary_fixture", Name: tools.NameListSessions, Arguments: "{}"}
	state.aiEvent(run, agent.Event{Kind: agent.EventToolStart, Call: call})
	state.aiEvent(run, agent.Event{Kind: agent.EventToolDone, Call: call, Result: gate.Result{Text: cursorLocaleRaw, Denied: true, IsError: true}})
	state.ai.run = nil
	state.setAIPanelOpen(true)
	if len(state.ai.items) != 1 || state.ai.items[0].status != aiToolDenied || state.ai.items[0].result != cursorLocaleRaw || len(state.ai.approvals) != 0 {
		t.Fatal("unexpected ordinary synthetic event state")
	}
	view := openWorkbenchHeadless(t, state)
	clickRectCenter(t, view, sessionHit(t, view, hitAIRows.At(0)).Bounds)
	output := sessionHit(t, view, hitAIToolOutputText.At(0))
	lines := cursorLocaleOutputLabels(view.Snapshot(), cursorLocaleRaw)
	if cursorLocaleCompact(strings.Join(lines, "")) != cursorLocaleCompact(cursorLocaleRaw) || output.Label != cursorLocaleRaw || !cursorLocaleDrawnLabel(view.Snapshot(), "Отклонено") {
		t.Fatalf("ordinary opaque output changed: %q", lines)
	}
	t.Logf("ordinary denial with identical opaque result drawn unmodified, lines=%q; not a provider-origin assertion", lines)
}

package cli

import (
	"testing"

	"motty/internal/ai/llm"
)

// Freeze the exact synthetic JSONL parser output handed to the independent
// workbench fixture. No external process, provider account or tool is used.
func TestCursorBlockedCardLocaleExactSyntheticParser(t *testing.T) {
	parser := newSessionParser("cursor-cli", "motty_fixture")
	const line = `{"type":"tool_call","subtype":"completed","call_id":"fixture","tool_call":{"mcpToolCall":{"args":{"toolName":"list_sessions","providerIdentifier":"motty_fixture"},"result":{"rejected":{"reason":"synthetic opaque detail: x%_42"}}}}}`
	const want = "Blocked by Cursor CLI before reaching Motty (rejected; server=matched, tool=list_sessions): synthetic opaque detail: x%_42"
	events, err := parser.line([]byte(line))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Kind != llm.EventToolBlocked || events[0].ToolCall == nil || events[0].ToolCall.Name != "list_sessions" || events[0].ToolCall.Arguments != "{}" || events[0].Text != want {
		t.Fatalf("unexpected synthetic parser event: %+v", events)
	}
	t.Logf("exact synthetic parser diagnostic: %q", events[0].Text)
}

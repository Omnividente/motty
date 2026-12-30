package workbench

import (
	"testing"

	"motty/internal/ai/llm"
	"motty/internal/ai/store"
	"motty/internal/i18n"
)

// A saved conversation with a resident live representation must appear once,
// even when only older stored text matches and the live content does not.
// Exercise actual history field/paint and a superseding query, no provider.
func TestAIHistoryUnicodeReviewDedupAndSupersede(t *testing.T) {
	s, _ := panelState(t, nil)
	s.setLanguage(i18n.Russian)
	s.setAIPanelOpen(true)
	db, err := s.aiStore()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := db.CreateConversation("Stored resident", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.AppendMessage(saved.ID, store.StoredMessage{Role: string(llm.RoleAssistant), Text: "Проверка Ё stored old body"}); err != nil {
		t.Fatal(err)
	}
	lit, err := db.CreateConversation("Literal result", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.AppendMessage(lit.ID, store.StoredMessage{Role: string(llm.RoleAssistant), Text: `100%_done \path`}); err != nil {
		t.Fatal(err)
	}
	for range aiMaxHistory {
		if _, err = db.CreateConversation("Recent filler", ""); err != nil {
			t.Fatal(err)
		}
	}
	live := &aiConversation{conv: saved.ID, convTitle: "Resident live copy", items: []aiItem{{kind: aiAssistant, text: "later nonmatching text"}}}
	s.ai.background = append(s.ai.background, live)
	if s.ai.byID(saved.ID) != live || live.matchesHistory("проверка") || live.matchesHistory("ё") {
		t.Fatal("resident fixture precondition")
	}
	const draft = "synthetic unsent draft"
	s.ai.input.Insert(draft)
	s.toggleAIHistory()
	p := &s.ai.panel
	paintAt(s, panelWide)
	filter := func(q string) {
		t.Helper()
		p.historySearch.input.field.SetText(q)
		paintAt(s, panelWide)
		pumpUntil(t, s, "history query "+q, func() bool { return p.historySearch.cancel == nil })
	}
	for _, q := range []string{"Проверка", "проверка", "Ё", "ё"} {
		t.Run(q, func(t *testing.T) {
			filter(q)
			canvas, _ := paintAt(s, panelWide)
			rows := s.ai.conversations
			if len(rows) != 1 {
				t.Errorf("resident saved/live query %q got %d rows, want one", q, len(rows))
				return
			}
			if rows[0].id() != saved.ID || rows[0].live != live {
				t.Errorf("wrong identity %v", rows[0])
				return
			}
			hit, ok := hitByID(canvas, hitAIHistoryOpen.At(0))
			if !ok || hit.Label != live.convTitle {
				t.Errorf("incorrect painted resident row %q %v", hit.Label, ok)
			}
			t.Logf("query %q returned one deduplicated resident ID=%d", q, saved.ID)
		})
	}
	t.Run("supersede-query", func(t *testing.T) {
		// Replace a pending query before draining its result, as stock UI does.
		p.historySearch.input.field.SetText("Recent")
		paintAt(s, panelWide)
		filter(`100%_done \path`)
		canvas, _ := paintAt(s, panelWide)
		rows := s.ai.conversations
		if len(rows) != 1 || rows[0].id() != lit.ID || rows[0].live != nil {
			t.Fatalf("superseded query result %v", rows)
		}
		hit, ok := hitByID(canvas, hitAIHistoryOpen.At(0))
		if !ok || hit.Label != "Literal result" || p.historySearch.query != `100%_done \path` || s.ai.input.String() != draft {
			t.Fatal("superseded query/paint/draft invariant")
		}
		t.Log("earlier Recent query replaced; only exact literal row painted, unsent draft unchanged")
	})
}

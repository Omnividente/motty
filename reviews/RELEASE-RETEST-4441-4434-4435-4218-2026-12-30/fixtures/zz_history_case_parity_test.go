package workbench

import (
	"slices"
	"testing"

	"motty/internal/ai/llm"
	"motty/internal/ai/store"
	"motty/internal/i18n"
)

// Uses the same temporary real SQLite store and fake shell as the shipped
// TestAIHistorySearchFindsOlderMessagesAndLiveConversations. No provider, real
// conversation, credentials, SSH connection or real host is involved.
func TestAIHistoryCaseParitySynthetic(t *testing.T) {
	s, _ := panelState(t, nil)
	s.setLanguage(i18n.Russian)
	s.setAIPanelOpen(true)
	db, err := s.aiStore()
	if err != nil {
		t.Fatal(err)
	}

	const needle = `Проверка ASCII Ё 1%_\`
	const savedTitle = needle + " A"
	const savedBodyTitle = "Saved B"
	const liveTitle = needle + " C"
	const liveBodyTitle = "Live D"
	body, err := db.CreateConversation(savedBodyTitle, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AppendMessage(body.ID, store.StoredMessage{
		Role: string(llm.RoleAssistant), Text: needle,
	}); err != nil {
		t.Fatal(err)
	}
	title, err := db.CreateConversation(savedTitle, "")
	if err != nil {
		t.Fatal(err)
	}
	// Both saved matches precede the recent slice in the store's exact order.
	for range aiMaxHistory {
		if _, err := db.CreateConversation("Recent filler", ""); err != nil {
			t.Fatal(err)
		}
	}
	recent, err := db.Conversations("", aiMaxHistory)
	if err != nil || len(recent) != aiMaxHistory {
		t.Fatalf("recent slice control count=%d err=%v", len(recent), err)
	}
	for _, row := range recent {
		if row.ID == body.ID || row.ID == title.ID {
			t.Fatalf("old fixture unexpectedly in recent slice: %d", row.ID)
		}
	}

	liveT := &aiConversation{convTitle: liveTitle}
	liveB := &aiConversation{convTitle: liveBodyTitle, items: []aiItem{{kind: aiAssistant, text: needle}}}
	s.ai.background = append(s.ai.background, liveT, liveB)
	if s.ai.byID(title.ID) != nil || s.ai.byID(body.ID) != nil ||
		s.ai.selected == liveT || s.ai.selected == liveB {
		t.Fatal("saved-only/live fixture identities are not distinct")
	}
	type expectation struct {
		name, title string
		id          int64
		live        *aiConversation
	}
	expected := []expectation{
		{"stored_title", savedTitle, title.ID, nil},
		{"stored_body_outside_limit", savedBodyTitle, body.ID, nil},
		{"live_title", liveTitle, 0, liveT},
		{"live_body", liveBodyTitle, 0, liveB},
	}

	const draft = "synthetic unsent draft"
	s.ai.input.Insert(draft)
	s.toggleAIHistory()
	p := &s.ai.panel
	canvas, _ := paintAt(s, panelWide)
	if _, ok := hitByID(canvas, hitAIHistorySearch); !ok ||
		s.messages.AIPanel.HistorySearch != "Поиск по названию или сообщениям" {
		t.Fatalf("Russian global history search unavailable: %q", s.messages.AIPanel.HistorySearch)
	}

	for _, test := range []struct {
		name, query string
		match       bool
	}{
		{"exact_cyrillic", "Проверка", true},
		{"folded_ascii", "ascii", true},
		{"folded_cyrillic", "проверка", true},
		{"exact_yo", "Ё", true},
		{"folded_yo", "ё", true},
		{"literal_percent", "%", true},
		{"literal_underscore", "_", true},
		{"literal_backslash", `\`, true},
		{"literal_combination", `1%_\`, true},
		{"no_match", "zz-no-such-fixture", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			p.historySearch.input.field.SetText(test.query)
			paintAt(s, panelWide)
			pumpUntil(t, s, "global history "+test.query, func() bool {
				return p.historySearch.cancel == nil
			})
			if !p.history || p.find.open || p.historySearch.query != test.query ||
				s.ai.input.String() != draft {
				t.Fatalf("history/filter/draft control failed: history=%t find=%t query=%q draft=%q", p.history, p.find.open, p.historySearch.query, s.ai.input.String())
			}
			// Read only the same synthetic store, to locate backend omission.
			dbRows, err := db.Conversations(test.query, aiMaxHistory)
			if err != nil {
				t.Fatal(err)
			}
			dbIDs := make([]int64, 0, len(dbRows))
			for _, row := range dbRows {
				dbIDs = append(dbIDs, row.ID)
			}
			canvas, _ := paintAt(s, panelWide)
			actual := make(map[string]bool)
			for i, row := range s.ai.conversations {
				hit, ok := hitByID(canvas, hitAIHistoryOpen.At(i))
				if !ok || hit.Label != row.Title {
					t.Fatalf("filtered row not actionable after production paint: index=%d label=%q want=%q found=%t", i, hit.Label, row.Title, ok)
				}
				valid := false
				for _, exp := range expected {
					if row.Title == exp.title && row.id() == exp.id && row.live == exp.live {
						if actual[exp.name] {
							t.Fatalf("duplicate rendered row %s", exp.name)
						}
						actual[exp.name] = true
						valid = true
						break
					}
				}
				if !valid {
					t.Fatalf("unexpected synthetic row %q id=%d", row.Title, row.id())
				}
			}
			t.Logf("query=%q backend IDs=%v rendered names=%v", test.query, dbIDs, actual)
			if !test.match {
				if len(actual) != 0 || len(dbIDs) != 0 {
					t.Fatal("nonmatching filter included results")
				}
				return
			}
			for _, exp := range expected {
				t.Run(exp.name, func(t *testing.T) {
					if exp.live == nil && !slices.Contains(dbIDs, exp.id) {
						t.Errorf("saved %s not found by search", exp.name)
					}
					if !actual[exp.name] {
						t.Errorf("matching %s missing from painted global history", exp.name)
					}
				})
			}
		})
	}

	// No query opens a chat, consumes the draft or changes the matching texts.
	msgs, err := db.Messages(body.ID)
	if err != nil || len(msgs) != 1 || msgs[0].Text != needle {
		t.Fatalf("stored synthetic message changed: err=%v count=%d", err, len(msgs))
	}
}

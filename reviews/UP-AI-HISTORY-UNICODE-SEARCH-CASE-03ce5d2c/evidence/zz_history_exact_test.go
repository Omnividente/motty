package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// Synthetic independent fixture; both exact revisions execute identical tests.
// Seed old title-only, body-only, duplicated title/body and same-time matches,
// literal punctuation with decoys, and 55 newer nonmatching filler rows.
func reviewHistorySeed(t *testing.T, s *Store) (saved, literal []int64, bodyID int64) {
	t.Helper()
	makeRow := func(title string, updated int64, msgs ...string) int64 {
		t.Helper()
		c, err := s.CreateConversation(title, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range msgs {
			if _, err = s.AppendMessage(c.ID, StoredMessage{Role: "assistant", Text: m}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err = s.Executor().Exec(`UPDATE conversations SET updated=? WHERE id=?`, updated, c.ID); err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	title := makeRow("Проверка ASCII Ё Title", 10)
	bodyID = makeRow("Older body", 20, "Проверка ASCII Ё body", "Проверка Ё duplicate message")
	both := makeRow("Проверка ASCII Ё both", 30, "Проверка ASCII Ё duplicate title/body")
	tie := makeRow("Проверка ASCII Ё tie-high", 30)
	literalID := makeRow(`100%_done \path`, 40, `body 100%_done \path`)
	makeRow("100abdone path", 45, "decoy 100abdone path")
	for i := 0; i < 55; i++ {
		makeRow(fmt.Sprintf("Recent filler %02d", i), 100+int64(i), "unrelated newer message")
	}
	return []int64{tie, both, bodyID, title}, []int64{literalID}, bodyID
}

func reviewHistoryMatrix(t *testing.T, s *Store, saved, literal []int64, bodyID int64) {
	t.Helper()
	recent, err := s.Conversations("", 50)
	if err != nil || len(recent) != 50 {
		t.Fatalf("recent control %d %v", len(recent), err)
	}
	for _, r := range recent {
		if slices.Contains(saved, r.ID) || slices.Contains(literal, r.ID) {
			t.Fatal("old match leaked into recent cap")
		}
	}
	tests := []struct {
		name, query string
		limit       int
		want        []int64
	}{
		{"exact-cyrillic", "Проверка", 50, saved}, {"lower-cyrillic", "проверка", 50, saved},
		{"exact-yo", "Ё", 50, saved}, {"lower-yo", "ё", 50, saved},
		{"exact-ascii", "ASCII", 50, saved}, {"lower-ascii", "ascii", 50, saved},
		{"after-filter-limit", "проверка", 2, saved[:2]},
		{"literal-percent", "%", 50, literal}, {"literal-underscore", "_", 50, literal},
		{"literal-backslash", `\`, 50, literal}, {"literal-combination", `100%_done \path`, 50, literal},
		{"literal-nomatch", "%_not-present", 50, nil}, {"no-match", "zz-no-such-fixture", 50, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := s.ConversationsContext(context.Background(), tc.query, tc.limit)
			ids := make([]int64, 0, len(got))
			for _, c := range got {
				ids = append(ids, c.ID)
			}
			t.Logf("query=%q limit=%d got=%v want=%v err=%v", tc.query, tc.limit, ids, tc.want, err)
			if err != nil || !slices.Equal(ids, tc.want) {
				t.Errorf("literal Unicode search parity/order: got %v want %v err %v", ids, tc.want, err)
			}
		})
	}
	t.Run("cancel-and-reuse", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := s.ConversationsContext(ctx, "проверка", 50); !errors.Is(err, context.Canceled) {
			t.Errorf("pre-cancel error=%v", err)
		}
		got, err := s.Conversations("ASCII", 2)
		if err != nil || len(got) != 2 || got[0].ID != saved[0] || got[1].ID != saved[1] {
			t.Errorf("subsequent query got %v err %v", got, err)
		}
	})
	t.Run("data-unchanged", func(t *testing.T) {
		// The narrow openReadOnly handle intentionally has no prepared Messages
		// statement. Read the same synthetic row directly through its own SQL
		// executor, without touching or initializing/migrating the file.
		rows, err := s.Executor().Query(`SELECT text FROM messages WHERE conversation_id=? ORDER BY id`, bodyID)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var msgs []string
		for rows.Next() {
			var m string
			if err := rows.Scan(&m); err != nil {
				t.Fatal(err)
			}
			msgs = append(msgs, m)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(msgs, []string{"Проверка ASCII Ё body", "Проверка Ё duplicate message"}) {
			t.Errorf("synthetic stored text changed %v", msgs)
		}
	})
}

func TestHistoryUnicodeReviewNative(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("native only")
	}
	path := filepath.Join(t.TempDir(), "synthetic-ai.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	saved, literal, body := reviewHistorySeed(t, s)
	t.Run("rw", func(t *testing.T) { reviewHistoryMatrix(t, s, saved, literal, body) })
	t.Run("waiting-query-cancel", func(t *testing.T) {
		tx, err := s.Executor().BeginTx(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 1)
		prior := s.Executor().Stats().WaitCount
		go func() { _, err := s.ConversationsContext(ctx, "ASCII", 50); done <- err }()
		// Observe database/sql waiting for the store's sole connection rather
		// than rely on a fast query finishing before cancellation.
		start := time.Now()
		for s.Executor().Stats().WaitCount == prior && time.Since(start) < time.Second {
			time.Sleep(time.Millisecond)
		}
		if s.Executor().Stats().WaitCount == prior {
			t.Fatal("no blocked query observed")
		}
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("blocked query cancellation=%v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("blocked query did not cancel")
		}
	})
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	ro, err := openReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	t.Run("read-only", func(t *testing.T) { reviewHistoryMatrix(t, ro, saved, literal, body) })
	t.Run("private-driver-scope", func(t *testing.T) {
		ordinary, err := sql.Open("sqlite", ":memory:")
		if err != nil {
			t.Fatal(err)
		}
		defer ordinary.Close()
		var got int
		if err = ordinary.QueryRow(`SELECT 1`).Scan(&got); err != nil || got != 1 {
			t.Fatalf("ordinary driver unusable: %v", err)
		}
		if err = ordinary.QueryRow(`SELECT motty_ai_contains('П','п')`).Scan(&got); err == nil || !strings.Contains(strings.ToLower(err.Error()), "no such function") {
			t.Errorf("private function leaked to ordinary SQLite: %v", err)
		}
		t.Log("ordinary SQLite still works; custom function absent")
	})
}

// Bounded and deterministic long-text workloads, one store per message size.
// 64 conversations × 4 messages, each 4 or 64 KiB, mixed uppercase Cyrillic
// and ASCII. Exact byte lengths; one ASCII marker late in the last message;
// identical result count on base/head. Timed phase does no seeding/writes.
func BenchmarkHistoryUnicodeLongMessages(b *testing.B) {
	for _, size := range []int{4 << 10, 64 << 10} {
		b.Run(fmt.Sprintf("%dKiB", size>>10), func(b *testing.B) {
			s, err := Open(filepath.Join(b.TempDir(), "synthetic-long.db"))
			if err != nil {
				b.Fatal(err)
			}
			defer s.Close()
			const seed = "ПРОВЕРКА ASCII Ё "
			marker := " tail-match"
			raw := strings.Repeat(seed, (size-len(marker))/len(seed))
			body := raw + strings.Repeat("X", size-len(marker)-len(raw)) + strings.Repeat(" ", len(marker))
			hitBody := body[:len(body)-len(marker)] + marker
			if len(body) != size || len(hitBody) != size {
				b.Fatal("seed size")
			}
			var hitID int64
			for i := 0; i < 64; i++ {
				c, err := s.CreateConversation(fmt.Sprintf("synthetic %02d", i), "")
				if err != nil {
					b.Fatal(err)
				}
				for j := 0; j < 4; j++ {
					m := body
					if i == 63 && j == 3 {
						m = hitBody
						hitID = c.ID
					}
					if _, err = s.AppendMessage(c.ID, StoredMessage{Role: "assistant", Text: m}); err != nil {
						b.Fatal(err)
					}
				}
			}
			for _, tc := range []struct {
				name, query string
				want        int
			}{{"hit-tail", "tail-match", 1}, {"no-hit", "missing-needle", 0}} {
				b.Run(tc.name, func(b *testing.B) {
					got, err := s.Conversations(tc.query, 50)
					if err != nil || len(got) != tc.want || (tc.want == 1 && got[0].ID != hitID) {
						b.Fatal("benchmark result precondition", len(got), err)
					}
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						got, err = s.Conversations(tc.query, 50)
						if err != nil || len(got) != tc.want {
							b.Fatalf("benchmark result %d %v", len(got), err)
						}
					}
				})
			}
		})
	}
}

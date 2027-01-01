package workbench

import (
	"motty/internal/completion"
	"testing"
)

// Pure scope controls, not user-event or UI observations. Unknown/mixed rows
// must not gain the pending-directory batch behavior of this candidate.
func TestIndependentSiblingBatchScope(t *testing.T) {
	dir := func(s string) completion.Candidate {
		return completion.Candidate{Text: s, Insert: s, Kind: completion.KindPath, Dir: true}
	}
	dirs := []completion.Candidate{dir("А/"), dir("Б/"), dir("В/")}
	for _, tc := range []struct {
		name                       string
		rows                       []completion.Candidate
		start, pending, want, left int
	}{
		{"nonzero_position", dirs, 1, 5, 0, 0},
		{"none_held", dirs, 1, 0, 1, 0},
		{"only_one", dirs[:1], 0, 2, 0, 2},
		{"mixed_file", []completion.Candidate{dirs[0], {Kind: completion.KindPath, Text: "Итог.txt", Insert: "Итог.txt"}}, 0, 3, 0, 3},
		{"mixed_history", []completion.Candidate{dirs[0], {Text: "pwd", Insert: "pwd", FromHistory: true, ReplaceLine: true}}, 0, 2, 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			list := completionPopup{candidates: tc.rows, chainTabs: tc.pending}
			got := list.coalesceDirectoryTabs(tc.start, "cd Проекты/")
			if got != tc.want || list.chainTabs != tc.left {
				t.Fatalf("index/residual=%d/%d want=%d/%d", got, list.chainTabs, tc.want, tc.left)
			}
			t.Logf("SCOPE %s initial-index=%d remaining-Tabs=%d result-index=%d remaining-after-helper=%d", tc.name, tc.start, tc.pending, got, list.chainTabs)
		})
	}
}

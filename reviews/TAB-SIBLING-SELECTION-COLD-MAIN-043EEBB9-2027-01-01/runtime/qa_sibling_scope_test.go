package workbench

import (
	"strings"
	"testing"

	"motty/internal/cmdhistory"
	"motty/internal/completion"
)

// Pure scope checks for the local candidate only. Ordinary event-handling,
// final shell-line and read-order tests are in qa_sibling_timing_test.go.
func TestQACoalescingScope(t *testing.T) {
	dir := func(s string) completion.Candidate {
		return completion.Candidate{Kind: completion.KindPath, Dir: true, Insert: s}
	}
	dirs := []completion.Candidate{dir("А/"), dir("Б/"), dir("В/")}
	for _, tc := range []struct {
		name                    string
		rows                    []completion.Candidate
		base                    string
		start, held, want, left int
	}{
		{"nonzero_selected_wrap", dirs, "cd ", 1, 4, 2, 0},
		{"full_cycle", dirs, "cd ", 2, 6, 2, 0},
		{"nothing_held", dirs, "cd ", 1, 0, 1, 0},
		{"one_directory", dirs[:1], "cd ", 0, 2, 0, 2},
		{"mixed_file", []completion.Candidate{dirs[0], {Kind: completion.KindPath, Insert: "note.txt"}}, "cd ", 0, 2, 0, 2},
		{"nonpath_row", []completion.Candidate{dirs[0], {Insert: "Другой/"}}, "cd ", 0, 2, 0, 2},
		{"replace_line", []completion.Candidate{dirs[0], {Kind: completion.KindPath, Insert: "Б/", ReplaceLine: true}}, "cd ", 0, 2, 0, 2},
		{"empty_loading_label", []completion.Candidate{dirs[0], {Kind: completion.KindPath}}, "cd ", 0, 2, 0, 2},
		{"too_long_combined", dirs, strings.Repeat("x", cmdhistory.MaxCommand), 0, 2, 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := completionPopup{candidates: tc.rows, chainTabs: tc.held}
			got := l.coalesceDirectoryTabs(tc.start, tc.base)
			if got != tc.want || l.chainTabs != tc.left {
				t.Fatalf("index,pending=%d,%d want %d,%d", got, l.chainTabs, tc.want, tc.left)
			}
		})
	}
}

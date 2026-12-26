//go:build darwin || windows || linux

package workbench

import (
	"os"
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/text"
	"motty/internal/i18n"
)

// Only a synthetic local file exists. Simulate an already loaded remote
// comparison (production result/active state after server read), and deliver
// edits to the real comparison text-input handler; no server or writes.
func TestProbeComparisonLimitLanguageRecovery(t *testing.T) {
	targets := []i18n.Language{i18n.English, i18n.Chinese, i18n.Russian}
	for _, target := range targets {
		t.Run(target.String(), func(t *testing.T) {
			for _, unrelated := range []bool{false, true} {
				name := "limit_recovery"
				if unrelated {
					name = "unrelated_notice_preserved"
				}
				t.Run(name, func(t *testing.T) {
					state, d, location := localConflictDocument(t, "server\n")
					state.setLanguage(i18n.English)
					d.local = false // loaded comparison state, no remote calls in this test
					d.editor = *text.NewEditor("mine\n")
					d.comparison = fileComparison{
						active: true, baseline: "server\n", computedValue: "mine\n", computedSet: true,
						result: components.DiffCodeLines("server\n", "mine\n"),
					}
					state.fileWindows.documents = map[string]*fileDocument{d.cacheKey: d}
					config := d.comparisonConfig()
					config.Width, config.Height = 1120, 760
					view, err := headless.Open(config, nil, headless.Options{Scale: 1})
					if err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { view.Close() })
					paint := func() string {
						t.Helper()
						if err := view.Resize(1120, 761); err != nil {
							t.Fatal(err)
						}
						if err := view.Resize(1120, 760); err != nil {
							t.Fatal(err)
						}
						if err := view.Rest(); err != nil {
							t.Fatal(err)
						}
						var parts []string
						for _, run := range view.Snapshot().Texts {
							parts = append(parts, run.Value)
						}
						return strings.Join(parts, "\n")
					}
					norm := func(s string) string { return strings.Join(strings.Fields(s), "") }
					has := func(hay, needle string) bool { return needle != "" && strings.Contains(norm(hay), norm(needle)) }
					replace := func(s string) {
						t.Helper()
						d.editor.SetSelection(text.Range{Start: 0, End: d.editor.RuneIndex(len(d.editor.String()))})
						input := d.comparisonTextInput(app.TextInputContext{ID: hitDocumentInput})
						if input == nil {
							t.Fatal("comparison input unavailable")
						}
						if _, err := input.OnEvent(app.TextEvent{Kind: app.TextPaste, Text: s}); err != nil {
							t.Fatal(err)
						}
						if d.editor.String() != s {
							t.Fatal("edit did not reach actual comparison input")
						}
					}
					old := state.messages.FileWindow.CompareLimit
					replace(strings.Repeat("x\n", fileDiffMaxLines+1))
					before := paint()
					if !d.comparison.oversized || d.problem != old || !has(before, old) {
						t.Fatalf("limit not established: oversized=%v problem=%q painted=%v", d.comparison.oversized, d.problem, has(before, old))
					}
					t.Logf("before language=%v active persistent notice=%q painted=%v", state.language, d.problem, has(before, old))
					if target != i18n.English {
						state.Click(hitSettings)
						clickSettingsChoice(t, state, state.settingsLanguageLabel(target))
						if state.language != target {
							t.Fatalf("settings click did not change language: %v", state.language)
						}
					}
					wanted := state.messages.FileWindow.CompareLimit
					after := paint()
					t.Logf("after switch language=%v expected=%q stored=%q expectedPainted=%v oldPainted=%v currentControls=%v", state.language, wanted, d.problem, has(after, wanted), has(after, old), has(after, state.messages.FileWindow.ReturnToEdit))
					if !has(after, state.messages.FileWindow.ReturnToEdit) {
						t.Fatal("comparison window was not repainted in current locale")
					}
					if target != i18n.English && (!has(after, wanted) || has(after, old)) {
						t.Error("active comparison warning retained previous locale")
					}
					if unrelated {
						d.problem = "synthetic unrelated refusal"
					}
					replace("mine\n")
					recovered := paint()
					t.Logf("recovery language=%v oversized=%v pending=%v problem=%q oldPainted=%v newPainted=%v", state.language, d.comparison.oversized, d.comparison.pending, d.problem, has(recovered, old), has(recovered, wanted))
					if d.comparison.oversized || d.comparison.pending {
						t.Fatal("comparison did not recover from size limit")
					}
					if unrelated {
						if d.problem != "synthetic unrelated refusal" || !has(recovered, d.problem) {
							t.Error("unrelated notice was cleared")
						}
					} else if d.problem != "" || has(recovered, old) || has(recovered, wanted) {
						t.Error("persistent size warning survived size recovery")
					}
					if raw, err := os.ReadFile(location); err != nil || string(raw) != "server\n" || d.editor.String() != "mine\n" {
						t.Fatalf("synthetic original or editor changed unexpectedly: %v", err)
					}
				})
			}
		})
	}
}

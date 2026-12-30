package workbench

import (
	"fmt"
	"testing"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"motty/internal/i18n"
)

// Exercise the adaptation's additional batch target in all locales. The
// stock fillSnippetSend path opens the production variable modal, then use
// actual painted cancel/submit. Batch loading must not submit any command or
// touch the terminal composer. Synthetic terminal and in-memory state only.
func TestSnippetBatchDraftLocaleSyntheticReview(t *testing.T) {
	for _, loc := range []struct {
		lang    i18n.Language
		replace string
	}{
		{i18n.English, "Replace draft"}, {i18n.Russian, "Заменить черновик"}, {i18n.Chinese, "替换草稿"}, {i18n.TraditionalChinese, "取代草稿"},
	} {
		for _, target := range []sendTarget{sendAll, sendChosen} {
			for _, draft := range []string{"", "left|right"} {
				name := "empty"
				if draft != "" {
					name = "filled"
				}
				t.Run(fmt.Sprintf("%s/target=%d/%s", loc.lang, target, name), func(t *testing.T) {
					state, world, _, shell := liveSession(t)
					state.setLanguage(loc.lang)
					state.commands.shown = true
					state.loadCommandDraft(state.composerSession(), "separate-composer-draft")
					composer := state.composerSession().term.draftField()
					const cmd = "echo {{port:22}}"
					state.snippets.list = []snippet{{Name: "Synthetic batch", Command: cmd}}
					state.refreshSnippets()
					sender := &state.snippetSend
					sender.target = target
					state.openSnippetPicker()
					if target == sendChosen {
						state.toggleSendSession(state.activeSessionID)
					}
					sender.field.SetText(draft)
					caret := 0
					if draft != "" {
						caret = 4
					}
					sender.input.SetSelection(text.Range{Start: caret, End: caret})
					keptTargets := state.sendTargets(nil)
					beforeDials, beforeShell := len(world.configs), shell.typed()
					state.fillSnippetSend(0)
					if state.modal != modalSnippetVariables || !state.snippetPrompt.fillSend {
						t.Fatal("batch variable dialog did not open")
					}
					driver := modalEventDriverSize(t, state, 1024, 700)
					mustPaint := func() {
						t.Helper()
						if err := driver.Paint(); err != nil {
							t.Fatal(err)
						}
					}
					clickLabel := func(label string) {
						t.Helper()
						mustPaint()
						snap := driver.Snapshot()
						var painted bool
						for _, r := range snap.Texts {
							if r.Value == label {
								painted = true
							}
						}
						if !painted {
							t.Fatalf("label %q not painted", label)
						}
						for _, h := range snap.Hits {
							if h.Label == label && !h.IsLabel && !h.Disabled && h.Bounds.Width > 0 {
								clickPaintedHit(t, driver, h.ID)
								mustPaint()
								return
							}
						}
						t.Fatalf("no actionable hit for %q", label)
					}
					want := state.messages.Tools.LoadDraft
					if draft != "" {
						want = loc.replace
					}
					if want == "" {
						t.Fatal("missing localized action")
					}
					mustPaint()
					var gotAction gfx.ID
					for _, h := range driver.Snapshot().Hits {
						if h.Label == want && !h.IsLabel && !h.Disabled && h.Bounds.Width > 0 {
							gotAction = h.ID
							break
						}
					}
					if gotAction.IsZero() {
						t.Fatalf("missing batch action %q", want)
					}
					// Cancel once, proving the prefilled field is untouched.
					clickLabel(state.messages.Cancel)
					if state.modal != modalCommandPalette || sender.input.String() != draft || sender.input.Selection() != (text.Range{Start: caret, End: caret}) {
						t.Fatal("cancel changed the batch draft or caret")
					}
					state.fillSnippetSend(0)
					clickLabel(want)
					if state.modal != modalCommandPalette || sender.input.String() != "echo 22" || sender.target != target || state.sendTargets(nil) != keptTargets || composer.Text() != "separate-composer-draft" || shell.typed() != beforeShell || len(world.configs) != beforeDials || state.snippets.list[0].Command != cmd {
						t.Fatal("batch label/whole-field replacement changed target, composer, snippet or shell")
					}
					t.Logf("actual label %q; cancel preserved draft, whole batch field now %q; target unchanged, no shell input/new dial", want, sender.input.String())
				})
			}
		}
	}
}

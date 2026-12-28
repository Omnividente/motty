package workbench

import (
	"fmt"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Only the pin fixture (present on newer main) supplies a pin action.
func TestSnippetDraftActionLocale(t *testing.T) { checkSnippetDraftActions(t, nil) }

func checkSnippetDraftActions(t *testing.T, pin func(*State) gfx.ID) {
	locales := []struct {
		lang    i18n.Language
		replace string
	}{
		{i18n.English, "Replace draft"}, {i18n.Russian, "Заменить черновик"},
		{i18n.Chinese, "替换草稿"}, {i18n.TraditionalChinese, "取代草稿"},
	}
	routes := []string{"menu", "run-cancel"}
	if pin != nil {
		routes = []string{"pin"}
	}
	const cmd = "echo {{port:22}}"
	for _, lc := range locales {
		for _, route := range routes {
			for _, draft := range []string{"left|right", ""} {
				name := "filled"
				if draft == "" {
					name = "empty"
				}
				t.Run(fmt.Sprintf("%s/%s/%s", lc.lang, route, name), func(t *testing.T) {
					state, world, _, shell := liveSession(t)
					state.setLanguage(lc.lang)
					state.commands.shown = true
					state.snippets.list = []snippet{{Name: "Example", Command: cmd}}
					state.refreshSnippets()
					if !state.commands.composer.open {
						state.toggleComposer()
					}
					chip := hitCommandsTag.At(0)
					if pin != nil {
						chip = pin(state)
					}
					field := state.composerSession().term.draftField()
					field.SetText(draft)
					caret := 0
					if draft != "" {
						caret = 4
					}
					field.Select(caret, caret)
					beforeDials, beforeShell := len(world.configs), shell.typed()
					drv := modalEventDriverSize(t, state, 1024, 700)
					must := func(err error) {
						t.Helper()
						if err != nil {
							t.Fatal(err)
						}
					}
					must(drv.Paint())
					if route == "menu" {
						b := hitOf(t, drv, chip).Bounds
						x, y := b.X+b.Width/2, b.Y+b.Height/2
						must(drv.Press(x, y, gfx.PointerButtonSecondary))
						must(drv.Release(x, y, gfx.PointerButtonSecondary))
						must(drv.Paint())
						row := sidebarMenuRow(t, drv, state.messages.Tools.EditAndRun)
						// The row carries the action's real localized label in its text primitives.
						visible := false
						for _, v := range drv.Snapshot().Texts {
							if v.Value == state.messages.Tools.EditAndRun {
								visible = true
							}
						}
						if !visible || row.Disabled {
							t.Fatal("localized Edit and run unavailable")
						}
						clickSidebarHit(t, drv, row)
					} else {
						clickPaintedHit(t, drv, chip)
					}
					must(drv.Paint())
					if state.modal != modalSnippetVariables {
						t.Fatal("expected variable prompt")
					}
					want := state.messages.Tools.LoadDraft
					if route == "menu" && draft != "" {
						want = lc.replace
					}
					if route == "run-cancel" {
						want = state.messages.Tools.SnippetVarRun
					}
					var submit, cancel gfx.ID
					var got string
					for _, h := range drv.Snapshot().Hits {
						if h.IsLabel || h.Disabled || h.Bounds.Width <= 0 {
							continue
						}
						switch h.Label {
						case state.messages.Cancel:
							cancel = h.ID
						case state.messages.Tools.LoadDraft, lc.replace, state.messages.Tools.SnippetVarRun:
							if !submit.IsZero() {
								t.Fatalf("ambiguous action %q, %q", got, h.Label)
							}
							submit = h.ID
							got = h.Label
						}
					}
					if submit.IsZero() || cancel.IsZero() {
						t.Fatalf("missing action or cancel hit: %q, cancel %v", got, cancel)
					}
					painted := false
					for _, v := range drv.Snapshot().Texts {
						if v.Value == got {
							painted = true
						}
					}
					if !painted {
						t.Fatalf("action %q missing from painted text", got)
					}
					t.Run("label", func(t *testing.T) {
						t.Logf("painted=%q; expected=%q", got, want)
						if got != want {
							t.Errorf("wrong action label")
						}
					})
					t.Run("effect", func(t *testing.T) {
						expected := "echo 22"
						if route == "run-cancel" {
							submit = cancel
							expected = draft
						}
						if route == "pin" {
							expected = draft[:caret] + "echo 22" + draft[caret:]
						}
						clickPaintedHit(t, drv, submit)
						must(drv.Paint())
						if state.modal != modalNone || field.Text() != expected || state.snippets.list[0].Command != cmd || shell.typed() != beforeShell || len(world.configs) != beforeDials {
							t.Fatalf("unexpected result: modal %v, draft %q, want %q; fake shell or connection changed", state.modal, field.Text(), expected)
						}
						t.Logf("draft %q -> %q; no shell input or new dial", draft, field.Text())
					})
				})
			}
		}
	}
}

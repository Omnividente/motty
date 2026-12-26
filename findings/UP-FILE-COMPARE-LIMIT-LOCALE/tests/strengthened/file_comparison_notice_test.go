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
	"motty/internal/sftpclient"
)

type activeComparisonFixture struct {
	state           *State
	doc             *fileDocument
	path            string
	compare, editor *headless.Session
}

// The server side of an already loaded comparison is represented by a
// synthetic baseline and a previously computed diff. Only a temporary local
// file exists; the input handler and both painted views are real.
func newActiveComparisonFixture(t *testing.T) activeComparisonFixture {
	t.Helper()
	state, d, location := localConflictDocument(t, "server\n")
	state.setLanguage(i18n.English)
	d.local = false
	d.editor = *text.NewEditor("mine\n")
	d.comparison = fileComparison{
		active: true, baseline: "server\n", computedValue: "mine\n", computedSet: true,
		result: components.DiffCodeLines("server\n", "mine\n"),
	}
	state.fileWindows.documents = map[string]*fileDocument{d.cacheKey: d}
	open := func(cfg app.Config) *headless.Session {
		t.Helper()
		cfg.Width, cfg.Height = 1120, 760
		view, err := headless.Open(cfg, nil, headless.Options{Scale: 1})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { view.Close() })
		return view
	}
	return activeComparisonFixture{state: state, doc: d, path: location, compare: open(d.comparisonConfig()), editor: open(d.config())}
}

func (f activeComparisonFixture) replace(t *testing.T, s string) {
	t.Helper()
	d := f.doc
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

func (f activeComparisonFixture) chooseLanguage(t *testing.T, target i18n.Language) {
	t.Helper()
	if f.state.language == target {
		return
	}
	f.state.Click(hitSettings)
	clickSettingsChoice(t, f.state, f.state.settingsLanguageLabel(target))
	if f.state.language != target {
		t.Fatalf("settings click did not change language: %v", f.state.language)
	}
}

func comparisonNoticeContains(hay, needle string) bool {
	norm := func(s string) string { return strings.Join(strings.Fields(s), "") }
	return needle != "" && strings.Contains(norm(hay), norm(needle))
}

// Inspect the persistent paragraph above the diff/editor, separately from
// the footer. The comparison window has no toast; dismiss any previous
// transient notice before checking the ordinary editor surface.
func (f activeComparisonFixture) paint(t *testing.T) (compareTop, editorTop, compareAll string) {
	t.Helper()
	f.doc.notices.dismissTitle(f.doc.name)
	repaint := func(view *headless.Session) {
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
	}
	repaint(f.compare)
	repaint(f.editor)
	var ct, et, all []string
	compareY := f.doc.comparison.ui.contentBox.Rect().Y
	editorY := f.doc.ui.contentBox.Rect().Y
	if compareY <= 0 || editorY <= 0 {
		t.Fatal("missing comparison or editor content bounds")
	}
	for _, run := range f.compare.Snapshot().Texts {
		all = append(all, run.Value)
		if run.Bounds.Y < compareY {
			ct = append(ct, run.Value)
		}
	}
	for _, run := range f.editor.Snapshot().Texts {
		if run.Bounds.Y < editorY {
			et = append(et, run.Value)
		}
	}
	return strings.Join(ct, "\n"), strings.Join(et, "\n"), strings.Join(all, "\n")
}

func (f activeComparisonFixture) checkData(t *testing.T) {
	t.Helper()
	raw, err := os.ReadFile(f.path)
	if err != nil || string(raw) != "server\n" || f.doc.editor.String() != "mine\n" {
		t.Fatalf("synthetic original or editor changed unexpectedly: %v", err)
	}
}

func TestActiveComparisonLimitNoticeFollowsLanguage(t *testing.T) {
	for _, target := range []i18n.Language{i18n.English, i18n.Chinese, i18n.Russian} {
		t.Run(target.String(), func(t *testing.T) {
			f := newActiveComparisonFixture(t)
			d := f.doc
			old := f.state.messages.FileWindow.CompareLimit
			f.replace(t, strings.Repeat("x\n", fileDiffMaxLines+1))
			ct, et, _ := f.paint(t)
			if !d.comparison.oversized || !comparisonNoticeContains(ct, old) || !comparisonNoticeContains(et, old) {
				t.Fatalf("initial limit absent: compare=%q editor=%q", ct, et)
			}
			f.chooseLanguage(t, target)
			want := f.state.messages.FileWindow.CompareLimit
			ct, et, all := f.paint(t)
			t.Logf("language=%v persistent comparison=%v editor=%v old comparison=%v old editor=%v", target, comparisonNoticeContains(ct, want), comparisonNoticeContains(et, want), comparisonNoticeContains(ct, old), comparisonNoticeContains(et, old))
			if !comparisonNoticeContains(ct, want) || !comparisonNoticeContains(et, want) ||
				(target != i18n.English && (comparisonNoticeContains(ct, old) || comparisonNoticeContains(et, old))) {
				t.Error("persistent size warning does not follow current language in both views")
			}
			if !comparisonNoticeContains(all, f.state.messages.FileWindow.ReturnToEdit) {
				t.Fatal("comparison controls not repainted in current language")
			}
			f.replace(t, "mine\n")
			ct, et, all = f.paint(t)
			ready := f.state.messages.FileWindow.CompareReady
			t.Logf("recovery language=%v oversized=%v pending=%v old comparison=%v old editor=%v footer ready=%v", target, d.comparison.oversized, d.comparison.pending, comparisonNoticeContains(ct, old), comparisonNoticeContains(et, old), comparisonNoticeContains(all, ready))
			if d.comparison.oversized || d.comparison.pending || d.comparisonStatus() != ready || !comparisonNoticeContains(all, ready) {
				t.Fatal("comparison did not recover to current-language CompareReady")
			}
			if comparisonNoticeContains(ct, old) || comparisonNoticeContains(et, old) || comparisonNoticeContains(ct, want) || comparisonNoticeContains(et, want) {
				t.Error("persistent size warning survived size recovery")
			}
			f.checkData(t)
		})
	}
}

func TestActiveComparisonLimitPreservesOtherProblem(t *testing.T) {
	for _, before := range []bool{true, false} {
		name := "after_limit"
		if before {
			name = "before_limit"
		}
		t.Run(name, func(t *testing.T) {
			f := newActiveComparisonFixture(t)
			d := f.doc
			const other = "synthetic unrelated refusal"
			if before {
				d.problem = other
			}
			f.replace(t, strings.Repeat("x\n", fileDiffMaxLines+1))
			if !before {
				d.problem = other
			}
			f.chooseLanguage(t, i18n.Russian)
			// Exercise the active oversized retry guard. The inert worker is never
			// called because the size check returns before ReadDocument.
			d.worker = new(sftpclient.Worker)
			d.refreshComparison()
			d.worker = nil
			ct, et, _ := f.paint(t)
			if !d.comparison.oversized || d.problem != other || !comparisonNoticeContains(ct, other) || !comparisonNoticeContains(et, other) {
				t.Error("oversized comparison/retry overwrote unrelated problem")
			}
			f.replace(t, "mine\n")
			ct, et, all := f.paint(t)
			if d.comparison.oversized || d.comparison.pending || d.problem != other || !comparisonNoticeContains(ct, other) || !comparisonNoticeContains(et, other) ||
				!comparisonNoticeContains(all, f.state.messages.FileWindow.CompareReady) {
				t.Error("size recovery did not preserve unrelated problem/current footer")
			}
			f.checkData(t)
		})
	}
}

func TestActiveComparisonLimitClearsOnCloseOrCancel(t *testing.T) {
	for _, closeWindow := range []bool{true, false} {
		name := "cancel"
		if closeWindow {
			name = "close"
		}
		t.Run(name, func(t *testing.T) {
			f := newActiveComparisonFixture(t)
			d := f.doc
			f.replace(t, strings.Repeat("x\n", fileDiffMaxLines+1))
			f.chooseLanguage(t, i18n.Russian)
			if closeWindow {
				allowed := false
				d.requestComparisonClose(func() { allowed = true })
				if !allowed {
					t.Fatal("comparison close refused")
				}
			} else {
				d.cancelComparison()
			}
			if d.comparison.active || d.comparison.oversized || d.problem != "" {
				t.Fatal("comparison limit remained after closing")
			}
			// Closing must not discard the editor's draft or write the synthetic original.
			if raw, err := os.ReadFile(f.path); err != nil || string(raw) != "server\n" ||
				d.editor.String() != strings.Repeat("x\n", fileDiffMaxLines+1) {
				t.Fatal("closing comparison changed the synthetic data")
			}
		})
	}
}

package workbench

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/text"
	"motty/internal/configstore"
	"motty/internal/i18n"
)

func noteNoticeFixture(t *testing.T) (*State, *app.Driver) {
	t.Helper()
	state := newTestState(t, freshOptions(t))
	state.Click(hitNotes)
	state.Click(hitNoteAdd)
	if state.notes.selected == "" || len(state.notes.list) != 1 {
		t.Fatal("fixture did not create an actual note")
	}
	if err := state.saveWithResult(); err != nil {
		t.Fatalf("initial fixture save: %v", err)
	}
	return state, modalEventDriverSize(t, state, 1400, 900)
}

// A real SQLite handle refuses the operation. Only a spare handle on the
// test-only database is closed; the healthy original handle is left untouched
// to model recovery on the same connection/state snapshot.
func noteNoticeRefusal(t *testing.T, state *State) *configstore.Store {
	t.Helper()
	good := state.config
	bad, err := configstore.Open(state.options.StatePath, configFormat)
	if err != nil {
		t.Fatal(err)
	}
	if err = bad.Close(); err != nil {
		t.Fatal(err)
	}
	state.config = bad
	t.Cleanup(func() { state.config = good })
	return good
}

func paintedNoteText(t *testing.T, driver *app.Driver) string {
	t.Helper()
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for _, text := range driver.Snapshot().Texts {
		out.WriteString(text.Value)
		out.WriteByte('\n')
	}
	return out.String()
}

func TestNoteSaveNoticeLanguageRecovery(t *testing.T) {
	targets := []i18n.Language{i18n.English, i18n.Chinese}
	for _, language := range settingsLanguageChoices {
		if language.String() == "ru" {
			targets = append(targets, language)
		}
	}
	for _, target := range targets {
		t.Run(target.String(), func(t *testing.T) {
			state, driver := noteNoticeFixture(t)
			good := noteNoticeRefusal(t, state)
			state.notes.body.Insert("synthetic unsaved note body")
			if err := state.saveWithResult(); err == nil {
				t.Fatal("controlled refusal not reached")
			}
			originalNotice := state.noteSaveFailure()
			detail := state.notes.saveDetail
			before := paintedNoteText(t, driver)
			if !state.hasUnsavedNotes() || detail == "" || !strings.Contains(before, originalNotice) || !strings.Contains(before, "Cause: ") || !strings.Contains(before, detail) {
				t.Fatalf("first refusal not visibly established: detail=%q unsaved=%v", detail, state.hasUnsavedNotes())
			}
			t.Logf("first refusal en: detail=%q; notice and cause painted", detail)
			if target != i18n.English {
				state.Click(hitSettings)
				clickSettingsChoice(t, state, state.settingsLanguageLabel(target))
				if state.language != target {
					t.Fatalf("settings language click failed: %v", state.language)
				}
				state.Click(hitNotes)
				if state.activeSection != sectionNotes || !state.hasUnsavedNotes() {
					t.Fatal("note view or pending edit lost on switching")
				}
				localizedCause := map[string]string{"zh-CN": "原因：", "ru": "Причина: "}[target.String()]
				after := paintedNoteText(t, driver)
				old := strings.Contains(after, originalNotice)
				localized := strings.Contains(after, state.noteSaveFailure())
				cause := strings.Contains(after, localizedCause) && strings.Contains(after, detail)
				t.Logf("still refusing after language switch %s: old=%v localized=%v localized cause=%v", target, old, localized, cause)
				if old || !localized || !cause {
					t.Errorf("notice did not follow language while preserving storage cause")
				}
			}
			state.config = good
			if err := state.saveWithResult(); err != nil {
				t.Fatalf("recovery write failed: %v", err)
			}
			if state.hasUnsavedNotes() {
				t.Fatal("recovery did not clear pending edit")
			}
			saved, _, err := loadState(state.options.StatePath)
			if err != nil || len(saved.Notes) != 1 || saved.Notes[0].Body != "synthetic unsaved note body" {
				t.Fatalf("saved body not recovered: err=%v notes=%d", err, len(saved.Notes))
			}
			after := paintedNoteText(t, driver)
			old := strings.Contains(after, originalNotice)
			localized := strings.Contains(after, state.noteSaveFailure())
			t.Logf("recovered %s: saved body verified; unsaved=false; old=%v localized=%v detail=%q", target, old, localized, state.notes.saveDetail)
			if old || localized || state.notes.saveDetail != "" {
				t.Error("successful save retained a storage refusal notice")
			}
		})
	}
}

func TestNoteSaveNoticeNoWriteIsNotRefusalOrRecovery(t *testing.T) {
	state, driver := noteNoticeFixture(t)
	state.pauseSave++
	state.notes.body.Insert("paused edit")
	if err := state.saveWithResult(); err == nil {
		t.Fatal("paused save unexpectedly reached store")
	}
	if state.notes.saveDetail != "" || strings.Contains(paintedNoteText(t, driver), state.noteSaveFailure()) {
		state.pauseSave--
		t.Fatal("pause invented storage refusal")
	}
	state.pauseSave--
	if err := state.saveWithResult(); err != nil {
		t.Fatal(err)
	}
	state.notes.body.SetMarkedText("composing", text.Range{})
	if _, ok := state.notes.body.Composition(); !ok {
		t.Fatal("IME fixture not composing")
	}
	_ = state.saveWithResult()
	if state.notes.saveDetail != "" || strings.Contains(paintedNoteText(t, driver), state.noteSaveFailure()) {
		t.Fatal("unflushed IME invented storage refusal")
	}
	state.notes.body.CancelComposition()
	if err := state.saveWithResult(); err != nil {
		t.Fatal(err)
	}
	good := noteNoticeRefusal(t, state)
	state.notes.body.Insert("refused edit")
	if err := state.saveWithResult(); err == nil || state.notes.saveDetail == "" {
		t.Fatal("real refusal not reached")
	}
	state.config = good
	state.pauseSave++
	if err := state.saveWithResult(); err == nil {
		t.Fatal("paused retry unexpectedly reached store")
	}
	if state.notes.saveDetail == "" || !strings.Contains(paintedNoteText(t, driver), state.noteSaveFailure()) {
		t.Error("no-write pause erased a real prior refusal")
	}
	state.pauseSave--
	if err := state.saveWithResult(); err != nil {
		t.Fatal(err)
	}
	if state.notes.saveDetail != "" || strings.Contains(paintedNoteText(t, driver), state.noteSaveFailure()) {
		t.Error("successful write did not remove prior refusal")
	}
}

func TestNoteSaveNoticePreservesUnrelatedErrors(t *testing.T) {
	state, driver := noteNoticeFixture(t)
	good := noteNoticeRefusal(t, state)
	state.notes.body.Insert("refused edit")
	if err := state.saveWithResult(); err == nil || state.notes.saveDetail == "" {
		t.Fatal("real refusal not reached")
	}
	const viewError = "synthetic unrelated view error"
	const draftError = "synthetic unrelated draft validation"
	state.notes.error = viewError
	state.notes.problem = draftError
	if err := state.saveWithResult(); err == nil {
		t.Fatal("controlled refusal not reached on retry")
	}
	if state.notes.error != viewError || state.notes.problem != draftError || !strings.Contains(paintedNoteText(t, driver), draftError) {
		t.Fatal("storage failure overwrote or displaced unrelated error")
	}
	state.config = good
	if err := state.saveWithResult(); err != nil {
		t.Fatal(err)
	}
	if state.notes.error != viewError || state.notes.problem != draftError || !strings.Contains(paintedNoteText(t, driver), draftError) {
		t.Fatal("recovery removed or displaced unrelated error")
	}
	if state.notes.saveDetail != "" || strings.Contains(paintedNoteText(t, driver), state.noteSaveFailure()) {
		t.Error("recovery retained storage failure detail beside unrelated error")
	}
	state.notes.problem = ""
	if !strings.Contains(paintedNoteText(t, driver), viewError) {
		t.Error("unrelated view error no longer available")
	}
}

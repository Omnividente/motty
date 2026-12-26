package workbench

import (
	"strings"
	"testing"

	"motty/internal/configstore"
	"motty/internal/i18n"
)

// A real SQLite handle refuses the write. A spare handle, opened on the same
// test-only database and then closed, represents the transient unavailability;
// the healthy original handle is left untouched for exact recovery.
func TestDotNoteSaveNoticeAfterLanguageRecovery(t *testing.T) {
	targets := []i18n.Language{i18n.English, i18n.Chinese}
	for _, language := range settingsLanguageChoices {
		if language.String() == "ru" {
			targets = append(targets, language)
		}
	}
	for _, target := range targets {
		t.Run(target.String(), func(t *testing.T) {
			state := newTestState(t, freshOptions(t))
			state.Click(hitNotes)
			state.Click(hitNoteAdd)
			if state.notes.selected == "" || len(state.notes.list) != 1 {
				t.Fatal("fixture did not create an actual note")
			}
			if err := state.saveWithResult(); err != nil {
				t.Fatalf("initial fixture save: %v", err)
			}
			good := state.config
			bad, err := configstore.Open(state.options.StatePath, configFormat)
			if err != nil {
				t.Fatal(err)
			}
			if err = bad.Close(); err != nil {
				t.Fatal(err)
			}
			state.config = bad
			defer func() { state.config = good }()
			state.notes.body.Insert("synthetic unsaved note body")
			if err = state.saveWithResult(); err == nil {
				t.Fatal("controlled refusal not reached")
			}
			if !state.hasUnsavedNotes() || state.notes.error != state.noteSaveFailure() || state.notes.saveDetail == "" {
				t.Fatalf("initial error contract not reached; unsaved=%v error=%q detail=%q", state.hasUnsavedNotes(), state.notes.error, state.notes.saveDetail)
			}
			originalNotice := state.notes.error
			detail := state.notes.saveDetail
			driver := modalEventDriverSize(t, state, 1400, 900)
			painted := func(fragment string) bool {
				t.Helper()
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
				for _, text := range driver.Snapshot().Texts {
					if strings.Contains(text.Value, fragment) {
						return true
					}
				}
				return false
			}
			beforeCause := painted("Cause: ")
			t.Logf("first refusal: language=%s, notice=%q, detail=%q, cause painted=%v", state.language, state.notes.error, detail, beforeCause)
			if !beforeCause {
				t.Fatal("fixture failed to paint pre-switch cause")
			}
			if target != i18n.English {
				state.Click(hitSettings)
				clickSettingsChoice(t, state, state.settingsLanguageLabel(target))
				if state.language != target {
					t.Fatalf("settings language click failed: %v", state.language)
				}
				state.Click(hitNotes)
				if state.activeSection != sectionNotes {
					t.Fatalf("note view failed to reopen: %v", state.activeSection)
				}
				if !state.hasUnsavedNotes() {
					t.Fatal("refusal was unexpectedly resolved")
				}
				localizedCause := map[string]string{"zh-CN": "原因：", "ru": "Причина: "}[target.String()]
				noticeVisible := painted(originalNotice)
				causeVisible := painted(localizedCause)
				t.Logf("while refusing after language switch: language=%s, message=%q, expected=%q, old notice painted=%v, localized cause painted=%v", state.language, state.notes.error, state.noteSaveFailure(), noticeVisible, causeVisible)
				if !causeVisible {
					t.Errorf("save refusal cause vanished after language switch from English to %s", target)
				}
			}
			state.config = good
			if err := state.saveWithResult(); err != nil {
				t.Fatalf("recovery write failed: %v", err)
			}
			if state.hasUnsavedNotes() {
				t.Fatal("recovery did not clear unsaved flag")
			}
			saved, _, err := loadState(state.options.StatePath)
			if err != nil || len(saved.Notes) != 1 || saved.Notes[0].Body != "synthetic unsaved note body" {
				t.Fatalf("reopened database doesn't contain the edited note: err=%v notes=%d", err, len(saved.Notes))
			}
			t.Logf("recovered: language=%s, unsaved=%v, saved body confirmed, error=%q, detail=%q, stale notice painted=%v", state.language, state.hasUnsavedNotes(), state.notes.error, state.notes.saveDetail, painted(originalNotice))
			if state.notes.error != "" || state.notes.saveDetail != "" {
				t.Errorf("successful recovery retained stale old-language save refusal")
			}
		})
	}
}

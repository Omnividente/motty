package workbench

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"motty/internal/i18n"
)

func TestLocalAuditGlobalLoginLiveLocale(t *testing.T) {
	for _, tc := range []struct {
		name, initial, toLabel string
		src, dst               i18n.Language
	}{
		{"English-to-Russian", "en", "Русский", i18n.English, i18n.Russian},
		{"Russian-to-English", "ru", "English", i18n.Russian, i18n.English},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := withSystemLanguages(freshOptions(t), tc.initial)
			o.Group = NewGroup()
			a := newTestState(t, o)
			o.WindowID = 2
			b := newTestState(t, o)
			if a.language != tc.src {
				t.Fatalf("bad initial language: %v", a.language)
			}
			a.Click(hitSettings)
			a.selectSettingsCategory(settingsConnection)
			a.Click(hitSettingsGlobalLogin)
			if a.modal != modalForm {
				t.Fatalf("no modal: %v", a.modal)
			}
			const draft = "# offline test note"
			a.form.set(0, draft)
			driver := modalEventDriverSize(t, a, 1400, 900)
			norm := func(s string) string { return strings.Join(strings.Fields(s), "") }
			paint := func() string {
				t.Helper()
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
				var out strings.Builder
				for _, run := range driver.Snapshot().Texts {
					out.WriteString(run.Value)
				}
				return norm(out.String())
			}
			has := func(out, label string) bool { return label != "" && strings.Contains(out, norm(label)) }
			src, dst := i18n.For(tc.src), i18n.For(tc.dst)
			old := paint()
			if !has(old, src.Tools.GlobalLoginCommand) || !has(old, src.KeySavePassphraseSubmit) || !has(old, src.Cancel) {
				t.Fatalf("initial controls not painted")
			}
			b.Click(hitSettings)
			clickSettingsChoice(t, b, tc.toLabel)
			if a.language != tc.dst || a.modal != modalForm || a.form.value(0) != draft {
				t.Fatalf("cross-window controls failed: %v, %v, %q", a.language, a.modal, a.form.value(0))
			}
			actual := paint()
			hit := func(label string) bool { return has(actual, label) }
			observed := a.form.title
			t.Logf("live: form title=%q field=%q submit=%q cancel(catalog)=%q; painted old title/field/save=%t/%t/%t, new cancel=%t; draft preserved=%t", a.form.title, a.form.fields[0].label, a.form.submit, a.messages.Cancel, hit(src.Tools.GlobalLoginCommand), hit(src.Tools.LoginCommandField), hit(src.KeySavePassphraseSubmit), hit(dst.Cancel), a.form.value(0) == draft)
			// Cancel, reopen normally in the new locale. No form is submitted.
			a.Click(hitFormCancel)
			a.Click(hitSettingsGlobalLogin)
			reopen := paint()
			if a.modal != modalForm || a.form.title != dst.Tools.GlobalLoginCommand || !has(reopen, dst.Tools.GlobalLoginCommand) || !has(reopen, dst.KeySavePassphraseSubmit) || !has(reopen, dst.Cancel) {
				t.Fatalf("reopened control did not paint in target language")
			}
			t.Logf("reopen control: title=%q submit=%q cancel=%q; correct", a.form.title, a.form.submit, a.messages.Cancel)
			if observed != dst.Tools.GlobalLoginCommand && hit(src.Tools.GlobalLoginCommand) && hit(src.Tools.LoginCommandField) && hit(src.KeySavePassphraseSubmit) && hit(dst.Cancel) {
				t.Fatalf("reproduced: open modal kept source title, field and Save with target Cancel")
			}
			if observed != dst.Tools.GlobalLoginCommand {
				t.Fatalf("source mismatch but conclusive mixed-paint repro gate not met")
			}
		})
	}
}
func TestLocalAuditTerminalExportInRU(t *testing.T) {
	for _, tc := range []struct {
		name   string
		export func(*State, *Session)
	}{
		{"text", (*State).saveTerminalOutput},
		{"connection log", (*State).exportConnectionLog},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state, session, _ := selectionState()
			state.messages = i18n.For(i18n.Russian)
			screen := session.term.screen
			screen.SetScrollbackLimit(1)
			session.term.write([]byte("first\r\n2\r\n3\r\n4\r\n5\r\n6"))
			path := filepath.Join(t.TempDir(), "out.txt")
			state.options.SaveFile = func(app.SaveFileOptions) (string, error) {
				// Output can arrive between taking the snapshot and choosing the file.
				session.term.write([]byte("\r\nlast"))
				return path, nil
			}
			tc.export(state, session)
			if len(state.fileNotices.items) != 0 {
				t.Fatal("warned for a complete snapshot")
			}
			state.options.SaveFile = func(app.SaveFileOptions) (string, error) { return "", app.ErrCanceled }
			tc.export(state, session)
			if len(state.fileNotices.items) != 0 {
				t.Fatal("warned on cancellation")
			}
			state.options.SaveFile = func(app.SaveFileOptions) (string, error) {
				screen.ClearScrollback()
				return path, nil
			}
			tc.export(state, session)
			notices := state.fileNotices.items
			if len(notices) != 1 || notices[0].kind != components.ToastWarning || !strings.Contains(notices[0].detail, state.messages.ScrollbackUnlimited) {
				t.Fatalf("missing truncation guidance: %+v", notices)
			}
			t.Logf("RU truncation warning: %q %q", notices[0].title, notices[0].detail)
			data, err := os.ReadFile(path)
			if err != nil || !strings.HasSuffix(string(data), "2\n3\n4\n5\n6\nlast\n") || strings.Contains(string(data), "first") {
				t.Fatalf("export = %q, %v", data, err)
			}
			if !strings.Contains(state.status, path) || !strings.HasSuffix(screen.Text(), "last") {
				t.Fatalf("save feedback changed the live shell or lost the path: %q, %q", state.status, screen.Text())
			}
			session.term.write([]byte("\r\n7\r\n8"))
			state.fileNotices = fileNotices{}
			state.options.SaveFile = func(app.SaveFileOptions) (string, error) { return "", os.ErrPermission }
			tc.export(state, session)
			if items := state.fileNotices.items; len(items) != 1 || items[0].kind != components.ToastError {
				t.Fatalf("save failure should report only the error: %+v", items)
			}
		})
	}
}

package workbench

import (
	"motty/internal/i18n"
	"strings"
	"testing"
)

// Supplemental private acceptance controls; not part of the production patch.
func TestExtraLocaleOpaqueAndVisible(t *testing.T) {
	for _, tc := range []string{"global-drawn", "unrelated-form", "global-opaque-after-validation"} {
		t.Run(tc, func(t *testing.T) {
			o := withSystemLanguages(freshOptions(t), "en")
			o.Group = NewGroup()
			a := newTestState(t, o)
			o.WindowID = 2
			b := newTestState(t, o)
			a.Click(hitSettings)
			const raw = "Unnamed/δ — raw #318"
			if tc == "unrelated-form" {
				a.openForm(formDialog{title: raw, description: raw, submit: "raw-submit", run: func(*State, *formDialog) string { return raw }}, formField{label: raw, placeholder: raw})
				a.Click(hitFormSubmit)
			} else {
				a.Click(hitSettingsGlobalLogin)
				if tc == "global-opaque-after-validation" {
					a.form.set(0, strings.Repeat("x", maxLoginCommand+1))
					a.Click(hitFormSubmit)
					// A synthetic opaque replacement after a real earlier app error. It must not be interpreted by matching the language.
					a.form.dialogError = raw
				}
			}
			v := modalEventDriverSize(t, a, 1400, 900)
			values := func() map[string]bool {
				if err := v.Paint(); err != nil {
					t.Fatal(err)
				}
				out := map[string]bool{}
				for _, l := range v.Snapshot().Labels {
					if l.Layer >= dialogLayer+4 && l.Bounds.X < 1400 && l.Bounds.Y < 900 && l.Bounds.X+l.Bounds.Width > 0 && l.Bounds.Y+l.Bounds.Height > 0 {
						out[l.Value] = true
					}
				}
				return out
			}
			old := values()
			if tc == "global-drawn" {
				for _, s := range []string{a.messages.Tools.GlobalLoginCommand, a.messages.Tools.LoginCommandField, a.messages.KeySavePassphraseSubmit, a.messages.Cancel} {
					if !old[s] {
						t.Errorf("pre-switch visible labels miss %q", s)
					}
				}
			}
			b.Click(hitSettings)
			clickSettingsChoice(t, b, "Русский")
			labels := values()
			if a.language != i18n.Russian {
				t.Fatal("window not switched")
			}
			if tc == "global-drawn" {
				for _, s := range []string{a.messages.Tools.GlobalLoginCommand, a.messages.Tools.LoginCommandField, a.messages.KeySavePassphraseSubmit, a.messages.Cancel} {
					if !labels[s] {
						t.Errorf("post-switch visible labels miss %q", s)
					}
				}
				return
			}
			if a.form.dialogError != raw {
				t.Fatalf("opaque error rewritten: %q", a.form.dialogError)
			}
			if tc == "unrelated-form" && (a.form.title != raw || a.form.description != raw || a.form.submit != "raw-submit" || a.form.fields[0].placeholder != raw || a.form.fields[0].label != raw) {
				t.Fatal("unrelated form text was rewritten")
			}
		})
	}
}

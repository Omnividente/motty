package workbench

import (
	"fmt"
	"strings"
	"testing"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

func TestReviewRUSettingsTerminologyUI(t *testing.T) {
	// All storage belongs to newWorld's test profile, and its keystore and
	// dialer are in-memory fixtures. No provider, server or SSH-agent action.
	size := gfx.Size{Width: 1900, Height: 2200}
	prepare := func(t *testing.T) (*world, *State, *State) {
		t.Helper()
		w, o := newWorld(t)
		o = withSystemLanguages(o, "en")
		o.Group = NewGroup()
		a := newTestState(t, o)
		o.WindowID = 2
		b := newTestState(t, o)
		a.localShellMenu.loaded = true
		b.localShellMenu.loaded = true
		a.Click(hitSettings)
		b.Click(hitSettings)
		b.selectSettingsCategory(settingsGeneral)
		if a.language != i18n.English {
			t.Fatal("baseline language")
		}
		return w, a, b
	}
	switchRU := func(t *testing.T, a, b *State) {
		t.Helper()
		clickSettingsChoice(t, b, b.settingsLanguageLabel(i18n.Russian))
		if a.language != i18n.Russian || b.language != i18n.Russian || a.activeSection != sectionSettings {
			t.Fatal("open Settings did not follow second-window RU choice")
		}
	}
	texts := func(a *State) string {
		var c gfx.Canvas
		a.Paint(&c, size)
		var s []string
		for _, v := range c.Texts() {
			s = append(s, v.Value)
		}
		return strings.Join(strings.Fields(strings.Join(s, " ")), " ")
	}
	has := func(hay, needle string) bool { return strings.Contains(hay, strings.Join(strings.Fields(needle), " ")) }
	idle := func(t *testing.T, w *world, a *State) {
		t.Helper()
		if len(w.configs) != 0 || len(a.sessions) != 0 || a.ai.settings.mcpEnabled || a.vaultSSHAgentEnabled || a.vaultSSHAgent != nil {
			t.Fatal("unexpected session or service started")
		}
	}
	for _, lines := range []int{0, 60} {
		t.Run(fmt.Sprintf("context/%d", lines), func(t *testing.T) {
			w, a, b := prepare(t)
			a.selectSettingsCategory(settingsAssistant)
			a.selectSettingsTab(settingsTabAIBehavior)
			a.ai.settings.contextLines = lines
			if !has(texts(a), a.messages.AISettings.ContextLines) {
				t.Fatal("English context row not painted")
			}
			switchRU(t, a, b)
			// Select synthetic live value after the locale action, so this test
			// does not infer a persistence change from a settings reload.
			a.ai.settings.contextLines = lines
			got := texts(a)
			label := a.messages.AISettings.ContextLines
			hint := a.messages.AISettings.ContextOffHint
			t.Logf("mode=%q selector=%q context_lines=%d label=%q painted=%t hint_painted=%t", a.messages.AIPanel.ModeAsk, a.messages.AIPanel.ModeAskOnly, lines, label, has(got, label), has(got, hint))
			if !has(got, label) {
				t.Error("active catalog's context row not painted")
			}
			if label != "Сколько строк терминала автоматически добавлять в режиме «Вопрос»" || a.messages.AIPanel.ModeAsk != "Вопрос" || a.messages.AIPanel.ModeAskOnly != "Только режим «Вопрос»" {
				t.Error("RU context title differs from selector term")
			}
			if has(got, hint) != (lines == 0) || a.aiContextHint(lines) != (map[bool]string{true: hint, false: ""}[lines == 0]) {
				t.Error("off exception not limited to zero context")
			}
			if hint != "Текст выбранных и упомянутых через @ сеансов по-прежнему передаётся." {
				t.Error("explicit-session exception changed")
			}
			if a.ai.settings.contextLines != lines {
				t.Error("painting changed setting")
			}
			idle(t, w, a)
		})
	}
	for _, kind := range []string{"empty", "token", "password+token", "tombstone"} {
		t.Run("vault/"+kind, func(t *testing.T) {
			w, a, b := prepare(t)
			v := a.secrets.vault
			if v == nil || v.Len() != 0 {
				t.Fatal("fixture did not start with an empty isolated vault")
			}
			if kind == "password+token" {
				if err := v.Set(credentialSecretName("fixture-only"), "synthetic-password"); err != nil {
					t.Fatal(err)
				}
			}
			if kind != "empty" {
				if err := v.Set(aiKeySecretName("fixture-only"), "synthetic-token"); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "tombstone" {
				if err := v.Delete(aiKeySecretName("fixture-only")); err != nil {
					t.Fatal(err)
				}
			}
			count := map[string]int{"empty": 0, "token": 1, "password+token": 2, "tombstone": 0}[kind]
			if v.Len() != count {
				t.Fatal("unexpected synthetic vault count")
			}
			a.selectSettingsCategory(settingsSecurity)
			en := a.messages.SettingsVaultEmpty
			if count > 0 {
				en = fmt.Sprintf(a.messages.SettingsVaultDescriptionFmt, count)
			}
			if !has(texts(a), en) {
				t.Fatal("English vault count/empty row not painted")
			}
			switchRU(t, a, b)
			label := a.messages.SettingsVaultEmpty
			want := "Хранилище пусто"
			if count > 0 {
				label = fmt.Sprintf(a.messages.SettingsVaultDescriptionFmt, count)
				want = fmt.Sprintf("Записей в хранилище: %d", count)
			}
			got := texts(a)
			t.Logf("kind=%s count=%d text=%q painted=%t", kind, count, label, has(got, label))
			if !has(got, label) || label != want {
				t.Error("RU vault row labels password count rather than the vault entry count/empty state")
			}
			if strings.Contains(got, "synthetic-token") || strings.Contains(got, "synthetic-password") {
				t.Error("synthetic secret rendered")
			}
			if v.Len() != count {
				t.Error("painting or locale change altered the count")
			}
			idle(t, w, a)
		})
	}
}

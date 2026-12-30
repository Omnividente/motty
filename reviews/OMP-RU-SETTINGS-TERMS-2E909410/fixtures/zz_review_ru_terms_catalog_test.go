package i18n

import (
	"fmt"
	"testing"
)

func TestReviewRUSettingsTerminologyCatalog(t *testing.T) {
	m := For(Russian)
	t.Run("Ask-mode-name", func(t *testing.T) {
		t.Logf("mode=%q selector=%q label=%q", m.AIPanel.ModeAsk, m.AIPanel.ModeAskOnly, m.AISettings.ContextLines)
		if m.AIPanel.ModeAsk != "Вопрос" || m.AIPanel.ModeAskOnly != "Только режим «Вопрос»" || m.AISettings.ContextLines != "Сколько строк терминала автоматически добавлять в режиме «Вопрос»" {
			t.Error("RU automatic-context title does not use the mode selector's term")
		}
	})
	t.Run("context-off-hint", func(t *testing.T) {
		const want = "Текст выбранных и упомянутых через @ сеансов по-прежнему передаётся."
		t.Logf("hint=%q off=%q", m.AISettings.ContextOffHint, m.AISettings.ContextOff)
		if m.AISettings.ContextOffHint != want || m.AISettings.ContextOff != "Отключено" {
			t.Error("the existing explicit-session exception or off value changed")
		}
	})
	t.Run("entry-count", func(t *testing.T) {
		for _, n := range []int{1, 2} {
			got := fmt.Sprintf(m.SettingsVaultDescriptionFmt, n)
			t.Logf("count=%d text=%q", n, got)
			if got != fmt.Sprintf("Записей в хранилище: %d", n) {
				t.Error("vault count names passwords rather than entries")
			}
		}
	})
	t.Run("empty", func(t *testing.T) {
		t.Logf("text=%q", m.SettingsVaultEmpty)
		if m.SettingsVaultEmpty != "Хранилище пусто" {
			t.Error("empty state names passwords rather than the vault")
		}
	})
	t.Run("locked", func(t *testing.T) {
		got := fmt.Sprintf(m.SettingsVaultDescriptionLockedFmt, 2)
		t.Logf("text=%q", got)
		if got != "Записей в хранилище: 2. Чтобы открыть хранилище, один раз введите мастер-пароль из предыдущей версии." {
			t.Error("existing locked-vault text changed")
		}
	})
}

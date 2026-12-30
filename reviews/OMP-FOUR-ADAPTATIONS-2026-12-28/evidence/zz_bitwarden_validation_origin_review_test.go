package workbench

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"motty/internal/i18n"
	"motty/internal/sshconn"
)

// The adaptation additionally localizes a required-field message emitted by
// this form. A prior opaque diagnostic with those very same bytes must NOT
// be classified by text equality alone. Only an empty submission is exercised;
// it returns local validation before the CLI branch. All CLI/Dial functions
// are forbidden guards. No nonempty secret or actual authentication.
func TestBitwardenUnlockValidationOriginSyntheticReview(t *testing.T) {
	var list, unlock, dial atomic.Int32
	oldList, oldUnlock := bitwardenListItems, bitwardenUnlockCLI
	t.Cleanup(func() { bitwardenListItems, bitwardenUnlockCLI = oldList, oldUnlock })
	bitwardenListItems = func(context.Context, string) ([]byte, error) {
		list.Add(1)
		return nil, errors.New("unexpected synthetic guard")
	}
	bitwardenUnlockCLI = func(context.Context, string) (string, error) {
		unlock.Add(1)
		return "", errors.New("unexpected synthetic guard")
	}
	t.Setenv("BW_SESSION", "")
	opts := withSystemLanguages(freshOptions(t), "en")
	opts.Group = NewGroup()
	opts.Dial = func(sshconn.Config) Connection { dial.Add(1); return &fakeConn{} }
	first := newTestState(t, opts)
	opts.WindowID = 2
	second := newTestState(t, opts)
	first.bitwarden.envRead = true
	first.bitwarden.session = ""
	opaque := i18n.For(i18n.English).BitwardenUnlockRequired
	first.bitwarden.unlockError = opaque
	const id = uint32(9061)
	host := Host{ID: 9061, CatalogID: "fixture-validation", Label: "Synthetic", Protocol: protocolSSH, Address: "fixture.invalid", Port: 22, User: "fixture", Auth: authBitwarden}
	ep := sshconn.Endpoint{Host: host.Address, Port: host.Port, User: host.User}
	q := []sshconn.Question{{Secret: true}}
	conn := &fakeConn{status: sshconn.Status{Version: 1, Phase: sshconn.PhasePasswordPrompt, Endpoint: ep, EndpointRole: sshconn.EndpointTarget, Attempt: 1, Prompt: 1, Questions: q}}
	first.sessions = append(first.sessions, Session{ID: id, HostID: host.ID, Title: "Synthetic", host: host, conn: conn, phase: sshconn.PhasePasswordPrompt, attempt: 1, prompt: 1, questions: q, endpoint: ep, role: sshconn.EndpointTarget})
	first.activeSessionID = id
	first.showNextPrompt()
	if first.modal != modalForm || first.form.dialogError != opaque || first.form.value(0) != "" || !first.bitwarden.unlockFormOpen {
		t.Fatal("initial synthetic form/opaque error missing")
	}
	serial := first.formSerial
	driver := modalEventDriverSize(t, first, 1400, 900)
	second.Click(hitSettings)
	clickSettingsChoice(t, second, second.settingsLanguageLabel(i18n.Russian))
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if first.language != i18n.Russian || first.form.dialogError != opaque || !bwLocaleDrawn(driver.Snapshot(), opaque) {
		t.Fatal("opaque diagnostic identical to English validation was incorrectly classified")
	}
	t.Log("prior opaque diagnostic equal to EN catalog stays exact after EN→RU")
	// Safe empty field only: both base and head return the local validation,
	// and the independent guards record any accidental auth/CLI attempts.
	if first.form.value(0) != "" {
		t.Fatal("only an empty submission is permitted")
	}
	first.Click(hitFormSubmit)
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if first.form.dialogError != i18n.For(i18n.Russian).BitwardenUnlockRequired || !bwLocaleDrawn(driver.Snapshot(), first.form.dialogError) {
		t.Fatal("local required message missing")
	}
	for _, lang := range []i18n.Language{i18n.Chinese, i18n.TraditionalChinese, i18n.English} {
		clickSettingsChoice(t, second, second.settingsLanguageLabel(lang))
		if err := driver.Paint(); err != nil {
			t.Fatal(err)
		}
		if first.language != lang || first.form.dialogError != i18n.For(lang).BitwardenUnlockRequired || !bwLocaleDrawn(driver.Snapshot(), first.form.dialogError) || first.formSerial != serial || first.modal != modalForm || first.form.value(0) != "" || !first.form.fields[0].secure || first.bitwarden.unlockBusy || !first.bitwarden.unlockFormOpen {
			t.Fatalf("local required error/form state did not follow %s", lang)
		}
		t.Logf("form-local empty validation now drawn in %s", lang)
	}
	if list.Load() != 0 || unlock.Load() != 0 || dial.Load() != 0 || len(conn.passwords) != 0 || len(conn.answers) != 0 || first.bitwarden.session != "" {
		t.Fatal("unexpected authentication/CLI/Dial side effect")
	}
	t.Log("zero guarded CLI/Dial/authentication operations; no nonempty submission")
}

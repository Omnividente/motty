package workbench

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/text"
	"motty/internal/i18n"
	"motty/internal/sshconn"
)

func bwLocaleCompact(value string) string { return strings.Join(strings.Fields(value), "") }

// Verify the renderer's actual drawn labels, allowing wrap boundaries.
// The title may use a separate painted header: don't require it to share the
// raw text run's allocation, or infer a missing label from that difference.
func bwLocaleDrawn(snap app.Snapshot, want string) bool {
	target := bwLocaleCompact(want)
	if target == "" {
		return false
	}
	for start := range snap.Labels {
		var got string
		for i := start; i < len(snap.Labels); i++ {
			got += bwLocaleCompact(snap.Labels[i].Value)
			if !strings.HasPrefix(target, got) {
				break
			}
			if got == target {
				return true
			}
		}
	}
	return false
}

// A direct in-memory connection double (not a Dial call) represents the
// waiting synthetic password prompt. The normal showNextPrompt/autofill path
// opens the real locked-session form. No submission of any kind happens.
func TestBitwardenUnlockFormLiveLocaleSynthetic(t *testing.T) {
	var listCalls, unlockCalls, dialCalls atomic.Int32
	oldList, oldUnlock := bitwardenListItems, bitwardenUnlockCLI
	t.Cleanup(func() { bitwardenListItems, bitwardenUnlockCLI = oldList, oldUnlock })
	bitwardenListItems = func(context.Context, string) ([]byte, error) {
		listCalls.Add(1)
		return nil, errors.New("unexpected synthetic guard")
	}
	bitwardenUnlockCLI = func(context.Context, string) (string, error) {
		unlockCalls.Add(1)
		return "", errors.New("unexpected synthetic guard")
	}
	t.Setenv("BW_SESSION", "")

	for _, langs := range []struct {
		from, to i18n.Language
	}{
		{i18n.English, i18n.Russian}, {i18n.Russian, i18n.English}, {i18n.English, i18n.Chinese}, {i18n.English, i18n.TraditionalChinese},
	} {
		for _, shown := range []bool{false, true} {
			name := "masked"
			if shown {
				name = "shown"
			}
			t.Run(langs.from.String()+"-"+langs.to.String()+"/"+name, func(t *testing.T) {
				opts := withSystemLanguages(freshOptions(t), langs.from.String())
				opts.Group = NewGroup()
				opts.Dial = func(sshconn.Config) Connection { dialCalls.Add(1); return &fakeConn{} }
				first := newTestState(t, opts)
				first.setLanguage(langs.from)
				opts.WindowID = 2
				second := newTestState(t, opts)
				if first.language != langs.from || second.language != langs.from {
					t.Fatal("initial language mismatch")
				}

				first.bitwarden.envRead = true
				first.bitwarden.session = ""
				// Opaque synthetic prior diagnostic; don't infer a reason or
				// simulate a real CLI failure. Preserve it byte-for-byte.
				opaque := ""
				if shown {
					opaque = "synthetic prior diagnostic %s: opaque"
				}
				first.bitwarden.unlockError = opaque
				const id = uint32(9001)
				host := Host{ID: 9001, CatalogID: "synthetic-bw", Label: "Synthetic", Protocol: protocolSSH, Address: "fixture.invalid", Port: 22, User: "fixture", Auth: authBitwarden}
				endpoint := sshconn.Endpoint{Host: host.Address, Port: host.Port, User: host.User}
				questions := []sshconn.Question{{Secret: true}}
				conn := &fakeConn{status: sshconn.Status{Version: 1, Phase: sshconn.PhasePasswordPrompt, Endpoint: endpoint, EndpointRole: sshconn.EndpointTarget, Attempt: 1, Prompt: 1, Questions: questions}}
				first.sessions = append(first.sessions, Session{ID: id, HostID: host.ID, Title: "Synthetic", host: host, conn: conn, phase: sshconn.PhasePasswordPrompt, attempt: 1, prompt: 1, questions: questions, endpoint: endpoint, role: sshconn.EndpointTarget})
				first.activeSessionID = id
				first.showNextPrompt()
				if first.modal != modalForm || first.modalSession != id || !first.bitwarden.unlockFormOpen || first.bitwarden.unlockBusy || first.form.count != 1 || !first.form.fields[0].secure {
					t.Fatal("synthetic waiting prompt did not open the production secure unlock form")
				}
				if first.form.dialogError != opaque {
					t.Fatal("opaque initial diagnostic changed")
				}
				serial := first.formSerial
				const draft = "synthetic-draft-not-a-secret"
				first.form.set(0, draft)
				driver := modalEventDriverSize(t, first, 1400, 900)
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
				if shown {
					found := false
					for _, hit := range driver.Snapshot().Hits {
						if !hit.IsLabel && !hit.Disabled && hit.Label == first.messages.ShowSecret && hit.Bounds.Width > 0 {
							if err := driver.Click(hit.Bounds.X+hit.Bounds.Width/2, hit.Bounds.Y+hit.Bounds.Height/2); err != nil {
								t.Fatal(err)
							}
							found = true
							break
						}
					}
					if !found {
						t.Fatal("actual show-secret action not found")
					}
					if err := driver.Paint(); err != nil {
						t.Fatal(err)
					}
				}
				fieldID := hitFormFieldList.At(0)
				clickPaintedHit(t, driver, fieldID)
				editor := &first.form.fields[0].editor
				editor.SetSelection(text.Range{Start: 9, End: 3})
				selection, caret := editor.Selection(), editor.Caret()
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
				before := driver.Snapshot()
				if before.Focused != fieldID || first.form.fields[0].shown != shown || first.form.fields[0].pageField.Secure == shown {
					t.Fatal("initial focus or visibility state incorrect")
				}
				visibleDraft := func(s app.Snapshot) bool {
					for _, r := range s.Texts {
						if strings.Contains(r.Value, draft) {
							return true
						}
					}
					for _, l := range s.Labels {
						if strings.Contains(l.Value, draft) {
							return true
						}
					}
					return false
				}
				if visibleDraft(before) != shown {
					t.Fatal("initial synthetic draft visibility wrong")
				}
				for _, want := range []string{first.messages.BitwardenUnlockTitle, first.messages.BitwardenUnlockDescription, first.messages.BitwardenUnlockSubmit, first.messages.BitwardenMasterPassword, first.messages.Cancel} {
					if !bwLocaleDrawn(before, want) {
						for _, label := range before.Labels {
							if label.Value == first.messages.BitwardenUnlockTitle || label.Value == first.messages.BitwardenMasterPassword || label.Value == first.messages.BitwardenUnlockSubmit || label.Value == first.messages.Cancel {
								t.Logf("safe form label %q layer=%d bounds=%v", label.Value, label.Layer, label.Bounds)
							}
						}
						t.Fatalf("initial dialog copy not drawn: %q", want)
					}
				}

				// Supported language change through Settings in second window.
				second.Click(hitSettings)
				clickSettingsChoice(t, second, second.settingsLanguageLabel(langs.to))
				if err := driver.Paint(); err != nil {
					t.Fatal(err)
				}
				after := driver.Snapshot()
				if first.language != langs.to || second.language != langs.to {
					t.Fatal("cross-window language change did not propagate")
				}
				t.Run("state-controls", func(t *testing.T) {
					if first.modal != modalForm || first.modalSession != id || first.formSerial != serial || !first.bitwarden.unlockFormOpen || first.bitwarden.unlockBusy ||
						first.form.value(0) != draft || after.Focused != fieldID || editor.Selection() != selection || editor.Caret() != caret ||
						!first.form.fields[0].secure || first.form.fields[0].shown != shown || first.form.fields[0].pageField.Secure == shown || visibleDraft(after) != shown || first.form.dialogError != opaque {
						t.Fatal("language change altered prompt/form/draft/focus/selection/caret/secure visibility or opaque diagnostic")
					}
					if listCalls.Load() != 0 || unlockCalls.Load() != 0 || dialCalls.Load() != 0 || len(conn.passwords) != 0 || len(conn.answers) != 0 || first.bitwarden.session != "" || len(first.bitwarden.lookups) != 0 {
						t.Fatal("unexpected CLI/Dial/authentication side effect")
					}
					if opaque != "" && !bwLocaleDrawn(after, opaque) {
						t.Fatal("opaque diagnostic no longer drawn")
					}
					t.Logf("same open prompt and draft/focus/selection/caret; secure=%t shown=%t; no CLI/Dial/submission; opaque diagnostic unchanged", first.form.fields[0].secure, shown)
				})
				// Cancel and the visibility action read the current catalog
				// already. The four form-owned labels must do the same.
				m := i18n.For(langs.to)
				if !bwLocaleDrawn(after, m.Cancel) {
					t.Fatal("current localized Cancel not drawn")
				}
				wantEye := m.ShowSecret
				if shown {
					wantEye = m.HideSecret
				}
				eye := false
				for _, hit := range after.Hits {
					if !hit.IsLabel && !hit.Disabled && hit.Label == wantEye {
						eye = true
						break
					}
				}
				if !eye {
					t.Fatal("current localized visibility action absent")
				}
				t.Logf("catalog=%s; Cancel=%q and visibility label=%q current; form title=%q submit=%q field=%q", langs.to, m.Cancel, wantEye, first.form.title, first.form.submit, first.form.fields[0].label)
				for _, part := range []struct{ name, actual, want string }{
					{"title", first.form.title, m.BitwardenUnlockTitle},
					{"description", first.form.description, m.BitwardenUnlockDescription},
					{"submit", first.form.submit, m.BitwardenUnlockSubmit},
					{"field", first.form.fields[0].label, m.BitwardenMasterPassword},
				} {
					t.Run(part.name, func(t *testing.T) {
						if part.actual != part.want || !bwLocaleDrawn(after, part.want) {
							t.Errorf("form copy %q want fully drawn %q", part.actual, part.want)
						}
					})
				}
			})
		}
	}
}

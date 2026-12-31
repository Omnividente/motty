package workbench

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"motty/internal/ftpclient"
	"motty/internal/i18n"
)

// An isolated metadata-only host. It opens the production initial
// per-connection prompt, but never submits either inert draft field.
// All paths that could dial are replaced with a fake or a refusal.
func TestReview4602LanguageMatrix(t *testing.T) {
	languages := []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese}
	for _, window := range []struct {
		width, height int
		sz            interfaceTextSize
	}{{1400, 900, 14}, {820, 580, 18}} {
		for _, transport := range []struct {
			protocol hostProtocol
			mode     ftpclient.TLSMode
			name     string
		}{{protocolTelnet, "", "Telnet"}, {protocolFTP, ftpclient.TLSOff, "FTP"}, {protocolFTP, ftpclient.TLSRequired, "FTPS"}} {
			protocol, protoName := transport.protocol, transport.name
			for _, from := range languages {
				for _, to := range languages {
					if from == to {
						continue
					}
					t.Run(fmt.Sprintf("%s/%s-to-%s/%dx%d-px%d", protoName, from.String(), to.String(), window.width, window.height, window.sz), func(t *testing.T) {
						world, o := newWorld(t)
						o = withSystemLanguages(o, from.String())
						o.Group = NewGroup()
						var directCalls, ftpCalls atomic.Int32
						o.DialDirect = func(context.Context, string, string) (net.Conn, error) {
							directCalls.Add(1)
							return nil, errors.New("test refuses any network dial")
						}
						st := newTestState(t, o)
						o.WindowID = 2
						other := newTestState(t, o)
						other.Click(hitSettings)
						other.selectSettingsCategory(settingsAppearance)
						for n := 0; other.interfaceTextSize < window.sz && n < 8; n++ {
							other.Click(hitSettingsTextSizeUp)
						}
						other.selectSettingsCategory(settingsGeneral)
						if st.interfaceTextSize != window.sz || other.interfaceTextSize != window.sz || int(st.Theme().Metrics.FontSizeM+0.5) != int(window.sz) {
							t.Fatal("font size not applied to both windows")
						}
						if st.language != from || other.language != from {
							t.Fatal("initial language guard")
						}
						streams := &streamWorld{}
						streams.install(st)
						st.openFTP = func(context.Context, Host, string) (*ftpclient.Client, error) {
							ftpCalls.Add(1)
							return nil, errors.New("test refuses any FTP dial")
						}
						host := addStreamHost(st, Host{Label: "Synthetic review host", Address: "prompt-review.invalid", User: "saved-inert-name", Protocol: protocol, PromptCredentials: true, FTPMode: transport.mode})
						if !host.PromptCredentials || host.Protocol != protocol || host.Address != "prompt-review.invalid" {
							t.Fatal("synthetic host guard")
						}
						// AddStreamHost alone only changes the first window's memory. Persist
						// synthetic host metadata before opening either prompt so a settings
						// save from the second window cannot replace it with an older catalog.
						// No credentials or draft values exist at this point.
						if !st.saveResult() {
							t.Fatal("synthetic host metadata seed did not persist")
						}
						waitUntil(t, other, "second window to see synthetic host metadata", func() bool {
							h, ok := other.hostByID(host.ID)
							return ok && h.CatalogID == host.CatalogID && h.PromptCredentials && h.Protocol == host.Protocol
						})
						savedBefore, err := json.Marshal(host)
						if err != nil {
							t.Fatal(err)
						}
						vault := st.secrets.vault
						vaultCount := 0
						if vault != nil {
							vaultCount = vault.Len()
						}
						var session *Session
						if protocol == protocolTelnet {
							session = st.openHostSession(host)
						} else {
							tab := st.ensureSFTPWorkspace().openRemoteTabFromHost(1, host, "", false)
							if tab == nil {
								t.Fatal("FTPS tab not opened")
							}
							session = &tab.session
						}
						if session == nil {
							t.Fatal("session creation failed")
						}
						waitCredentials(t, st, session, 2)
						if !session.asksCredentials() || session.dialedProtocol != protocol || session.attempt > 1 || !strings.Contains(session.Address, "prompt-review.invalid") {
							t.Fatal("initial prompt identity guard")
						}
						modalID, phase, attempt := st.modalSession, session.phase, session.attempt
						guard := func() {
							t.Helper()
							if len(streams.requests()) != 0 || len(world.configs) != 0 || len(world.conns) != 0 || directCalls.Load() != 0 || ftpCalls.Load() != 0 {
								t.Fatal("a guarded dial path was called")
							}
							if st.secrets.vault != vault || (vault != nil && vault.Len() != vaultCount) {
								t.Fatal("test vault identity/count changed")
							}
							saved, ok := st.hostByID(host.ID)
							if !ok {
								t.Fatal("host disappeared")
							}
							bytes, err := json.Marshal(saved)
							if err != nil || string(bytes) != string(savedBefore) {
								t.Fatal("saved synthetic host metadata changed")
							}
							if session.pendingSecretValue != "" || session.pendingCredentialID != "" || session.typedPassword != "" || session.typedPendingValue != "" {
								t.Fatal("credential staged for saving or sharing")
							}
						}
						guard()
						d := modalEventDriverSize(t, st, window.width, window.height)
						must := func(err error) {
							t.Helper()
							if err != nil {
								t.Fatal(err)
							}
						}
						must(d.Advance(300 * time.Millisecond))
						clickPaintedHit(t, d, hitPasswordFields.At(1))
						must(d.Type("draft-user-marker"))
						clickPaintedHit(t, d, hitPasswordFields.At(2))
						must(d.Type("draft-password-marker"))
						clickPaintedHit(t, d, hitPasswordFields.At(1))
						must(d.SelectText(2, 7))
						must(d.Paint())
						edits := []*text.Editor{&st.passwordFields[0], &st.passwordFields[1]}
						fields := []*dialogField{&st.passwordInputs[0], &st.passwordInputs[1]}
						values := []string{edits[0].String(), edits[1].String()}
						if values[0] != "draft-user-marker" || values[1] != "draft-password-marker" {
							t.Fatal("synthetic field typing failed")
						}
						sel := []text.Range{edits[0].Selection(), edits[1].Selection()}
						carets := []int{edits[0].Caret(), edits[1].Caret()}
						focus := d.Snapshot().Focused
						if focus != hitPasswordFields.At(1) {
							t.Fatalf("focus precondition %v", focus)
						}
						invariant := func() {
							t.Helper()
							if st.modal != modalPassword || st.modalSession != modalID || st.promptSession() != session || session.phase != phase || session.attempt != attempt || !session.asksCredentials() ||
								len(st.passwordFields) != 2 || len(st.passwordInputs) != 2 || len(st.passwordQuestions) != 2 || st.passwordQuestions[0].Secret || !st.passwordQuestions[1].Secret || fields[0].input.Secure || !fields[1].input.Secure ||
								st.secrets.canSave || st.secrets.save || st.passwordCredential != "" || st.passwordCredentialOpen || len(st.passwordCredentialCandidates(session)) != 0 ||
								st.passwordError != "" || d.Snapshot().Focused != focus {
								t.Fatal("prompt state, identity, secrecy, save option, or focus changed")
							}
							for i := range edits {
								if &st.passwordFields[i] != edits[i] || &st.passwordInputs[i] != fields[i] || edits[i].String() != values[i] || edits[i].Selection() != sel[i] || edits[i].Caret() != carets[i] {
									t.Fatal("field pointer, draft, selection or caret changed")
								}
							}
							guard()
						}
						invariant()
						flat := func(s string) string { return strings.Join(strings.Fields(s), "") }
						capture := func() string {
							t.Helper()
							var lines []string
							for _, line := range d.Snapshot().Labels {
								if line.Layer >= dialogLayer && line.Layer < tooltipLayer && line.Bounds.Width > 0 && line.Bounds.Height > 0 {
									lines = append(lines, line.Value)
								}
							}
							return flat(strings.Join(lines, ""))
						}
						format := func(loc i18n.Language) (string, string) {
							m := i18n.For(loc)
							target := protoName + " " + session.Address
							desc := fmt.Sprintf(m.CredentialsOnceFmt, target)
							warning := ""
							if protocol == protocolTelnet {
								warning = m.Tools.TelnetPlaintext
							} else if protoName == "FTP" {
								warning = m.Tools.FTPPlaintext
							}
							return desc, warning
						}
						hitLabel := func(id gfx.ID) string {
							t.Helper()
							for _, h := range d.Snapshot().Hits {
								if h.ID == id && !h.IsLabel && !h.Backdrop && h.Bounds.Width > 0 && h.Bounds.Height > 0 {
									return h.Label
								}
							}
							t.Fatalf("field hit %v absent", id)
							return ""
						}
						button := func(label string) gfx.Hit {
							t.Helper()
							for _, h := range d.Snapshot().Hits {
								if h.Role == gfx.RoleButton && h.Label == label && !h.IsLabel && !h.Backdrop && h.Bounds.Width > 0 && h.Bounds.Height > 0 && h.Scope == dialogScope {
									return h
								}
							}
							t.Fatalf("dialog button %q absent", label)
							return gfx.Hit{}
						}
						captureCheck := func(loc i18n.Language, phaseName string, old i18n.Language, after bool) {
							t.Helper()
							must(d.Paint())
							invariant()
							m := i18n.For(loc)
							drawn := capture()
							contains := func(s string) bool { return s != "" && strings.Contains(drawn, flat(s)) }
							base, warning := format(loc)
							full := base
							if warning != "" {
								full += "\n" + warning
							}
							oldDesc, oldWarning := format(old)
							userLabel, passLabel := hitLabel(hitPasswordFields.At(1)), hitLabel(hitPasswordFields.At(2))
							if !contains(m.ConnStepLogin) || !contains(m.Cancel) || !contains(m.Connect) {
								t.Fatalf("%s live title or footer paint missing (current title=%q cancel=%q connect=%q)", phaseName, m.ConnStepLogin, m.Cancel, m.Connect)
							}
							button(m.Cancel)
							button(m.Connect)
							if passLabel != m.PasswordLabel {
								t.Fatalf("%s live password label=%q want %q", phaseName, passLabel, m.PasswordLabel)
							}
							if protoName == "FTPS" {
								for _, lg := range []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese} {
									x := i18n.For(lg)
									if contains(x.Tools.TelnetPlaintext) || contains(x.Tools.FTPPlaintext) {
										t.Fatal("FTPS prompt contains a cleartext warning")
									}
								}
							}
							t.Logf("%s protocol=%s locale=%s expected-description=%q expected-warning=%q stored-description=%q visible-desc=%v visible-full-warning=%v previous-desc=%v previous-warning=%v current-user-label=%q actual-user-label=%q password-label=%q footer=%q/%q", phaseName, protoName, loc, base, warning, st.passwordDescription, contains(base), contains(warning), after && contains(oldDesc), after && contains(oldWarning), m.FieldUser, userLabel, passLabel, m.Cancel, m.Connect)
							// Strict oracle: the whole exact description, including the conditional
							// warning, must update; previous language must be absent in drawn dialog.
							if !contains(base) || warning != "" && !contains(warning) {
								t.Errorf("%s current description/conditional warning missing or incomplete (full expected=%q)", phaseName, full)
							}
							if after && (flat(oldDesc) != flat(base) && contains(oldDesc) || oldWarning != "" && flat(oldWarning) != flat(warning) && contains(oldWarning)) {
								t.Errorf("%s previous-language description or warning still present", phaseName)
							}
							if userLabel != m.FieldUser || !contains(m.FieldUser) {
								t.Errorf("%s app-owned user label is not current: hit=%q want=%q", phaseName, userLabel, m.FieldUser)
							}
							if after && m.FieldUser != i18n.For(old).FieldUser && userLabel == i18n.For(old).FieldUser {
								t.Logf("%s prior user label retained exactly", phaseName)
							}
						}
						captureCheck(from, "before switch", from, false)
						clickSettingsChoice(t, other, other.settingsLanguageLabel(to))
						must(d.Paint())
						if st.language != to {
							t.Fatal("language change did not reach first window")
						}
						captureCheck(to, "same prompt after switch", from, true)
						t.Logf("state preserved: session ID=%d phase=%v attempt=%d both editor/input pointers, both inert draft fields, username unmasked/password masked, focus=%v selections=%v carets=%v; save/bind=false; stream/FTP/direct/SSH dials=0; vault count unchanged", modalID, phase, attempt, focus, sel, carets)
						cancel := button(i18n.For(to).Cancel)
						must(d.Click(cancel.Bounds.X+cancel.Bounds.Width/2, cancel.Bounds.Y+cancel.Bounds.Height/2))
						st.Wake()
						must(d.Paint())
						if st.modal != modalNone {
							t.Fatal("Cancel did not dismiss prompt")
						}
						guard()
						t.Log("actual Cancel dismissed without Connect or any guarded dial")
					})
				}
			}
		}
	}
}

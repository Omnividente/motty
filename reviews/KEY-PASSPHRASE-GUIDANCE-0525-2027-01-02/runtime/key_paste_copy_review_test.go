package workbench

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/headless"
	"motty/internal/i18n"
	"motty/internal/keyidentity"
)

// Match whole paint rows in order. Only spaces at layout-generated line
// breaks may be removed; interior spaces and punctuation stay significant.
func keyPasteCopyRows(view *headless.Session, want string) int {
	rows := view.Snapshot().Texts
	for start := range rows {
		rest := want
		for i := start; i < len(rows); i++ {
			r := rows[i]
			if r.Value == "" || !strings.HasPrefix(rest, r.Value) || r.HasClip && !rectContains(r.ClipOf, r.Bounds) || r.Bounds.X < 0 || r.Bounds.Y < 0 || r.Bounds.Right() > 1400 || r.Bounds.Bottom() > 900 {
				break
			}
			rest = strings.TrimLeft(strings.TrimPrefix(rest, r.Value), " ")
			if rest == "" {
				return i - start + 1
			}
		}
	}
	return 0
}

func TestReviewKeyPasteCopy(t *testing.T) {
	locales := []struct {
		l            i18n.Language
		old, neutral string
	}{
		{i18n.English, "This private key is not encrypted. Clear the passphrase to continue.", "A passphrase cannot be saved for this key. Clear the passphrase field to continue."},
		{i18n.Russian, "Этот закрытый ключ не зашифрован. Очистите поле парольной фразы, чтобы продолжить.", "Для этого ключа нельзя сохранить парольную фразу. Очистите поле парольной фразы, чтобы продолжить."},
		{i18n.Chinese, "此私钥未加密，请清空口令后继续。", "无法为此密钥保存口令。请清空口令字段后继续。"},
		{i18n.TraditionalChinese, "此私密金鑰未加密，請清空密碼後繼續。", "無法為此金鑰儲存密碼。請清空密碼欄位後繼續。"},
	}
	// These are the two fixture builders used by the unmodified stock
	// TestPasteKeyPassphraseNotNeeded. Nothing below logs input or key data.
	cases := []struct {
		name    string
		data    []byte
		enc, sk bool
	}{
		{"plain", identityPEM(t, ""), false, false},
		{"stock-encrypted-handle", encryptedSecurityKeyPEM(), true, true},
	}
	for _, loc := range locales {
		for _, tc := range cases {
			t.Run(loc.l.String()+"/"+tc.name, func(t *testing.T) {
				s := newTestState(t, testOptions(t))
				s.setLanguage(loc.l)
				info, err := keyidentity.InspectData("", tc.data)
				if err != nil || info.Encrypted != tc.enc || info.SecurityKey != tc.sk {
					t.Fatal("stock fixture classification mismatch")
				}
				s.openPasteKeyForm()
				s.form.set(0, string(tc.data))
				s.form.set(2, " ")
				s.submitForm()
				got := s.form.dialogError
				if s.modal != modalForm || s.secrets.vault.Len() != 0 || len(s.identities) != 0 || got != s.messages.KeyPassphraseNotNeeded {
					t.Fatal("unexpected rejection or records")
				}
				if got != loc.old && got != loc.neutral {
					t.Fatal("unexpected catalog value")
				}
				if strings.ContainsRune(got, '%') {
					t.Fatal("unexpected format specifier")
				}
				view := openWorkbenchHeadless(t, s)
				n := keyPasteCopyRows(view, got)
				if n == 0 {
					t.Fatal("whole catalog message not found in unclipped paint rows")
				}
				variant := "old"
				if got == loc.neutral {
					variant = "neutral"
				}
				t.Logf("fixture=%s lang=%s encrypted=%t handle=%t dialog=open records=0 identities=0 copy=%s paintRows=%d", tc.name, loc.l, info.Encrypted, info.SecurityKey, variant, n)
				if tc.enc && got == loc.old {
					t.Error("painted copy claims an encrypted stock fixture is not encrypted")
				}
			})
		}
	}
}

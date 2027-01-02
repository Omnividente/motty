package workbench

import (
	"motty/internal/i18n"
	"os"
	"strings"
	"testing"
)

// Uses only the existing upstream test fixture; never prints or serializes input contents.
func TestIndependentPasteKeyGuidanceFrame(t *testing.T) {
	stage := os.Getenv("GUIDANCE_STAGE")
	if stage != "stock" && stage != "candidate" {
		t.Fatal("set GUIDANCE_STAGE=stock or candidate")
	}
	for _, tc := range []struct {
		lang                 i18n.Language
		label, before, after string
	}{
		{i18n.English, "Passphrase (optional)", "This private key is not encrypted. Clear the passphrase to continue.", "A passphrase cannot be saved for this key. Clear the passphrase field to continue."},
		{i18n.Russian, "Парольная фраза (необязательно)", "Этот закрытый ключ не зашифрован. Очистите поле парольной фразы, чтобы продолжить.", "Для этого ключа нельзя сохранить парольную фразу. Очистите поле парольной фразы, чтобы продолжить."},
		{i18n.Chinese, "口令（可选）", "此私钥未加密，请清空口令后继续。", "无法为此密钥保存口令。请清空口令字段后继续。"},
		{i18n.TraditionalChinese, "密碼（可選）", "此私密金鑰未加密，請清空密碼後繼續。", "無法為此金鑰儲存密碼。請清空密碼欄位後繼續。"},
	} {
		t.Run(tc.lang.String(), func(t *testing.T) {
			s := newTestState(t, testOptions(t))
			s.setLanguage(tc.lang)
			s.openPasteKeyForm()
			s.form.set(0, string(encryptedSecurityKeyPEM()))
			s.form.set(2, " ")
			if s.secrets.vault.Len() != 0 || s.form.fields[2].label != tc.label {
				t.Fatal("precondition: unexpected initial form")
			}
			serial := s.formSerial
			s.submitForm()
			want := tc.before
			if stage == "candidate" {
				want = tc.after
			}
			if s.formSerial != serial || s.modal != modalForm || s.form.dialogError != want || s.secrets.vault.Len() != 0 {
				t.Fatal("rejection, text or zero-write check failed")
			}
			d := modalEventDriverSize(t, s, 820, 580)
			if err := d.Paint(); err != nil {
				t.Fatal(err)
			}
			frame := d.Snapshot()
			remaining := want
			n := 0
			for _, txt := range frame.Texts {
				part := txt.Value
				if part == "" || !strings.HasPrefix(remaining, part) {
					continue
				}
				r := txt.Bounds
				if r.Width <= 0 || r.Height <= 0 || r.X < -.5 || r.Y < -.5 || r.X+r.Width > 820.5 || r.Y+r.Height > 580.5 {
					t.Fatal("message fragment outside viewport")
				}
				if txt.HasClip {
					c := txt.ClipOf
					if r.X < c.X-.5 || r.Y < c.Y-.5 || r.X+r.Width > c.X+c.Width+.5 || r.Y+r.Height > c.Y+c.Height+.5 {
						t.Fatal("message fragment clipped")
					}
				}
				n++
				remaining = strings.TrimLeft(strings.TrimPrefix(remaining, part), " ")
				if remaining == "" {
					break
				}
			}
			if remaining != "" || n == 0 {
				t.Fatalf("expected complete guidance frame; accepted fragments=%d", n)
			}
			t.Logf("GUIDANCE stage=%s locale=%s label=%q message=%q visible_fragments=%d dialog=retained vault_records=0", stage, tc.lang, tc.label, want, n)
		})
	}
}

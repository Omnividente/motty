package workbench

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"motty/internal/ftpclient"
	"motty/internal/i18n"
	"motty/internal/sessionimport"
)

type xftpWarningFixture struct {
	name, data string
}

func xftpWarningPaintContains(painted, wanted string) bool {
	return strings.Contains(strings.Join(strings.Fields(painted), ""), strings.Join(strings.Fields(wanted), ""))
}

func TestXftpImportWarningLocale(t *testing.T) {
	const valid = "[Connection]\nHost=fixture.example.invalid\nProtocol=FTP\nPort=2121\nUserName=sample\nDescription=synthetic note\n"
	const missingHost = "[Connection]\nProtocol=SFTP\n"
	const invalidPort = "[Connection]\nHost=port.example.invalid\nProtocol=SFTP\nPort=65536\n"
	const unknownProtocol = "[Connection]\nHost=other.example.invalid\nProtocol=99\n"
	const missingEN = "not an Xftp session: missing connection host"
	const portEN = "invalid Xftp port"
	locales := []struct {
		lang          i18n.Language
		missing, port string
	}{
		{i18n.English, missingEN, portEN},
		{i18n.Russian, "в сеансе Xftp не указан адрес хоста", "недопустимый порт Xftp"},
		{i18n.Chinese, "Xftp 会话缺少主机地址", "Xftp 端口无效"},
		{i18n.TraditionalChinese, "Xftp 工作階段缺少主機位址", "Xftp 連接埠無效"},
	}
	for _, loc := range locales {
		for _, kind := range []string{"files", "folder", "archive"} {
			t.Run(loc.lang.String()+"/"+kind, func(t *testing.T) {
				dir := t.TempDir()
				first, second, third, fourth := "1-valid.xfp", "2-missing-%s.xfp", "3-port-%d.xfp", "4-unsupported.xfp"
				if kind == "folder" {
					first, second, third, fourth = "Lab/"+first, "Lab/"+second, "Lab/"+third, "Lab/"+fourth
				}
				if kind == "archive" {
					first, second, third, fourth = "Lab/"+first, "Lab/2-missing:%s.xfp", "Lab/"+third, "Lab/"+fourth
				}
				entries := []xftpWarningFixture{{first, valid}, {second, missingHost}, {third, invalidPort}, {fourth, unknownProtocol}}
				var inputs []string
				var rawWarning, rawName string
				if kind == "archive" {
					archivePath := filepath.Join(dir, "fixture.xts")
					f, err := os.Create(archivePath)
					if err != nil {
						t.Fatal(err)
					}
					z := zip.NewWriter(f)
					for _, entry := range entries {
						item, err := z.Create(entry.name)
						if err != nil {
							t.Fatal(err)
						}
						if _, err := item.Write([]byte(entry.data)); err != nil {
							t.Fatal(err)
						}
					}
					if err := z.Close(); err != nil {
						t.Fatal(err)
					}
					if err := f.Close(); err != nil {
						t.Fatal(err)
					}
					inputs = []string{archivePath}
				} else {
					for _, entry := range entries {
						p := filepath.Join(dir, filepath.FromSlash(entry.name))
						if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(p, []byte(entry.data), 0600); err != nil {
							t.Fatal(err)
						}
						inputs = append(inputs, p)
					}
					if kind == "folder" {
						inputs = []string{dir}
					} else {
						missing := filepath.Join(dir, "read-%s.xfp")
						_, err := os.Stat(missing)
						if err == nil {
							t.Fatal("missing raw-error fixture exists")
						}
						rawName = filepath.Base(missing)
						rawWarning = rawName + ": " + err.Error()
						inputs = append(inputs, missing)
					}
				}
				src, err := sessionimport.Parse(sessionimport.Xftp, inputs)
				if err != nil || len(src.Entries) != 1 || src.Skipped != 1 || src.Keys != 0 || src.PlainSecrets != 0 {
					t.Fatalf("parser control: %+v, %v", src, err)
				}
				rawWant := []string{second + ": " + missingEN, third + ": " + portEN}
				if rawWarning != "" {
					rawWant = append(rawWant, rawWarning)
				}
				if len(src.Warnings) != len(rawWant) {
					t.Fatalf("warning count=%d want %d", len(src.Warnings), len(rawWant))
				}
				for i, want := range rawWant {
					if src.Warnings[i] != want {
						t.Fatalf("English parser warning %d differs: %q, want %q", i, src.Warnings[i], want)
					}
				}
				world, opts := newWorld(t)
				opts.OpenFiles = func(app.OpenFileOptions) ([]string, error) { return inputs, nil }
				opts.OpenDirectory = func(app.OpenDirectoryOptions) (string, error) { return dir, nil }
				s := newTestState(t, opts)
				s.setLanguage(loc.lang)
				before := len(s.hosts)
				s.Click(hitImportSessions)
				hit := hitImportXftp
				if kind == "folder" {
					hit = hitImportXftpFolder
				}
				if s.modal != modalImportSessions {
					t.Fatal("import chooser did not open")
				}
				s.Click(hit)
				if s.modal != modalHostImportResult || len(s.hosts) != before+1 || len(world.conns) != 0 {
					t.Fatalf("import outcome modal=%v count=%d dials=%d", s.modal, len(s.hosts)-before, len(world.conns))
				}
				h := s.hosts[before]
				if h.Protocol != protocolFTP || h.FTPMode != ftpclient.TLSOff || h.Address != "fixture.example.invalid" || h.Port != 2121 || h.User != "sample" || h.Notes != "synthetic note" {
					t.Fatalf("accepted host fields: %+v", h)
				}
				if h.Group != src.Entries[0].Group {
					t.Fatalf("group=%q want %q", h.Group, src.Entries[0].Group)
				}
				result := &s.hostImportResult
				fmtSummary := fmt.Sprintf(s.messages.Tools.ImportSummaryFmt, 1, "Xftp", 0)
				fmtSkipped := fmt.Sprintf(s.messages.Tools.ImportWarningSkippedFmt, 1)
				if result.summary != fmtSummary || result.visible != 2+len(rawWant) || result.warnings[0] != fmtSkipped || result.warnings[result.visible-1] != s.messages.Tools.ImportWarningPasswords {
					t.Fatalf("summary/skip/count: %q %q %d", result.summary, result.warnings[0], result.visible)
				}
				_, texts := paintedTexts(s)
				painted := strings.Join(texts, "\n")
				for _, v := range []string{fmtSkipped, fmtSummary, result.warningsTitle} {
					if !xftpWarningPaintContains(painted, v) {
						t.Fatalf("missing visual control %q", v)
					}
				}
				if rawWarning != "" {
					if result.warnings[3] != rawWarning {
						t.Fatal("raw file-read error or warning order changed")
					}
					if !xftpWarningPaintContains(painted, rawName) {
						t.Fatalf("raw-warning filename not visible in paint: %q", painted)
					}
				}
				// Both reasons are visible via production paint, not merely present in a catalog.
				for index, data := range []struct{ name, source, expect, english string }{
					{"host", second, loc.missing, missingEN},
					{"port", third, loc.port, portEN},
				} {
					t.Run(data.name, func(t *testing.T) {
						want := data.source + ": " + data.expect
						actual := result.warnings[index+1]
						t.Logf("warning %q", actual)
						if actual != want || !xftpWarningPaintContains(painted, want) {
							t.Errorf("want painted %q, actual warning %q", want, actual)
						}
						if loc.lang != i18n.English && xftpWarningPaintContains(painted, data.source+": "+data.english) {
							t.Error("untranslated app-owned Xftp error reached dialog")
						}
					})
				}
			})
		}
	}
}

func TestXftpAllFailedDirectImportControl(t *testing.T) {
	for _, lang := range []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese} {
		t.Run(lang.String(), func(t *testing.T) {
			dir := t.TempDir()
			missing := filepath.Join(dir, "missing.xfp")
			port := filepath.Join(dir, "port.xfp")
			for _, f := range []struct{ path, data string }{{missing, "[Connection]\nProtocol=SFTP\n"}, {port, "[Connection]\nHost=test.example.invalid\nProtocol=SFTP\nPort=65536\n"}} {
				if err := os.WriteFile(f.path, []byte(f.data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			paths := []string{missing, port}
			res, err := sessionimport.Parse(sessionimport.Xftp, paths)
			if err == nil || err.Error() != "missing.xfp: not an Xftp session: missing connection host; port.xfp: invalid Xftp port" || len(res.Entries) != 0 || len(res.Warnings) != 0 {
				t.Fatalf("all failed parser behavior: %+v %v", res, err)
			}
			w, opts := newWorld(t)
			opts.OpenFiles = func(app.OpenFileOptions) ([]string, error) { return paths, nil }
			s := newTestState(t, opts)
			s.setLanguage(lang)
			before := len(s.hosts)
			s.Click(hitImportSessions)
			s.Click(hitImportXftp)
			expected := fmt.Sprintf(s.messages.ActionFeedback.ImportSessionsFailedFmt, "Xftp")
			if s.modal == modalHostImportResult || len(s.hosts) != before || s.status != expected || len(w.conns) != 0 {
				t.Fatalf("all-failed UI control: modal=%v status=%q hosts=%d", s.modal, s.status, len(s.hosts)-before)
			}
			_, texts := paintedTexts(s)
			shown := strings.Join(texts, "\n")
			if !xftpWarningPaintContains(shown, expected) {
				prefix := []rune(expected)
				prefix = prefix[:min(20, len(prefix))]
				if !xftpWarningPaintContains(shown, string(prefix)) {
					t.Fatalf("localized failure prefix not painted: %q", string(prefix))
				}
				t.Log("localized fallback exact in status; toast clipped/wrapped")
			}
		})
	}
}

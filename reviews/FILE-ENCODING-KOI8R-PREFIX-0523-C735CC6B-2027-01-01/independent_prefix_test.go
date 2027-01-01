package filecontent

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

// All text here is invented for this fixture. iconv supplies bytes independently
// of the implementation under test. Scores are intentionally observed, not frozen.
func TestIndependentPrefixRussian(t *testing.T) {
	const k = 32 << 10
	const limit = 2 << 20
	const natural = "# The editor reads a section from the document and shows the result in the current window.\n"
	const neutral = "# 002481 | 97100 | 534 | 000 |\n"
	const body = "Сегодня в мастерской меняют расписание: утро начинается с проверки сигналов.\r\n" +
		"За рекой стоит берёзовая роща, а на холме растут сосны.\n" +
		"Письмо пришло в четверг; отчёт следует подписать завтра.\r\n" +
		"Сначала прочитайте описание, затем выберите подходящий раздел.\n" +
		"Новые записи сохраняются отдельно от старых, чтобы их было легче найти.\r"
	corpus := strings.Repeat(body, 12)
	header := func(line string) string {
		const n = 40 << 10
		return strings.Repeat(line, n/len(line)) + strings.Repeat("-", n%len(line)-1) + "\n"
	}
	external := func(s, encoding string) []byte {
		t.Helper()
		c := exec.Command("iconv", "-f", "UTF-8", "-t", encoding)
		c.Stdin = strings.NewReader(s)
		b, err := c.Output()
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	type fixture struct {
		name, value, encoding, host string
		first                       int
		strict                      bool
	}
	cases := []fixture{
		{"short-auto", corpus, "KOI8-R", "", 0, false},
		{"long-neutral-auto", header(neutral) + corpus, "KOI8-R", "", 40 << 10, false},
		{"long-natural-auto", header(natural) + corpus, "KOI8-R", "", 40 << 10, false},
		{"long-natural-host", header(natural) + corpus, "KOI8-R", "KOI8-R", 40 << 10, true},
		{"long-natural-explicit-latin", header(natural) + corpus, "KOI8-R", "ISO-8859-1", 40 << 10, false},
		{"ascii-auto", header(neutral) + "end\n", "UTF-8", "", -1, true},
		{"utf8-host", header(natural) + corpus, "UTF-8", "KOI8-R", 40 << 10, true},
	}
	for _, b := range []struct{ name, line string }{{"neutral", neutral}, {"natural", natural}} {
		for _, at := range []int{k - 1, k, k + 1} {
			s := header(b.line)
			s = s[:at] + "я" + s[at+1:] + corpus
			cases = append(cases, fixture{fmt.Sprintf("%s-first-%d", b.name, at), s, "KOI8-R", "", at, false})
		}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data := external(c.value, c.encoding)
			first := bytes.IndexFunc(data, func(r rune) bool { return r >= 128 })
			if first != c.first {
				t.Fatalf("fixture first=%d want=%d", first, c.first)
			}
			expected := strings.ReplaceAll(strings.ReplaceAll(c.value, "\r\n", "\n"), "\r", "\n")
			doc, err := DecodeDocument(data, c.host, limit)
			if errors.Is(err, ErrChooseEncoding) {
				t.Logf("ROW case=%s first=%d state=chooser encoding=none unicode=NA bytes=NA breaks=NA", c.name, first)
				if c.strict {
					t.Fatal("unambiguous control required")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			out, err := Encode(doc.Value, doc.Format, limit)
			if err != nil {
				t.Fatal(err)
			}
			right := doc.Value == expected
			equal := bytes.Equal(out, data)
			b := strings.Count(c.value, "\n") + strings.Count(c.value, "\r") - strings.Count(c.value, "\r\n")
			breaks := len(doc.Format.Breaks) == b
			t.Logf("ROW case=%s first=%d state=decoded encoding=%s unicode=%t bytes=%t breaks=%t", c.name, first, doc.Format.Encoding, right, equal, breaks)
			if !equal || !breaks || (c.strict && (!right || doc.Format.Encoding != c.encoding)) {
				t.Fatal("round-trip or explicit/unambiguous control failed")
			}
		})
	}
}

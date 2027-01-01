package filecontent

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/saintfish/chardet"
)

// This probe uses the real internal sample builder in c735cc6b only.
// Measure the sampled bytes, not just the input or the eventual text.
func TestIndependentSampleWindow(t *testing.T) {
	const line = "# The editor reads a section from the document and shows the result in the current window.\n"
	const n = 40 << 10
	header := strings.Repeat(line, n/len(line)) + strings.Repeat("-", n%len(line)-1) + "\n"
	body := strings.Repeat("В справочнике отмечены старые имена улиц и названия деревень.\r\nСейчас таблица открыта только для чтения.\n", 23)
	for _, tc := range []struct {
		name string
		at   int
	}{{"tail-only", -1}, {"last-inside", 32767}, {"first-outside", 32768}} {
		text := header + body
		if tc.at >= 0 {
			text = text[:tc.at] + "я" + text[tc.at+1:]
		}
		c := exec.Command("iconv", "-f", "UTF-8", "-t", "KOI8-R")
		c.Stdin = strings.NewReader(text)
		data, err := c.Output()
		if err != nil {
			t.Fatal(err)
		}
		sample := detectionSample(data, 32<<10)
		high := func(input []byte) int {
			n := 0
			for _, b := range input {
				if b >= 128 {
					n++
				}
			}
			return n
		}
		ranks, err := chardet.NewTextDetector().DetectAll(sample)
		if err != nil || len(ranks) < 2 {
			t.Fatalf("missing candidate pair: %v", err)
		}
		sameHead := bytes.Equal(sample, data[:32<<10])
		first8 := sample[:min(len(sample), 8192)]
		t.Logf("WINDOW case=%s inputBytes=%d sampleBytes=%d usedHead=%t sampleHigh=%d first8192High=%d highest=%s:%d next=%s:%d", tc.name, len(data), len(sample), sameHead, high(sample), high(first8), ranks[0].Charset, ranks[0].Confidence, ranks[1].Charset, ranks[1].Confidence)
		if sameHead != (tc.at == 32767) || high(sample) == 0 || (tc.at == 32767) != (high(first8) == 0) {
			t.Fatal("unexpected sampling boundary")
		}
	}
}

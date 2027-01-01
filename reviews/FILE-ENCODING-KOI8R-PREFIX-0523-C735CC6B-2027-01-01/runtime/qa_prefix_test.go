package filecontent

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Run with MOTTY_QA_INPUTS pointing to make_inputs.py output. Semantics,
// expected encoding, result, and unchanged serialization are separate oracles.
func TestQACyrillicPrefix(t *testing.T) {
	dir := os.Getenv("MOTTY_QA_INPUTS")
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var cases []struct{ Name, Preferred, Encoding string }
	if err := json.Unmarshal(read("cases.json"), &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			data, want := read(c.Name+".bin"), read(c.Name+".utf8")
			first := -1
			for i, b := range data {
				if b >= 128 {
					first = i
					break
				}
			}
			d, err := DecodeDocument(data, c.Preferred, 1<<20)
			if errors.Is(err, ErrChooseEncoding) {
				t.Logf("case=%s preferred=%q bytes=%d high=%d result=chooser selected=- unicode=NA expectedEncoding=NA noOpBytes=NA breaks=NA", c.Name, c.Preferred, len(data), first)
				return
			}
			if err != nil {
				t.Fatalf("unanticipated decode error: %v", err)
			}
			saved, err := Encode(d.Value, d.Format, 1<<20)
			if err != nil {
				t.Fatal(err)
			}
			pair, lf := bytes.Count(data, []byte("\r\n")), bytes.Count(data, []byte("\n"))-bytes.Count(data, []byte("\r\n"))
			gotPair, gotLF := 0, 0
			for _, b := range d.Format.Breaks {
				switch b {
				case "\r\n":
					gotPair++
				case "\n":
					gotLF++
				}
			}
			ok, enc, round, breaks := bytes.Equal([]byte(d.Value), want), d.Format.Encoding == c.Encoding, bytes.Equal(saved, data), gotPair == pair && gotLF == lf
			t.Logf("case=%s preferred=%q bytes=%d high=%d result=decoded selected=%s unicode=%t expectedEncoding=%t noOpBytes=%t breaks=%t(crlf=%d,lf=%d)", c.Name, c.Preferred, len(data), first, d.Format.Encoding, ok, enc, round, breaks, pair, lf)
			// Incorrect host encoding is deliberate. Do not turn a reversible
			// misdecoding into a false semantic pass; automatic rows are observations.
			switch c.Name {
			case "ascii", "utf8-long", "koi-long-host-koi", "koi-before-host-koi":
				if !ok || !enc || !round || !breaks {
					t.Fatal("unambiguous control failed")
				}
			case "koi-long-host-latin1":
				if ok || enc || !round || !breaks || d.Format.Encoding != "ISO-8859-1" {
					t.Fatal("configured wrong-charset control not distinguished")
				}
			}
			if !round || !breaks {
				t.Fatal(fmt.Sprintf("unmodified encode/line ending mismatch in %s", c.Name))
			}
		})
	}
}

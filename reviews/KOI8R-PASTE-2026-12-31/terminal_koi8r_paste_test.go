package charset

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// The KOI8-R fixtures below are literal bytes, not computed by EncodeInput
// or its x/text encoder. Both brackets and the final CR are part of the oracle.
func TestTerminalKOI8RPasteWitness(t *testing.T) {
	const prefix = "\x1b[200~"
	const suffix = "\x1b[201~\r"
	const mixed = "привет🎉мир"

	for _, tc := range []struct{ label, charset, input, wantHex string }{
		{"mixed", "KOI8-R", mixed, "d0d2c9d7c5d4f09f8e89cdc9d2"},
		{"pure", "KOI8-R", "приветмир", "d0d2c9d7c5d4cdc9d2"},
		{"identity", "UTF-8", mixed, "d0bfd180d0b8d0b2d0b5d182f09f8e89d0bcd0b8d180"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			body, err := hex.DecodeString(tc.wantHex)
			if err != nil {
				t.Fatal(err)
			}
			want := []byte(prefix + string(body) + suffix)
			got := EncodeInput([]byte(prefix+tc.input+suffix), tc.charset)
			controls := bytes.HasPrefix(got, []byte(prefix)) && bytes.HasSuffix(got, []byte(suffix))
			t.Logf("case=%s charset=%s controls=%t got=%x want=%x", tc.label, tc.charset, controls, got, want)
			if !bytes.Equal(got, want) {
				t.Error("outbound bytes differ")
			}
		})
	}
}

package sftpclient

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"motty/internal/ftpclient"
)

// This account serves a regular file in a temporary directory. Stat reports
// the real current size. An optional ordinary local save happens before the
// file opens; the stream always returns the complete new contents on full reads.
type healthyDocAccount struct {
	FTPAccount
	backing              string
	replacement          []byte
	sizes                []int64
	opens, closes, reads int
}

func (a *healthyDocAccount) Getwd() (string, error) { return "/", nil }
func (a *healthyDocAccount) Stat(name string) (ftpclient.Entry, error) {
	s, e := os.Stat(a.backing)
	if e != nil {
		return ftpclient.Entry{}, e
	}
	a.sizes = append(a.sizes, s.Size())
	return ftpclient.Entry{Name: "example", Size: s.Size(), Mode: 0644}, nil
}
func (a *healthyDocAccount) OpenRead(_ string, offset int64) (io.ReadCloser, error) {
	if a.replacement != nil {
		if e := os.WriteFile(a.backing, a.replacement, 0600); e != nil {
			return nil, e
		}
		a.replacement = nil
	}
	f, e := os.Open(a.backing)
	if e != nil {
		return nil, e
	}
	if _, e = f.Seek(offset, io.SeekStart); e != nil {
		f.Close()
		return nil, e
	}
	a.opens++
	return &healthyDocStream{f, a}, nil
}
func (a *healthyDocAccount) Close() error { return nil }

type healthyDocStream struct {
	f *os.File
	a *healthyDocAccount
}

func (s *healthyDocStream) Read(p []byte) (int, error) {
	n, e := s.f.Read(p)
	s.a.reads += n
	return n, e
}
func (s *healthyDocStream) Close() error { s.a.closes++; return s.f.Close() }

func TestReviewHealthyDocumentReads(t *testing.T) {
	text := []byte("Строка один.\nСтрока два.\n")
	binary := bytes.Repeat([]byte{0, 1, 2, 127, 253, 254, 255}, 6200)
	for _, tc := range []struct {
		name, op         string
		initial, current []byte
		limit            int
		cropped          bool
	}{
		{"text-unchanged", "text", text, text, 0, false},
		{"text-saved-shorter", "text", bytes.Repeat(text, 5), text, 0, false},
		{"binary-complete", "binary", binary, binary, 0, false},
		{"preview-document-saved-shorter", "document", bytes.Repeat(text, 10), text, 8192, false},
		{"readall-saved-shorter", "readall", bytes.Repeat(text, 8), text, 8192, false},
		{"readall-intentional-prefix", "readall", []byte("prefix | optional suffix"), []byte("prefix | optional suffix"), 6, true},
		{"readall-at-exact-limit", "readall", text, text, len(text), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &healthyDocAccount{backing: filepath.Join(t.TempDir(), "source")}
			if e := os.WriteFile(a.backing, tc.initial, 0600); e != nil {
				t.Fatal(e)
			}
			changed := !bytes.Equal(tc.initial, tc.current)
			if changed {
				a.replacement = bytes.Clone(tc.current)
			}
			open := func() (Remote, error) { return OpenFTP(func() (FTPAccount, error) { return a, nil }, ""), nil }
			var got []byte
			var cropped bool
			if tc.op == "readall" {
				r, _ := open()
				var e error
				got, cropped, e = ReadAll(r, "/example", tc.limit)
				if e != nil {
					t.Fatal(e)
				}
				if e = r.Close(); e != nil {
					t.Fatal(e)
				}
			} else {
				w := NewWorker(open, nil)
				defer w.Close()
				var ok bool
				var op Operation
				switch tc.op {
				case "text":
					op = OperationOpenText
					ok = w.OpenText("/example")
				case "binary":
					op = OperationOpenBinary
					ok = w.OpenBinary("/example")
				case "document":
					op = OperationOpenDocument
					ok = w.OpenDocument("/example", tc.limit)
				}
				if !ok {
					t.Fatal("request not queued")
				}
				var result Result
				select {
				case result = <-w.Results():
				case <-time.After(5 * time.Second):
					t.Fatal("no worker result")
				}
				if result.Err != nil || result.Operation != op {
					t.Fatalf("worker result: %v, %v", result.Operation, result.Err)
				}
				if tc.op == "text" {
					got = []byte(result.Document.Text)
					if result.Document.Revision.Hash != sha256.Sum256(tc.current) {
						t.Fatal("text revision does not match contents")
					}
				} else {
					got = result.Data
				}
			}
			want := tc.current
			if tc.cropped {
				want = want[:tc.limit]
			}
			if !bytes.Equal(got, want) || cropped != tc.cropped {
				t.Fatalf("returned %d bytes; cropped=%v", len(got), cropped)
			}
			disk, e := os.ReadFile(a.backing)
			if e != nil || !bytes.Equal(disk, tc.current) {
				t.Fatal("source changed during read")
			}
			if a.opens != 1 || a.closes != 1 || len(a.sizes) == 0 || a.sizes[0] != int64(len(tc.initial)) {
				t.Fatalf("open=%d close=%d stats=%v", a.opens, a.closes, a.sizes)
			}
			if changed && a.sizes[len(a.sizes)-1] != int64(len(tc.current)) {
				t.Fatalf("no current metadata observed: %v", a.sizes)
			}
			readWant := len(tc.current)
			if tc.cropped {
				readWant = tc.limit + 1
			}
			if a.reads != readWant {
				t.Fatalf("actual bytes read=%d; want=%d", a.reads, readWant)
			}
			t.Logf("case=%s stats=%v read=%d returned=%d truncated=%v source_intact=true data_closes=%d", tc.name, a.sizes, a.reads, len(got), cropped, a.closes)
		})
	}
}

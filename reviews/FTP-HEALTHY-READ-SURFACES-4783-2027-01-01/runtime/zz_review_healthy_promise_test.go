package workbench

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"motty/internal/ftpclient"
	"motty/internal/sftpclient"
)

// Only the ordinary, successful path is used. Both backends read the same
// real temporary file; the FTP adapter obtains truthful metadata from os.Stat.
type healthyPromiseCounts struct{ opens, closes, read int }
type healthyPromiseFile struct {
	file  *os.File
	count *healthyPromiseCounts
}

func (f *healthyPromiseFile) Read(b []byte) (int, error) {
	n, e := f.file.Read(b)
	f.count.read += n
	return n, e
}
func (f *healthyPromiseFile) Close() error { f.count.closes++; return f.file.Close() }
func healthyPromiseOpen(name string, off int64, c *healthyPromiseCounts) (io.ReadCloser, error) {
	f, e := os.Open(name)
	if e != nil {
		return nil, e
	}
	if _, e = f.Seek(off, io.SeekStart); e != nil {
		f.Close()
		return nil, e
	}
	c.opens++
	return &healthyPromiseFile{f, c}, nil
}

type healthyPromiseAccount struct {
	sftpclient.FTPAccount
	file  string
	c     *healthyPromiseCounts
	sizes []int64
}

func (a *healthyPromiseAccount) Stat(name string) (ftpclient.Entry, error) {
	fi, e := os.Stat(a.file)
	if e != nil {
		return ftpclient.Entry{}, e
	}
	a.sizes = append(a.sizes, fi.Size())
	return ftpclient.Entry{Name: "example", Size: fi.Size(), Mode: 0644}, nil
}
func (a *healthyPromiseAccount) OpenRead(_ string, off int64) (io.ReadCloser, error) {
	return healthyPromiseOpen(a.file, off, a.c)
}
func (a *healthyPromiseAccount) Close() error { return nil }

type healthyPromiseOther struct {
	sftpclient.Remote
	file   string
	c      *healthyPromiseCounts
	closed int
}

func (r *healthyPromiseOther) Open(_ string) (io.ReadCloser, error) {
	return healthyPromiseOpen(r.file, 0, r.c)
}
func (r *healthyPromiseOther) Close() error { r.closed++; return nil }

func TestReviewHealthyPromisedFile(t *testing.T) {
	content := []byte("Наблюдение: всё прочитано.\n")
	for _, tc := range []struct {
		name        string
		ftp, resize bool
		data        []byte
	}{
		{"ftp-unchanged", true, false, content},
		{"ftp-saved-shorter", true, true, content},
		{"ftp-empty", true, false, []byte{}},
		{"other-backend", false, false, content},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "source")
			dest := filepath.Join(dir, "copy")
			initial := tc.data
			if tc.resize {
				initial = bytes.Repeat(tc.data, 4)
			}
			if e := os.WriteFile(source, initial, 0600); e != nil {
				t.Fatal(e)
			}
			listed, e := os.Stat(source)
			if e != nil {
				t.Fatal(e)
			}
			c := &healthyPromiseCounts{}
			a := &healthyPromiseAccount{file: source, c: c}
			other := &healthyPromiseOther{file: source, c: c}
			opens := 0
			notices := 0
			ps := remotePromises(func() (sftpclient.Remote, error) {
				opens++
				if tc.ftp {
					return sftpclient.OpenFTP(func() (sftpclient.FTPAccount, error) { return a, nil }, ""), nil
				}
				return other, nil
			}, "/", []sftpclient.Entry{{Name: "пример.txt", Mode: 0644, Size: listed.Size()}}, "", func(error) { notices++ })
			if len(ps) != 1 || ps[0].Name != "пример.txt" || ps[0].Size != listed.Size() || opens != 0 {
				t.Fatal("promise metadata/laziness")
			}
			// A real save after the listing and before opening the promised bytes.
			if tc.resize {
				if e = os.WriteFile(source, tc.data, 0600); e != nil {
					t.Fatal(e)
				}
			}
			in, e := ps[0].Open()
			if e != nil {
				t.Fatal(e)
			}
			out, e := os.Create(dest)
			if e != nil {
				t.Fatal(e)
			}
			n, e := io.Copy(out, in)
			if e != nil {
				t.Fatal(e)
			}
			if e = out.Close(); e != nil {
				t.Fatal(e)
			}
			closeAtEOF := c.closes
			if e = in.Close(); e != nil {
				t.Fatal(e)
			}
			copyData, e := os.ReadFile(dest)
			if e != nil || !bytes.Equal(copyData, tc.data) {
				t.Fatal("failed to copy full promised data")
			}
			unchanged, e := os.ReadFile(source)
			if e != nil || !bytes.Equal(unchanged, tc.data) {
				t.Fatal("read changed source")
			}
			if c.read != len(tc.data) || n != int64(len(tc.data)) || c.closes != 1 || c.opens != 1 || opens != 1 || notices != 0 {
				t.Fatalf("counters=%+v copied=%d opens=%d notices=%d", c, n, opens, notices)
			}
			if tc.ftp && (closeAtEOF != 1 || len(a.sizes) == 0 || a.sizes[len(a.sizes)-1] != int64(len(tc.data))) {
				t.Fatalf("FTP close at EOF=%d sizes=%v", closeAtEOF, a.sizes)
			}
			if !tc.ftp && (closeAtEOF != 0 || other.closed != 1) {
				t.Fatalf("other close at EOF=%d remote=%d", closeAtEOF, other.closed)
			}
			t.Logf("case=%s advertised=%d delivered=%d stats=%v data_closes_at_eof=%d final_data_closes=%d exact_copy=true source_intact=true", tc.name, ps[0].Size, n, a.sizes, closeAtEOF, c.closes)
		})
	}
}

package workbench

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"motty/internal/ftpclient"
	"motty/internal/sftpclient"
)

// All bytes and metadata come from ordinary files in t.TempDir.
// No network connection or model request takes place.
type healthyTextDisk struct {
	name                          string
	change                        *string
	stats                         []int64
	opened, closed, accountClosed int
}
type healthyTextAccount struct {
	sftpclient.FTPAccount
	disk *healthyTextDisk
}
type healthyTextStream struct {
	*os.File
	disk *healthyTextDisk
}

func (s *healthyTextStream) Close() error {
	s.disk.closed++
	return s.File.Close()
}
func (d *healthyTextDisk) open() (io.ReadCloser, error) {
	if d.change != nil {
		if err := os.WriteFile(d.name, []byte(*d.change), 0600); err != nil {
			return nil, err
		}
	}
	file, err := os.Open(d.name)
	if err != nil {
		return nil, err
	}
	d.opened++
	return &healthyTextStream{file, d}, nil
}
func (a healthyTextAccount) Stat(_ string) (ftpclient.Entry, error) {
	info, err := os.Stat(a.disk.name)
	if err != nil {
		return ftpclient.Entry{}, err
	}
	a.disk.stats = append(a.disk.stats, info.Size())
	return ftpclient.Entry{Name: "note.txt", Size: info.Size(), Mode: info.Mode()}, nil
}
func (a healthyTextAccount) OpenRead(_ string, offset int64) (io.ReadCloser, error) {
	if offset != 0 {
		return nil, fmt.Errorf("unexpected offset %d", offset)
	}
	return a.disk.open()
}
func (a healthyTextAccount) Close() error { a.disk.accountClosed++; return nil }

type healthyPlainTextRemote struct {
	sftpclient.Remote
	disk *healthyTextDisk
}

func (r healthyPlainTextRemote) Open(string) (io.ReadCloser, error) { return r.disk.open() }

func TestHealthyRemoteTextAdapter(t *testing.T) {
	empty := ""
	short := "Я"
	grown := "Новый"
	const tag = "AЖB"
	longPrefix := strings.Repeat("x", maxReadChars-2) + "Я"
	cases := []struct {
		name, initial  string
		replace        *string
		cap            int
		want           string
		truncated, ftp bool
	}{
		{"exact-valid-unicode", tag, nil, 4, tag, false, true},
		{"cap-at-rune", tag, nil, 3, "AЖ", true, true},
		{"cap-in-rune", tag, nil, 2, "A�", true, true},
		{"stable-empty", "", nil, 12, "", false, true},
		{"rewritten-short", "предыдущая запись", &short, 16, "Я", false, true},
		{"rewritten-empty", "previous entry", &empty, 16, "", false, true},
		{"rewritten-longer", "А", &grown, 2, "Н", true, true},
		{"global-cap", longPrefix + "!", nil, maxReadChars + 42, longPrefix, true, true},
		{"plain-exact", tag, nil, 4, tag, false, false},
		{"plain-cap", tag, nil, 2, "A�", true, false},
		{"plain-empty", "", nil, 8, "", false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			name := filepath.Join(t.TempDir(), "note.txt")
			if err := os.WriteFile(name, []byte(c.initial), 0600); err != nil {
				t.Fatal(err)
			}
			disk := &healthyTextDisk{name: name, change: c.replace}
			var remote sftpclient.Remote = healthyPlainTextRemote{disk: disk}
			if c.ftp {
				remote = sftpclient.OpenFTP(func() (sftpclient.FTPAccount, error) { return healthyTextAccount{disk: disk}, nil }, "")
			}
			got, trunc, err := readRemoteFile(remote, "note.txt", c.cap)
			if err != nil || trunc != c.truncated || got != c.want || !utf8.ValidString(got) {
				t.Fatalf("unexpected result: bytes=%d expectedBytes=%d truncated=%v err=%v", len(got), len(c.want), trunc, err)
			}
			end := c.initial
			if c.replace != nil {
				end = *c.replace
			}
			saved, err := os.ReadFile(name)
			if err != nil || !bytes.Equal(saved, []byte(end)) {
				t.Fatal("unexpected backing file")
			}
			var stats []int64
			if c.ftp {
				stats = []int64{int64(len(c.initial)), int64(len(c.initial))}
				if len(end) < len(c.initial) && !trunc {
					stats = append(stats, int64(len(end)))
				}
				if err = remote.Close(); err != nil {
					t.Fatal(err)
				}
				if disk.accountClosed != 2 {
					t.Fatalf("accounts closed=%d", disk.accountClosed)
				}
			}
			if disk.opened != 1 || disk.closed != 1 || !slices.Equal(disk.stats, stats) {
				t.Fatalf("open=%d close=%d stats=%v", disk.opened, disk.closed, disk.stats)
			}
			t.Logf("case=%s ftp=%v file=%d→%d returned-bytes=%d truncated=%v real-stat-sizes=%v stream-closes=%d", c.name, c.ftp, len(c.initial), len(end), len(got), trunc, disk.stats, disk.closed)
		})
	}
}

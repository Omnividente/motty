package sftpclient

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Candidate-only checks of local storage contracts, not protocol tests.
func TestCandidateLocalPublish(t *testing.T) {
	for _, name := range []string{"replace_unchanged", "missing_staged_input", "new_file_appeared"} {
		t.Run(name, func(t *testing.T) {
			d := t.TempDir()
			dst := filepath.Join(d, "target")
			staged := filepath.Join(d, "staged")
			put := func(path, s string) {
				t.Helper()
				if err := os.WriteFile(path, []byte(s), 0600); err != nil {
					t.Fatal(err)
				}
			}
			read := func(path string) string {
				t.Helper()
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			var info os.FileInfo
			if name != "new_file_appeared" {
				put(dst, "original")
				var e error
				info, e = os.Lstat(dst)
				if e != nil {
					t.Fatal(e)
				}
			}
			target, e := CaptureDownloadTarget(dst, info)
			if e != nil {
				t.Fatal(e)
			}
			if name != "missing_staged_input" {
				put(staged, "completed")
			}
			if name == "new_file_appeared" {
				put(dst, "independent")
			}
			e = target.commit(staged, dst)
			switch name {
			case "replace_unchanged":
				_, se := os.Lstat(staged)
				if e != nil || !errors.Is(se, os.ErrNotExist) || read(dst) != "completed" {
					t.Fatal("normal replacement or staging invariant failed")
				}
			case "missing_staged_input":
				if !errors.Is(e, os.ErrNotExist) || read(dst) != "original" {
					t.Fatal("existing destination not preserved on absent staged input")
				}
			case "new_file_appeared":
				var conflict *ConflictError
				if !errors.As(e, &conflict) || read(dst) != "independent" || read(staged) != "completed" {
					t.Fatal("intervening local creation or retained staged input mismatch")
				}
			}
		})
	}
}

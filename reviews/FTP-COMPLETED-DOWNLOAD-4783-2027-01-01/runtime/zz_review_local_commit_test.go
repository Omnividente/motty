package sftpclient

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Observe a successful, unmodified in-memory read. The callback never changes
// the bytes, their documented size, or the successful close outcome.
type qcCloseObserver struct {
	io.ReadCloser
	note func()
}

func (r qcCloseObserver) Close() error { err := r.ReadCloser.Close(); r.note(); return err }

type qcAccount struct {
	*fakeFTP
	note func()
}

func (a *qcAccount) OpenRead(name string, offset int64) (io.ReadCloser, error) {
	r, err := a.fakeFTP.OpenRead(name, offset)
	if err != nil {
		return nil, err
	}
	return qcCloseObserver{r, a.note}, nil
}

func TestReviewCompleteLocalPublication(t *testing.T) {
	for _, tc := range []struct {
		name    string
		have    bool
		mode    ExistingPolicy
		changed bool
		content string
	}{
		{"create", false, ExistingFail, false, "draft text\n"},
		{"replace", true, ExistingReplace, false, strings.Repeat("Привет\n", 9500)},
		{"replace-with-empty", true, ExistingReplace, false, ""},
		{"refuse-existing", true, ExistingFail, false, "new"},
		{"changed-since-picker", true, ExistingReplace, true, "new"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			dst := filepath.Join(dir, "target.txt")
			old := []byte("existing local contents")
			existing := old
			if tc.have {
				if err := os.WriteFile(dst, old, 0600); err != nil {
					t.Fatal(err)
				}
			}
			fi, err := os.Lstat(dst)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
			target, err := CaptureDownloadTarget(dst, fi)
			if err != nil {
				t.Fatal(err)
			}
			if tc.changed {
				existing = []byte("edited locally after the file choice")
				if err := os.WriteFile(dst, existing, 0600); err != nil {
					t.Fatal(err)
				}
			}
			var mu sync.Mutex
			checks, fail := 0, false
			f := newFakeFTP()
			f.files["/complete.txt"] = tc.content
			a := &qcAccount{f, func() {
				got, err := os.ReadFile(dst)
				ok := errors.Is(err, os.ErrNotExist) && !tc.have || err == nil && tc.have && bytes.Equal(got, existing)
				mu.Lock()
				checks++
				fail = fail || !ok
				mu.Unlock()
			}}
			w := NewWorker(func() (Remote, error) { return OpenFTP(func() (FTPAccount, error) { return a, nil }, ""), nil }, nil)
			defer w.Close()
			id, queued := w.QueuePickedDownload("/complete.txt", dst, tc.mode, target)
			result := queueResult(t, id, queued, w)
			wantConflict := tc.have && tc.mode == ExistingFail || tc.changed
			want := []byte(tc.content)
			if wantConflict {
				var conflict *ConflictError
				if !errors.As(result.Err, &conflict) {
					t.Fatalf("expected destination conflict: %v", result.Err)
				}
				want = existing
			} else if result.Err != nil || result.Bytes != int64(len(want)) {
				t.Fatalf("valid download: bytes=%d error=%v", result.Bytes, result.Err)
			}
			got, err := os.ReadFile(dst)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("unexpected final file (%d bytes; err=%v)", len(got), err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 1 || entries[0].Name() != "target.txt" {
				t.Fatalf("unexpected directory state: %v err=%v", entries, err)
			}
			mu.Lock()
			n, bad := checks, fail
			mu.Unlock()
			if bad || (!wantConflict && n != 1) || (wantConflict && n != 0) {
				t.Fatalf("prior target at valid source close: count=%d mismatch=%v", n, bad)
			}
			if tc.have {
				fi, err := os.Stat(dst)
				if err != nil || fi.Mode().Perm() != 0600 {
					t.Errorf("original file permissions not preserved: %v", err)
				}
			}
			phase := "prior state observed"
			if n == 0 {
				phase = "not called"
			}
			t.Logf("case=%s input_bytes=%d destination_conflict=%t source_closes=%d close_checkpoint=%q final_bytes_correct=true entries=1", tc.name, len(tc.content), wantConflict, n, phase)
		})
	}
}

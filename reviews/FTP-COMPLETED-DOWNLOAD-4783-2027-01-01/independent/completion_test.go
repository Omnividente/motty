package sftpclient

import (
	"errors"
	"io"
	"testing"
)

type resultProbe struct {
	calls int
	err   error
}

func (p *resultProbe) Close() error { p.calls++; return p.err }

func TestCandidateCompletionContract(t *testing.T) {
	finalErr := errors.New("test-only finalization error")
	for _, c := range []struct {
		name           string
		ftp            bool
		read, size     int64
		closeErr, want error
		calls          int
	}{
		{"complete", true, 8, 8, nil, nil, 1},
		{"empty", true, 0, 0, nil, nil, 1},
		{"larger_than_estimate", true, 9, 8, nil, nil, 1},
		{"incomplete", true, 7, 8, nil, io.ErrUnexpectedEOF, 0},
		{"finalization_error", true, 8, 8, finalErr, finalErr, 1},
		{"other_remote_is_not_finalized_here", false, 8, 8, finalErr, nil, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			var remote Remote
			if c.ftp {
				remote = &ftpRemote{}
			}
			closer := &resultProbe{err: c.closeErr}
			got := finishFTPRead(remote, closer, c.read, c.size)
			if !errors.Is(got, c.want) || closer.calls != c.calls {
				t.Errorf("error=%v, close calls=%d; want error=%v calls=%d", got, closer.calls, c.want, c.calls)
			}
		})
	}
}

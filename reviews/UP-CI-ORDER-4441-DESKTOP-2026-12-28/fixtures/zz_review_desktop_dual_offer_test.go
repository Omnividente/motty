package workbench

import (
	"bytes"
	"sync"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"motty/internal/desktop"
)

// This fake records the image exactly as the stock fake does, then
// pauses before SetClipboardImage returns. That represents a permitted
// scheduling interval, not a production code or protocol change.
type reviewPausedImageDesktop struct {
	*fileImageDesktop
	recorded     chan struct{}
	proceed      chan struct{}
	recordedOnce sync.Once
	proceedOnce  sync.Once
}

func (r *reviewPausedImageDesktop) SetClipboardImage(png []byte) error {
	err := r.fileImageDesktop.SetClipboardImage(png)
	r.recordedOnce.Do(func() { close(r.recorded) })
	<-r.proceed
	return err
}
func (r *reviewPausedImageDesktop) release() {
	r.proceedOnce.Do(func() { close(r.proceed) })
}

func TestReviewDesktopDualOfferCompletionOrder(t *testing.T) {
	paths := copiedFiles(t, "screenshot.png")
	png := []byte("\x89PNG\r\n\x1a\nscreenshot")
	r := &reviewPausedImageDesktop{fileImageDesktop: newFileImageDesktop(), recorded: make(chan struct{}), proceed: make(chan struct{})}
	r.bothErr = desktop.ErrFilesUnsupported
	s, session := fileDesktopState(t, r, true, Options{
		ClipboardFiles:      func() ([]string, error) { return paths, nil },
		ClipboardFilesImage: func() bool { return true },
		ClipboardImagePNG:   func() ([]byte, error) { return png, nil },
	})
	defer r.release() // Always allow the test fake to return, including Fatal.
	s.pasteDesktop(session.desk, pasteEvent(app.TextPasteNoText, ""))
	// Same weak completion predicate as the stock test. It can become
	// true before the background operation returns, let alone UI drain.
	waitUntil(t, s, "stock predicate observed fallback image", func() bool { return len(r.offeredImages()) == 1 })
	select {
	case <-r.recorded:
	case <-time.After(5 * time.Second):
		t.Fatal("fake image not recorded")
	}
	if got := r.offeredImages(); len(got) != 1 || !bytes.Equal(got[0], png) {
		t.Fatal("unexpected test image recording")
	}
	f := &session.desk.files
	f.mu.Lock()
	running, results := f.running, len(f.results)
	f.mu.Unlock()
	if !running || results != 0 || !f.busy() || f.sentKey == "" || f.offeredKey != "" {
		t.Fatalf("unexpected intermediate state (running=%t pending_results=%d sentKey_nonempty=%t offeredKey_empty=%t)", running, results, f.sentKey != "", f.offeredKey == "")
	}
	t.Log("stock wait predicate true; image bytes match; worker running, 0 queued results, sentKey nonempty, offeredKey empty; original assertion would fail")
	r.release()
	waitUntil(t, s, "UI consumed actual completed fallback result", func() bool { return !f.busy() && f.sentKey != "" && f.offeredKey == f.sentKey })
	f.mu.Lock()
	running, results = f.running, len(f.results)
	f.mu.Unlock()
	if running || results != 0 {
		t.Fatal("background result not drained")
	}
	if got := r.offeredImages(); len(got) != 1 || !bytes.Equal(got[0], png) {
		t.Fatal("fallback image changed or retried")
	}
	t.Log("worker released; UI drained result, nonempty sentKey equals offeredKey, one synthetic image offer; no real clipboard or desktop connection")
}

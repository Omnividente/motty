//go:build darwin || windows || linux

package workbench

import (
	"bytes"
	"errors"
	"github.com/vivaui/viva/app"
	"motty/internal/filecontent"
	"motty/internal/i18n"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestQACyrillicEditorRecovery(t *testing.T) {
	dir := os.Getenv("MOTTY_QA_INPUTS")
	for _, name := range []string{"koi-long", "koi-before-boundary"} {
		t.Run(name, func(t *testing.T) {
			state := newTestState(t, freshOptions(t))
			state.setLanguage(i18n.Russian)
			m := state.messages.FileWindow
			read := func(p string) []byte {
				b, e := os.ReadFile(p)
				if e != nil {
					t.Fatal(e)
				}
				return b
			}
			raw := read(filepath.Join(dir, name+".bin"))
			want := read(filepath.Join(dir, name+".utf8"))
			doc := &fileDocument{owner: state, cacheKey: "local:example", name: "example.txt", local: true, raw: raw, previewMB: 10}
			ev := decodeFileEvent(doc, raw, nil)
			if name == "koi-long" {
				if !errors.Is(ev.err, filecontent.ErrChooseEncoding) {
					t.Fatalf("expected chooser, got format %s / %v", ev.decoded.Format.Encoding, ev.err)
				}
			} else if ev.err != nil || ev.decoded.Format.Encoding != "ISO-8859-1" || ev.decoded.Value == string(want) {
				t.Fatal("wrong Latin1 baseline not reproduced")
			}
			doc.setText(ev.decoded, ev.err)
			state.openDocumentInMainTab(doc)
			ed := openWorkbenchHeadless(t, state)
			must := func(e error) {
				if e != nil {
					t.Fatal(e)
				}
			}
			if name == "koi-long" {
				if doc.ready || doc.canEditCode() || doc.footerStatus() != m.ChooseEncoding {
					t.Fatalf("chooser did not guard initial editing")
				}
				t.Logf("case=%s initial=chooser ready=false editable=false footer=%q", name, doc.footerStatus())
				must(ed.Keys("Escape"))
				must(ed.Rest())
				if doc.ready || doc.canEditCode() {
					t.Fatal("cancel unlocked undecoded text")
				}
				clickRectCenter(t, ed, findPaintedText(t, ed, m.Encoding+":"))
				must(ed.Type("KOI8-R"))
				must(ed.Keys("Enter"))
			} else {
				if !doc.ready || doc.dirty() || doc.editor.String() == string(want) {
					t.Fatal("incorrect initial Latin1 display was not reproduced")
				}
				t.Logf("case=%s initial=%s exactUnicode=false dirty=false menu=%q", name, doc.format.Encoding, m.ReopenEncoding)
				must(ed.ClickLabel(m.ReloadOptions))
				must(ed.ClickLabel(m.ReopenEncoding + "…"))
				must(ed.Rest())
				if !ed.HasText(m.ReopenEncoding) {
					t.Fatal("reopen dialog missing")
				}
				must(ed.ClickLabel(m.Encoding))
				must(ed.Type("KOI8-R"))
				must(ed.ClickLabel("KOI8-R"))
				must(ed.ClickLabel(m.Reopen))
			}
			must(ed.Rest())
			deadline := time.Now().Add(5 * time.Second)
			for doc.busy && time.Now().Before(deadline) {
				state.pumpFileWindows()
				time.Sleep(time.Millisecond)
			}
			if !doc.ready || doc.busy || doc.dirty() || doc.sourceFormat.Encoding != "KOI8-R" || doc.format.Encoding != "KOI8-R" || doc.editor.String() != string(want) {
				t.Fatalf("recovery ready=%t busy=%t dirty=%t encoding=%s source=%s unicode=%t", doc.ready, doc.busy, doc.dirty(), doc.format.Encoding, doc.sourceFormat.Encoding, doc.editor.String() == string(want))
			}
			path := filepath.Join(t.TempDir(), "copy.txt")
			picks := 0
			state.options.SaveFile = func(app.SaveFileOptions) (string, error) { picks++; return path, nil }
			doc.saveAs(false)
			saved := read(path)
			if !bytes.Equal(saved, raw) || picks != 1 || doc.dirty() {
				t.Fatal("Save As did not preserve untouched bytes")
			}
			t.Logf("case=%s manual=KOI8-R source=KOI8-R exactUnicode=true clean=true tempSaveAsBytes=%d identical=true chooserCalls=%d", name, len(saved), picks)
		})
	}
}

package linux

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/internal/platform"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unicode"
)

type qaGrid struct {
	Value, Primary                                       string
	Fallbacks                                            []string
	Width, Height, FontSize, Weight, CellWidth, Baseline float32
	Runs                                                 []gfx.TextRun
}

func TestQAMixedGridRasters(t *testing.T) {
	dir := os.Getenv("QA_PROFILE")
	mode := os.Getenv("QA_MODE")
	if dir == "" || (mode != "system" && mode != "named") {
		t.Fatal("requires isolated fixture and mode")
	}
	const primary = "DejaVu Sans Mono"
	const chosen = "Z Proof Chosen"
	const control = "A Proof Control"
	if systemMonoFamily() != primary {
		t.Fatal("bad fixture primary", systemMonoFamily())
	}
	all := FontFamilies()
	mono := MonospaceFamilies()
	if !slices.Equal(mono, []string{primary}) || len(all) != 3 || !slices.Contains(all, chosen) || !slices.Contains(all, control) || !slices.Contains(all, primary) {
		t.Fatal("unexpected installed/fontconfig fixtures", all, mono)
	}
	services, err := newTextServices()
	if err != nil {
		t.Fatal(err)
	}
	defer services.close()
	read := func(stage string) qaGrid {
		var a qaGrid
		b, err := os.ReadFile(filepath.Join(dir, stage+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(b, &a); err != nil {
			t.Fatal(err)
		}
		return a
	}
	b, c, r := read("base"), read("chosen"), read("reopen")
	base := gfx.MonoSystem
	if mode == "named" {
		base = gfx.MonoFamily(primary)
	}
	for i, a := range []qaGrid{b, c, r} {
		if a.Value != b.Value || a.Value == "" || a.Primary != gfx.MonoFamilyName(base) || !slices.Equal(a.Runs, b.Runs) || a.FontSize != b.FontSize || a.Weight != b.Weight || a.CellWidth != b.CellWidth || a.Height != b.Height || a.Width != b.Width || a.Baseline != b.Baseline {
			t.Fatalf("workbench geometry/text/runs changed at %d: %+v", i, a)
		}
		if (i == 0 && len(a.Fallbacks) != 0) || (i != 0 && !slices.Equal(a.Fallbacks, []string{chosen})) {
			t.Fatal("incorrect captured face stack")
		}
	}
	stack := gfx.MonoStack(base, c.Fallbacks...)
	wb, hb, err := MeasureMono(b.FontSize, base)
	if err != nil {
		t.Fatal(err)
	}
	wc, hc, err := MeasureMono(c.FontSize, stack)
	if err != nil || wc != wb || hc != hb || wb <= 0 || hb <= 0 {
		t.Fatal("native cell metrics changed", wb, hb, wc, hc, err)
	}
	w, h := int(math.Ceil(float64(b.Width))), int(math.Ceil(float64(b.Height)))
	draw := func(a qaGrid, f gfx.MonoFace) []byte {
		label := platform.TextLabel{Value: a.Value, Width: a.Width, Height: a.Height, FontSize: a.FontSize, Weight: a.Weight, Mono: true, MonoFace: f, CellWidth: a.CellWidth, Baseline: a.Baseline, Runs: a.Runs}
		p, _, err := services.Rasterize(label, 1, 0, w, h, false)
		if err != nil || len(p) != 4*w*h {
			t.Fatal("raster", err, len(p), w, h)
		}
		return bytes.Clone(p)
	}
	db, dc, dr := draw(b, base), draw(c, stack), draw(r, gfx.MonoStack(base, r.Fallbacks...))
	if !bytes.Equal(dc, dr) || bytes.Equal(db, dc) {
		t.Fatal("mixed-line rasters fail expected relations")
	}
	defaultOracle := draw(b, gfx.MonoStack(base, control))
	positiveOracle := draw(b, gfx.MonoFamily(chosen))
	negativeOracle := draw(b, gfx.MonoFamily(control))
	if !bytes.Equal(defaultOracle, db) {
		t.Fatal("automatic Han was not the distinct control")
	}
	crop := func(p []byte, x0, x1 int) []byte {
		if x0 < 0 || x1 > w || x1 <= x0 {
			t.Fatal("invalid range", x0, x1, w)
		}
		q := make([]byte, 0, 4*h*(x1-x0))
		for y := 0; y < h; y++ {
			q = append(q, p[4*(y*w+x0):4*(y*w+x1)]...)
		}
		return q
	}
	off := 0
	start, end, matched := -1, -1, 0
	for _, run := range b.Runs {
		piece := b.Value[off : off+int(run.Bytes)]
		off += int(run.Bytes)
		rr := []rune(piece)
		if len(rr) != 1 || !unicode.Is(unicode.Han, rr[0]) {
			continue
		}
		if (rr[0] == '漢' && run.Column != 14) || (rr[0] == '字' && run.Column != 16) {
			t.Fatalf("wrong Han column %U: %d", rr[0], run.Column)
		}
		if run.Cells != 2 {
			t.Fatal("non-double Han run", piece, run)
		}
		l := int(math.Round(float64(float32(run.Column) * b.CellWidth)))
		u := int(math.Round(float64(float32(run.Column+run.Cells) * b.CellWidth)))
		if start < 0 {
			start = l
		}
		end = u
		cb, cc, pc, nc := crop(db, l, u), crop(dc, l, u), crop(positiveOracle, l, u), crop(negativeOracle, l, u)
		if !bytes.Equal(cb, nc) || !bytes.Equal(cc, pc) || bytes.Equal(cb, cc) || bytes.Equal(cc, make([]byte, len(cc))) || bytes.Equal(cb, make([]byte, len(cb))) {
			t.Fatalf("Han U+%04X does not identify separate face via unique raster: b=%x c=%x p=%x n=%x", rr[0], sha256.Sum256(cb), sha256.Sum256(cc), sha256.Sum256(pc), sha256.Sum256(nc))
		}
		fmt.Printf("QA raster mode=%s char=U+%04X columns=%d:%d base=control:%x chosen=target:%x\n", mode, rr[0], run.Column, run.Column+run.Cells, sha256.Sum256(cb), sha256.Sum256(cc))
		matched++
	}
	if matched != 2 || !bytes.Equal(crop(db, 0, start), crop(dc, 0, start)) || !bytes.Equal(crop(db, end, w), crop(dc, end, w)) {
		t.Fatal("non-Han pixels changed or Han witnesses incomplete")
	}
	fmt.Printf("QA raster mode=%s native-cell=%.3fx%.3f unchanged=true whole-grid=%dx%d reloaded-pixels=identical outside-Han=identical before=%x after=%x\n", mode, wb, hb, w, h, sha256.Sum256(db), sha256.Sum256(dc))
}

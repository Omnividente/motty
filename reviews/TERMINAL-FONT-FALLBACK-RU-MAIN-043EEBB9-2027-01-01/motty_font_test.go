package workbench

import (
	"encoding/json"
	"fmt"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"motty/internal/sshconn"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"
)

const qaTarget = "Z Proof Chosen"
const qaPrimary = "DejaVu Sans Mono"
const qaLine = "ABC Съешь ещё 漢字 | iIl1"

// Spaces that need no ink may be absent from Value: Runs supplies their columns.
func qaVisual(value string, runs []gfx.TextRun) string {
	var text strings.Builder
	offset, col := 0, 0
	for _, run := range runs {
		if int(run.Column) < col || int(run.Bytes) > len(value)-offset {
			return ""
		}
		text.WriteString(strings.Repeat(" ", int(run.Column)-col))
		piece := value[offset : offset+int(run.Bytes)]
		text.WriteString(piece)
		offset += int(run.Bytes)
		col = int(run.Column + run.Cells)
	}
	if offset != len(value) {
		return ""
	}
	return text.String()
}
func TestQAMixedPicker(t *testing.T) {
	dir := os.Getenv("QA_PROFILE")
	role := os.Getenv("QA_ROLE")
	mode := os.Getenv("QA_MODE")
	if dir == "" || (role != "select" && role != "reopen") || (mode != "system" && mode != "named") {
		t.Fatal("requires isolated fixture, mode and role")
	}
	opts := freshOptions(t)
	opts.KnownHostsPath = filepath.Join(dir, "known_hosts")
	opts.StatePath = filepath.Join(dir, "state.json")
	opts.MonoFamilies = app.MonospaceFamilies
	opts.FontFamilies = app.FontFamilies
	opts.SetTextLanguage = app.SetTextLanguage
	opts.Dial = func(sshconn.Config) Connection { panic("unexpected dial") }
	s := newTestState(t, opts)
	base := ""
	if mode == "named" {
		base = qaPrimary
	}
	emit := func(stage string) {
		t.Helper()
		var c gfx.Canvas
		eng := app.PlatformTextEngine()
		if eng == nil {
			t.Fatal("no platform text engine")
		}
		c.SetTextEngine(eng)
		s.Paint(&c, gfx.Size{Width: 1400, Height: 900})
		c.Reset()
		session := Session{ID: 99, term: newTerminal(80, 5)}
		session.term.live = true
		session.term.screen.Write([]byte(qaLine))
		s.paintGrid(&c, &session, s.layout())
		for _, x := range c.Texts() {
			if !x.Style.Mono || x.RunCount == 0 || qaVisual(x.Value, c.TextRuns(x)) != qaLine {
				continue
			}
			if !x.Style.Mono || x.RunCount == 0 || x.CellWidth <= 0 || x.Style.MonoFace != s.terminalFace() {
				t.Fatalf("invalid grid/face: %+v", x)
			}
			f := gfx.MonoFallbacks(x.Style.MonoFace)
			if gfx.MonoFamilyName(x.Style.MonoFace) != base || (stage == "base" && len(f) != 0) || (stage != "base" && !slices.Equal(f, []string{qaTarget})) {
				t.Fatal("incorrect grid stack", base, f)
			}
			obj := struct {
				Value, Primary                                       string
				Fallbacks                                            []string
				Width, Height, FontSize, Weight, CellWidth, Baseline float32
				Runs                                                 []gfx.TextRun
			}{x.Value, base, f, x.Bounds.Width, x.Bounds.Height, x.Style.Size, x.Style.Weight, x.CellWidth, x.Baseline, c.TextRuns(x)}
			b, err := json.Marshal(obj)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(dir, stage+".json"), b, 0600); err != nil {
				t.Fatal(err)
			}
			fmt.Printf("QA terminal mode=%s stage=%s visual=%q runs=%d cell=%.3f size=%.1f baseline=%.3f\n", mode, stage, qaVisual(x.Value, obj.Runs), len(obj.Runs), obj.CellWidth, obj.FontSize, obj.Baseline)
			return
		}
		var vals []string
		for _, x := range c.Texts() {
			if x.Style.Mono {
				vals = append(vals, x.Value)
			}
		}
		t.Fatalf("expected complete grid label, observed %q", vals)
	}
	open := func(fallback bool) {
		if fallback {
			s.Click(hitSettingsFallbackAdd)
		} else {
			s.Click(hitSettingsFontPick)
		}
		if s.modal != modalFontPicker {
			t.Fatal("settings control did not open dialog")
		}
		waitForPicker(t, s, func() bool { return !s.pickerList().loading })
		s.refreshFontPicker()
	}
	offered := func(name string) bool {
		for _, i := range s.fonts.filtered {
			if s.fonts.entries[i].family == name {
				return true
			}
		}
		return false
	}
	choose := func(name string) {
		typeInto(s, hitFontPickerSearch, name)
		paintedTexts(s)
		if len(s.fonts.filtered) != 1 || !offered(name) {
			t.Fatalf("search %q did not choose exactly one", name)
		}
		clickFontPickerRow(t, s, 0)
	}
	if role == "reopen" {
		if s.language != i18n.Russian {
			t.Fatal("Russian language not restored")
		}
		waitFor(t, s, func() bool { return s.fonts.all.installed != nil })
		if s.fonts.family != base || !slices.Equal(s.fonts.fallbacks, []string{qaTarget}) {
			t.Fatal("profile not restored")
		}
		open(false)
		if !offered(qaPrimary) || offered(qaTarget) {
			t.Fatal("unexpected primary options upon reopen")
		}
		s.Click(hitFontPickerCancel)
		emit("reopen")
		fmt.Printf("QA profile mode=%s fresh-process Russian=true after-primary-reopen fallback=%q\n", mode, qaTarget)
		return
	}
	s.chooseLanguage(i18n.Russian)
	open(false)
	_, labels := paintedTexts(s)
	if !slices.Contains(labels, "Шрифт терминала") || !offered(qaPrimary) || offered(qaTarget) || offered("A Proof Control") {
		t.Fatalf("primary listing invalid: %v", labels)
	}
	if mode == "named" {
		choose(qaPrimary)
		s.Click(hitFontPickerConfirm)
	} else {
		s.Click(hitFontPickerCancel)
	}
	if s.modal != modalNone || s.fonts.family != base {
		t.Fatal("primary not applied")
	}
	emit("base")
	open(true)
	if !offered(qaTarget) || !offered("A Proof Control") || (mode == "named" && offered(qaPrimary)) {
		t.Fatal("unexpected fallback options")
	}
	choose(qaTarget)
	for _, lang := range []i18n.Language{i18n.Russian, i18n.English, i18n.Russian} {
		s.setLanguage(lang)
		c, labels := paintedTexts(s)
		m := i18n.For(lang).Tools
		if !slices.Contains(labels, m.FontFallbackPickerTitle) {
			t.Fatal("no painted dialog title")
		}
		for _, want := range []string{m.FontPickerSample, m.FontPickerSampleSymbols} {
			if strings.ContainsFunc(want, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
				t.Fatal("sample now contains Han; revisit recommendation")
			}
			ok := false
			for _, x := range c.Texts() {
				if x.Value == want && x.Style.Mono && slices.Equal(gfx.MonoFallbacks(x.Style.MonoFace), []string{qaTarget}) {
					ok = true
				}
			}
			if !ok {
				t.Fatalf("missing actual preview label/face: %q", want)
			}
		}
		fmt.Printf("QA preview mode=%s language=%s title=%q current-sample-lines=2 Han=0 chosen-in-sample-face=true\n", mode, lang.String(), m.FontFallbackPickerTitle)
	}
	s.Click(hitFontPickerConfirm)
	if s.modal != modalNone || !slices.Equal(s.fonts.fallbacks, []string{qaTarget}) {
		t.Fatal("confirmation failed")
	}
	saved, _, err := loadState(opts.StatePath)
	if err != nil || saved.TerminalFontFamily != base || !slices.Equal(saved.TerminalFontFallbacks, []string{qaTarget}) {
		t.Fatal("saved read failed", err)
	}
	emit("chosen")
	fmt.Printf("QA picker mode=%s RU primary-fixed-only=true proportional-fallback-saved=true no-dial=true\n", mode)
}

//go:build darwin || linux || windows

package workbench

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"motty/internal/i18n"
	"motty/internal/xlsx"
)

// Exercise the Excel export consent and the import preview, never their submit
// or alternate actions. Workbook bytes exist only in memory. All markers,
// endpoints, profiles, and file chooser callbacks are synthetic.
func TestReviewExcelLocale(t *testing.T) {
	langs := []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese}
	for _, flow := range []string{"export", "preview"} {
		for _, size := range []struct {
			w, h int
			px   interfaceTextSize
		}{{1400, 900, 14}, {820, 580, 18}} {
			for _, from := range langs {
				for _, to := range langs {
					if from == to {
						continue
					}
					t.Run(fmt.Sprintf("%s/%dx%d-px%d/%s-to-%s", flow, size.w, size.h, size.px, from.String(), to.String()), func(t *testing.T) {
						world, o := newWorld(t)
						o = withSystemLanguages(o, from.String())
						o.Group = NewGroup()
						o.Invalidate = func() {}
						saves, picks := 0, 0
						o.SaveFile = func(app.SaveFileOptions) (string, error) { saves++; return "", app.ErrCanceled }
						o.SaveTo = func(_ app.SaveFileOptions, done func(*app.FileSink, error)) error {
							saves++
							done(nil, app.ErrCanceled)
							return nil
						}
						o.OpenFiles = func(app.OpenFileOptions) ([]string, error) { picks++; return nil, app.ErrCanceled }
						a := newTestState(t, o)
						o.WindowID = 2
						b := newTestState(t, o)
						b.Click(hitSettings)
						b.selectSettingsCategory(settingsAppearance)
						for i := 0; b.interfaceTextSize < size.px && i < 8; i++ {
							b.Click(hitSettingsTextSizeUp)
						}
						b.selectSettingsCategory(settingsGeneral)
						if a.language != from || b.language != from || a.interfaceTextSize != size.px || b.interfaceTextSize != size.px {
							t.Fatal("language/font precondition")
						}
						if len(a.hosts) < 1 {
							t.Fatal("synthetic host list missing")
						}
						a.hostSelections = []uint32{a.hosts[0].ID}
						a.selectedHostID = a.hosts[0].ID
						a.refreshHostSelection()
						d := modalEventDriverSize(t, a, size.w, size.h)
						must := func(err error) {
							t.Helper()
							if err != nil {
								t.Fatal(err)
							}
						}
						click := func(id gfx.ID) {
							t.Helper()
							clickPaintedHit(t, d, id)
							must(d.Paint())
							must(d.Advance(300 * time.Millisecond))
						}
						capture := func() []savedHost {
							var result []savedHost
							for _, host := range a.hosts {
								result = append(result, savedHostFromHost(host))
							}
							return result
						}
						hosts := capture()
						selection := slices.Clone(a.hostSelections)
						selected := a.selectedHostID
						next := a.nextHostID
						guard := func() {
							t.Helper()
							if !reflect.DeepEqual(hosts, capture()) || !slices.Equal(selection, a.hostSelections) || selected != a.selectedHostID || next != a.nextHostID || len(world.conns) != 0 || saves != 0 || picks != 0 {
								t.Fatal("host data, selection, counters or choosers changed")
							}
						}
						var workbook []byte
						var pending hostCatalogExcelImport
						if flow == "preview" {
							rows := [][]xlsx.Cell{
								{xlsx.TextCell("Fixture One"), xlsx.TextCell("alpha.invalid"), xlsx.TextCell("fixture-marker-a")},
								{xlsx.TextCell("Fixture Two"), xlsx.TextCell("beta.invalid"), xlsx.TextCell("fixture-marker-b")},
							}
							var err error
							workbook, err = xlsx.Write(xlsx.Sheet{Name: "Fixture", Header: []string{"Name", "Address", "Password"}, Rows: rows})
							must(err)
							// Verify that the program's parser selects the *preview*, not the direct
							// no-password import branch, before presenting the same in-memory bytes.
							pending, err = a.readHostCatalogWorkbook(workbook)
							must(err)
							if pending.passwords != 2 || len(pending.secrets) != 2 || len(pending.problems) != 0 || len(pending.document.Hosts) != 2 {
								t.Fatal("fixture cannot produce a two-row pending preview")
							}
						}
						open := func() {
							t.Helper()
							if flow == "export" {
								a.Click(hitExportHostsExcel)
							} else {
								a.importHostCatalogExcelData(workbook)
							}
							must(d.Paint())
							must(d.Advance(300 * time.Millisecond))
							if a.modal != modalForm {
								t.Fatal("form not open")
							}
							guard()
						}
						visible := func(labels []app.Label, tip bool) []string {
							var vals []string
							for _, l := range labels {
								onTip := l.Layer == tooltipLayer || l.Layer == ui.TooltipLayer
								if (tip && !onTip) || (!tip && (l.Layer < dialogLayer || onTip)) || l.Value == "" {
									continue
								}
								r := l.Bounds
								if r.Width <= 0 || r.Height <= 0 || r.X < -1 || r.Y < -1 || r.X+r.Width > float32(size.w)+1 || r.Y+r.Height > float32(size.h)+1 {
									continue
								}
								if l.Clipped {
									c := l.Clip
									if r.X < c.X-1 || r.Y < c.Y-1 || r.X+r.Width > c.X+c.Width+1 || r.Y+r.Height > c.Y+c.Height+1 {
										continue
									}
								}
								vals = append(vals, l.Value)
							}
							return vals
						}
						hasFull := func(parts []string, want string) bool {
							for i := range parts {
								rest := want
								for _, p := range parts[i:] {
									if !strings.HasPrefix(rest, p) {
										break
									}
									rest = strings.TrimPrefix(rest, p)
									if rest == "" {
										return true
									}
									rest = strings.TrimPrefix(rest, " ")
								}
							}
							return false
						}
						hit := func(id gfx.ID) gfx.Hit {
							for _, h := range d.Snapshot().Hits {
								if h.ID == id && !h.IsLabel && !h.Backdrop && h.Bounds.Width > 0 && h.Bounds.Height > 0 {
									return h
								}
							}
							return gfx.Hit{}
						}
						type labels struct{ title, submit, detail, choice string }
						expected := func(lang i18n.Language) labels {
							m := i18n.For(lang)
							if flow == "export" {
								return labels{m.ExportHostsExcel, m.ExportHosts, m.HostCatalogExcelPlaintextNote, m.HostCatalogExcelIncludePasswords}
							}
							return labels{m.Tools.ImportPasswordPreviewTitle, m.Tools.ImportSavePasswords, fmt.Sprintf(m.HostCatalogExcelPasswordsFmt, 2), m.Tools.ImportConnectionsOnly}
						}
						check := func(stage string, lang, old i18n.Language, checked bool) {
							t.Helper()
							guard()
							if a.modal != modalForm || a.language != lang {
								t.Fatal("form/locale changed unexpectedly")
							}
							if flow == "preview" && !reflect.DeepEqual(pending, a.hostCatalogExcel) {
								t.Fatal("pending preview rows/count/markers changed")
							}
							if flow == "export" && a.form.checked != checked {
								t.Fatal("consent selection changed")
							}
							must(d.Move(2, 2))
							must(d.Advance(300 * time.Millisecond))
							must(d.Paint())
							var obs labels
							obs.title = a.form.title
							obs.submit = hit(hitFormSubmit).Label
							vis := visible(d.Snapshot().Labels, false)
							if !slices.Contains(vis, obs.title) || !slices.Contains(vis, obs.submit) {
								t.Fatalf("title/primary not fully painted; labels=%q title=%q submit=%q", vis, obs.title, obs.submit)
							}
							cancel := hit(hitFormCancel).Label == i18n.For(lang).Cancel && slices.Contains(vis, i18n.For(lang).Cancel)
							if flow == "export" {
								cb := hit(hitFormCheckbox)
								hh := hit(hitFormCheckHelp)
								obs.choice = cb.Label
								obs.detail = hh.Hint
								if cb.Checked != checked || cb.Label != a.form.checkLabel || !slices.Contains(vis, cb.Label) || hh.Label != obs.detail || hh.Hint != a.form.checkDescription || hh.ID.IsZero() {
									t.Fatal("checkbox/help hit inconsistent")
								}
								must(d.Move(hh.Bounds.X+hh.Bounds.Width/2, hh.Bounds.Y+hh.Bounds.Height/2))
								must(d.Advance(a.Theme().TooltipDelay + 300*time.Millisecond))
								must(d.Paint())
								tips := visible(d.Snapshot().Labels, true)
								if !hasFull(tips, obs.detail) {
									t.Fatalf("tooltip did not paint its complete declared warning; tip=%q want=%q", tips, obs.detail)
								}
							} else {
								obs.choice = hit(hitFormBack).Label
								obs.detail = a.form.description
								if !slices.Contains(vis, obs.choice) || !hasFull(vis, obs.detail) {
									t.Fatalf("alternate/preview detail incomplete; labels=%q choice=%q detail=%q", vis, obs.choice, obs.detail)
								}
							}
							want, prior := expected(lang), expected(old)
							t.Logf("stage=%s locale=%s title=%t primary=%t choice=%t full-detail=%t current-cancel=%t all-prior=%t checked=%t pending-count=%d save-calls=%d pick-calls=%d fake-dials=%d", stage, lang.String(), obs.title == want.title, obs.submit == want.submit, obs.choice == want.choice, obs.detail == want.detail, cancel, stage == "switch" && obs == prior, checked, a.hostCatalogExcel.passwords, saves, picks, len(world.conns))
							if obs != want || !cancel {
								t.Errorf("%s unexpected localized form labels", stage)
							}
						}
						open()
						check("open", from, from, false)
						if flow == "export" {
							click(hitFormCheckbox)
							if !a.form.checked {
								t.Fatal("click did not select optional export consent")
							}
						}
						formID := a.formSerial
						clickSettingsChoice(t, b, b.settingsLanguageLabel(to))
						must(d.Paint())
						must(d.Advance(300 * time.Millisecond))
						if a.formSerial != formID || b.language != to {
							t.Fatal("form reopened or second window locale mismatch")
						}
						check("switch", to, from, flow == "export")
						click(hitFormCancel)
						guard()
						if a.modal != modalNone || a.hostCatalogExcel.passwords != 0 || len(a.hostCatalogExcel.document.Hosts) != 0 {
							t.Fatal("Cancel failed to close/clear pending preview")
						}
						open()
						check("reopen", to, from, false)
						click(hitFormCancel)
						guard()
						if a.modal != modalNone || a.hostCatalogExcel.passwords != 0 || len(a.hostCatalogExcel.document.Hosts) != 0 {
							t.Fatal("second Cancel failed")
						}
						t.Log("two actual Cancels; no host or selection changes, no committed import/export, no file chooser or connection")
					})
				}
			}
		}
	}
}

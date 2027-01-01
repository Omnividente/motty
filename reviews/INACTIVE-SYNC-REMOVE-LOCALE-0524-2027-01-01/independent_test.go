//go:build darwin || linux || windows

package workbench

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"motty/internal/i18n"
)

// Unconditionally reject any HTTP request before it leaves the test process.
type independentInactiveRemoveGuard struct{ n atomic.Int32 }

func (g *independentInactiveRemoveGuard) RoundTrip(*http.Request) (*http.Response, error) {
	g.n.Add(1)
	return nil, errors.New("unexpected sync request")
}

// Only Cancel is used. Seed one synthetic inactive WebDAV entry in an
// isolated profile. No active service or actual credentials exist.
func TestIndependentInactiveRemoveNonzeroTimeScope(t *testing.T) {
	guardHTTP := new(independentInactiveRemoveGuard)
	oldTransport := http.DefaultTransport
	http.DefaultTransport = guardHTTP
	t.Cleanup(func() { http.DefaultTransport = oldTransport })
	langs := []i18n.Language{i18n.English, i18n.Russian}
	for _, size := range []struct {
		w, h int
		px   interfaceTextSize
	}{{820, 580, 18}} {
		for _, from := range langs {
			for _, to := range langs {
				if to == from {
					continue
				}
				t.Run(fmt.Sprintf("%dx%d-px%d/%s-to-%s", size.w, size.h, size.px, from.String(), to.String()), func(t *testing.T) {
					must := func(err error) {
						t.Helper()
						if err != nil {
							t.Fatal(err)
						}
					}
					world, o := newWorld(t)
					o = withSystemLanguages(o, from.String())
					o.Group = NewGroup()
					o.Invalidate = func() {}
					picks := 0
					o.OpenFiles = func(app.OpenFileOptions) ([]string, error) { picks++; return nil, app.ErrCanceled }
					o.SaveFile = func(app.SaveFileOptions) (string, error) { picks++; return "", app.ErrCanceled }
					o.SaveTo = func(_ app.SaveFileOptions, done func(*app.FileSink, error)) error {
						picks++
						done(nil, app.ErrCanceled)
						return nil
					}
					a := newTestState(t, o)
					target := syncState{id: "fixture-inactive", revision: 7, url: "https://sync.invalid", path: "archive", etag: "fixture-v7", last: time.Unix(1700000000, 0).UTC()}
					a.syncInactive = []syncState{target}
					wantScope := []syncCategory{syncCategoryNotes}
					a.syncScope = newSyncScope(wantScope)
					a.syncScopeGen = syncScopeGeneration
					if a.secrets.vault == nil {
						t.Fatal("missing temporary vault")
					}
					must(a.secrets.vault.Prepare())
					markers := map[string]string{target.secretName(): "inert-login-marker", target.backupSecretName(): "inert-backup-marker"}
					for k, v := range markers {
						must(a.secrets.vault.Set(k, v))
					}
					if !a.saveResult() {
						t.Fatal("cannot seed isolated profile")
					}
					o.WindowID = 2
					b := newTestState(t, o)
					b.Click(hitSettings)
					b.selectSettingsCategory(settingsAppearance)
					for i := 0; b.interfaceTextSize < size.px && i < 8; i++ {
						b.Click(hitSettingsTextSizeUp)
					}
					b.selectSettingsCategory(settingsGeneral)
					a.Click(hitSettings)
					a.selectSettingsCategory(settingsBackup)
					a.selectSettingsTab(settingsTabBackupSync)
					if a.language != from || b.language != from || a.interfaceTextSize != size.px || b.interfaceTextSize != size.px {
						t.Fatal("locale/size precondition")
					}
					guard := func() {
						t.Helper()

						saved, _, err := loadState(o.StatePath)
						must(err)
						if !slices.Equal(saved.SyncExcluded, wantScope) || saved.SyncScopeGeneration != syncScopeGeneration || saved.Sync == nil || len(saved.Sync.Inactive) != 1 || !reflect.DeepEqual(saved.Sync.Inactive[0], target.savedTarget()) {
							t.Fatal("persisted scope, generation, or inactive target changed")
						}
						for _, s := range []*State{a, b} {
							if !slices.Equal(s.syncScope.excluded, wantScope) || s.syncScopeGen != syncScopeGeneration {
								t.Fatal("loaded scope or generation changed")
							}

							if s.sync.configured() || s.sync.working || len(s.syncInactive) != 1 || !reflect.DeepEqual(s.syncInactive[0].savedTarget(), target.savedTarget()) {
								t.Fatal("sync configuration changed")
							}
							for k, v := range markers {
								actual, ok, err := s.secrets.vault.Get(k)
								if err != nil || !ok || actual != v {
									t.Fatal("inert marker changed")
								}
							}
						}
						if guardHTTP.n.Load() != 0 || len(world.conns) != 0 || picks != 0 {
							t.Fatal("external I/O attempted")
						}
					}
					guard()
					d := modalEventDriverSize(t, a, size.w, size.h)
					paint := func() { must(d.Paint()); must(d.Advance(300 * time.Millisecond)); must(d.Paint()) }
					hit := func(id gfx.ID) gfx.Hit {
						for _, h := range d.Snapshot().Hits {
							if h.ID == id && !h.IsLabel && !h.Backdrop && h.Bounds.Width > 0 && h.Bounds.Height > 0 {
								return h
							}
						}
						return gfx.Hit{}
					}
					click := func(id gfx.ID) {
						t.Helper()
						h := hit(id)
						if h.ID.IsZero() || h.Offscreen {
							t.Fatalf("missing actionable hit %v", id)
						}
						clickPaintedHit(t, d, id)
						paint()
					}
					open := func() {
						t.Helper()
						paint()
						action := syncTargetAction("remove", target.id)
						if h := hit(action); h.Label != a.messages.Tools.SyncRemove {
							t.Fatalf("row action is not Remove: %q", h.Label)
						}
						click(action)
						if a.modal != modalForm || !a.form.danger || a.form.initial != hitFormCancel {
							t.Fatal("did not open inactive removal confirmation")
						}
						guard()
					}
					containsFull := func(parts []string, want string) bool {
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
					type labels struct{ title, detail, remove string }
					expected := func(lang i18n.Language) labels {
						m := i18n.For(lang).Tools
						return labels{m.SyncRemoveServer, fmt.Sprintf(m.SyncRemoveServerFmt, target.location()), m.SyncRemove}
					}
					check := func(stage string, lang, old i18n.Language) {
						t.Helper()
						guard()
						paint()
						if a.modal != modalForm || a.language != lang || b.language != lang {
							t.Fatal("form or language changed")
						}
						var visible []string
						for _, l := range d.Snapshot().Labels {
							r := l.Bounds
							if l.Layer < dialogLayer || l.Layer == tooltipLayer || l.Layer == ui.TooltipLayer || l.Value == "" || r.X < -1 || r.Y < -1 || r.Width <= 0 || r.Height <= 0 || r.X+r.Width > float32(size.w)+1 || r.Y+r.Height > float32(size.h)+1 {
								continue
							}
							if l.Clipped {
								c := l.Clip
								if r.X < c.X-1 || r.Y < c.Y-1 || r.X+r.Width > c.X+c.Width+1 || r.Y+r.Height > c.Y+c.Height+1 {
									continue
								}
							}
							visible = append(visible, l.Value)
						}
						obs := labels{a.form.title, a.form.description, hit(hitFormSubmit).Label}
						if !slices.Contains(visible, obs.title) || !containsFull(visible, obs.detail) || !slices.Contains(visible, obs.remove) || !strings.Contains(obs.detail, target.location()) {
							t.Fatalf("title/complete detail/location/action missing from fresh paint; visible=%q model=%q", visible, obs)
						}
						currentCancel := i18n.For(lang).Cancel
						cancel := hit(hitFormCancel).Label == currentCancel && slices.Contains(visible, currentCancel)
						want := expected(lang)
						prior := expected(old)
						t.Logf("stage=%s locale=%s title=%t full-warning=%t remove=%t cancel=%t old-trio=%t location=true markers=2 inactive=1 http=0 fake-dials=0 choosers=0", stage, lang.String(), obs.title == want.title, obs.detail == want.detail, obs.remove == want.remove, cancel, stage == "switch" && obs == prior)
						if obs != want || !cancel {
							t.Errorf("%s unexpected displayed locale", stage)
						}
					}
					open()
					check("open", from, from)
					serial := a.formSerial
					clickSettingsChoice(t, b, b.settingsLanguageLabel(to))
					paint()
					if a.formSerial != serial {
						t.Fatal("form replaced")
					}
					check("switch", to, from)
					click(hitFormCancel)
					if a.modal != modalNone {
						t.Fatal("cancel failed")
					}
					guard()
					open()
					check("reopen", to, from)
					click(hitFormCancel)
					if a.modal != modalNone {
						t.Fatal("second cancel failed")
					}
					guard()
					t.Log("two actual Cancel clicks; persisted and both loaded scopes exclude Notes, generation=1, inactive revision=7, ETag and nonzero time intact; both vault markers intact; no HTTP, chooser or dial")
				})
			}
		}
	}
}

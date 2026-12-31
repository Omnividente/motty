//go:build darwin || linux || windows

package workbench

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"motty/internal/remotetools"
	"motty/internal/sshconn"
)

// Use Motty's real single-row action dispatcher and actual dialog/click handlers.
// Only the synthetic inventory is preloaded. No command output or user data is read.
func TestReviewContainerRemoveLanguage(t *testing.T) {
	for _, surface := range []string{"modal", "detached"} {
		for _, phase := range []string{"running", "paused", "exited"} {
			for _, from := range []i18n.Language{i18n.English, i18n.Russian} {
				to := i18n.English
				if from == i18n.English {
					to = i18n.Russian
				}
				for _, dimensions := range []struct {
					w, h int
					px   interfaceTextSize
				}{{1400, 900, 14}, {820, 580, 18}} {
					name := fmt.Sprintf("%s/%s/%s-to-%s/%dx%d-px%d", surface, phase, from.String(), to.String(), dimensions.w, dimensions.h, dimensions.px)
					t.Run(name, func(t *testing.T) {
						world, o := newWorld(t)
						o = withSystemLanguages(o, from.String())
						o.Group = NewGroup()
						o.Invalidate = func() {}
						owner := newTestState(t, o)
						o.WindowID = 2
						other := newTestState(t, o)
						other.Click(hitSettings)
						other.selectSettingsCategory(settingsAppearance)
						for i := 0; other.interfaceTextSize < dimensions.px && i < 8; i++ {
							other.Click(hitSettingsTextSizeUp)
						}
						other.selectSettingsCategory(settingsGeneral)
						if owner.language != from || other.language != from || owner.interfaceTextSize != dimensions.px || other.interfaceTextSize != dimensions.px {
							t.Fatal("language/font precondition")
						}
						fake := connect(t, owner, world)
						fake.set(func(s *sshconn.Status) {
							s.Phase = sshconn.PhaseConnected
							s.ServerVersion = "SSH-2.0-Test"
							s.Method = "password"
						})
						owner.Wake()
						fake.shell(t).say("\x1b[0m")
						owner.Wake()
						src, ok := owner.sessionByIDPointer(owner.activeSessionID)
						if !ok || !owner.remoteToolsOffered(src) {
							t.Fatal("source session unavailable")
						}
						var commands atomic.Int32
						fake.runCommand = func(context.Context, string, int) ([]byte, error) {
							commands.Add(1)
							return nil, fmt.Errorf("synthetic runner rejects commands")
						}
						rec := remotetools.Container{ID: "a123456789ab", Name: "synthetic-widget", Image: "fixture:1", State: phase}
						var w *remoteToolsWindow
						st := owner
						if surface == "detached" {
							ctx, cancel := context.WithCancel(context.Background())
							t.Cleanup(cancel)
							w = &remoteToolsWindow{owner: owner, group: owner.options.Group, connection: src.conn, mode: remoteModeContainers, ctx: ctx, cancel: cancel}
							w.session.ID = src.ID
							w.bind(owner, src)
							w.ui.remoteWindow = w
							w.ui.activeSessionID = src.ID
							w.syncWindow()
							st = &w.ui
						}
						st.modal = modalRemoteTools
						st.remote = remoteToolsView{session: src.ID, mode: remoteModeContainers, tab: remoteContainers, selected: rec.ID, containers: []remotetools.Container{rec}, collectedAt: time.Now(), runtimeKnown: true, runtime: remotetools.RuntimeDocker}
						st.rebuildRemoteRows()
						if st.remote.selected != rec.ID {
							t.Fatalf("fixture selection: %q", st.remote.selected)
						}
						open := func() {
							t.Helper()
							if w != nil {
								w.actRow(hitRemoteRemove)
							} else {
								st.clickRemoteRowAction(hitRemoteRemove)
							}
							if st.modal != modalForm || !st.form.danger {
								t.Fatal("row Remove did not open danger confirmation")
							}
						}
						open()
						var d *app.Driver
						if w == nil {
							d = modalEventDriverSize(t, st, dimensions.w, dimensions.h)
						} else {
							var err error
							d, err = app.NewDriver(w.configWithBounds(dimensions.w, dimensions.h, nil), nil)
							if err != nil {
								t.Fatal(err)
							}
							t.Cleanup(d.Close)
						}
						must := func(err error) {
							t.Helper()
							if err != nil {
								t.Fatal(err)
							}
						}
						fresh := func() { t.Helper(); must(d.Paint()); must(d.Advance(300 * time.Millisecond)) }
						guard := func() {
							t.Helper()
							cur, found := owner.sessionByIDPointer(src.ID)
							if !found || cur != src || src.conn != fake || src.phase != sshconn.PhaseConnected || st.remote.selected != rec.ID || len(st.remote.containers) != 1 || st.remote.containers[0] != rec || st.remote.tab != remoteContainers || st.remote.stale || len(st.remote.pendingActions) != 0 || len(world.conns) != 1 || commands.Load() != 0 {
								t.Fatal("state or fake command-count guard changed")
							}
						}
						visible := func(s app.Snapshot) []string {
							var a []string
							for _, l := range s.Labels {
								b := l.Bounds
								if l.Layer < dialogLayer || l.Layer >= tooltipLayer || b.Width <= 0 || b.Height <= 0 || l.Value == "" || b.X < -1 || b.Y < -1 || b.X+b.Width > float32(s.Width)+1 || b.Y+b.Height > float32(s.Height)+1 {
									continue
								}
								if l.Clipped {
									c := l.Clip
									if b.X < c.X-1 || b.Y < c.Y-1 || b.X+b.Width > c.X+c.Width+1 || b.Y+b.Height > c.Y+c.Height+1 {
										continue
									}
								}
								a = append(a, l.Value)
							}
							return a
						}
						wrapped := func(parts []string, want string) bool {
							for i := range parts {
								r := want
								for _, p := range parts[i:] {
									if !strings.HasPrefix(r, p) {
										break
									}
									r = strings.TrimPrefix(r, p)
									if r == "" {
										return true
									}
									r = strings.TrimPrefix(r, " ")
								}
							}
							return false
						}
						hit := func(label string, role gfx.Role) (gfx.Hit, bool) {
							var last gfx.Hit
							found := false
							for _, h := range d.Snapshot().Hits {
								if !h.IsLabel && !h.Block && !h.Disabled && h.Label == label && h.Role == role && h.Layer >= dialogLayer && h.Bounds.Width > 0 && h.Bounds.Height > 0 {
									last = h
									found = true
								}
							}
							return last, found
						}
						click := func(h gfx.Hit) {
							t.Helper()
							must(d.Click(h.Bounds.X+h.Bounds.Width/2, h.Bounds.Y+h.Bounds.Height/2))
							fresh()
						}
						wantsBox := phase != "exited"
						paintedBox := wantsBox && w == nil
						check := func(stage string, lang, prior i18n.Language, checked bool) {
							t.Helper()
							guard()
							fresh()
							if st.Theme().Metrics.FontSizeM != float32(dimensions.px) || owner.Theme().Metrics.FontSizeM != float32(dimensions.px) {
								t.Fatalf("theme body metric is not the selected size")
							}
							m := i18n.For(lang)
							old := i18n.For(prior)
							v := visible(d.Snapshot())
							if st.modal != modalForm || !st.form.danger || st.form.checked != checked {
								t.Fatalf("open/checkbox state changed at %s", stage)
							}
							desc := fmt.Sprintf(m.Tools.RemoteConfirmRemoveFmt, rec.Name)
							oldDesc := fmt.Sprintf(old.Tools.RemoteConfirmRemoveFmt, rec.Name)
							title := st.form.title == m.Tools.RemoteConfirmRemoveTitle && slices.Contains(v, m.Tools.RemoteConfirmRemoveTitle)
							warning := st.form.description == desc && wrapped(v, desc)
							_, submitHit := hit(m.Tools.RemoteRemove, gfx.RoleButton)
							submit := st.form.submit == m.Tools.RemoteRemove && submitHit && slices.Contains(v, m.Tools.RemoteRemove)
							_, cancelHit := hit(m.Cancel, gfx.RoleButton)
							cancelOK := cancelHit && slices.Contains(v, m.Cancel)
							// Separate the semantic field from actual reachability: the tagged detached renderer
							// omits the checkbox altogether, including on fresh opens. Do not invent a painted control.
							expectedModel := ""
							if wantsBox {
								expectedModel = m.Tools.RemoteForceRemove
							}
							boxModel := st.form.checkLabel == expectedModel
							bh, hasBox := hit(m.Tools.RemoteForceRemove, gfx.RoleCheckbox)
							oldBH, oldBox := hit(old.Tools.RemoteForceRemove, gfx.RoleCheckbox)
							oldBoxPainted := prior != lang && oldBox && slices.Contains(v, old.Tools.RemoteForceRemove) && oldBH.Checked == checked
							boxOK := hasBox == paintedBox && (!hasBox || (slices.Contains(v, m.Tools.RemoteForceRemove) && bh.Checked == checked))
							if !paintedBox && (oldBox || slices.Contains(v, old.Tools.RemoteForceRemove) || slices.Contains(v, m.Tools.RemoteForceRemove)) {
								boxOK = false
							}
							_, oldSubmit := hit(old.Tools.RemoteRemove, gfx.RoleButton)
							stale := prior != lang && slices.Contains(v, old.Tools.RemoteConfirmRemoveTitle) && wrapped(v, oldDesc) && oldSubmit
							t.Logf("stage=%s locale=%s title=%t full-warning=%t submit=%t cancel=%t box-model=%t box-render=%t visible-box=%t checked=%t old-box-painted=%t old-trio=%t commands=%d", stage, lang.String(), title, warning, submit, cancelOK, boxModel, boxOK, hasBox, checked, oldBoxPainted, stale, commands.Load())
							if !title || !warning || !submit || !cancelOK || !boxModel || !boxOK || stale {
								t.Errorf("%s unexpected labels (title/warning/submit/cancel/box-model/box-render=%t/%t/%t/%t/%t/%t): overlay=%q", stage, title, warning, submit, cancelOK, boxModel, boxOK, v)
							}
						}
						fresh()
						check("open", from, from, false)
						checked := false
						if paintedBox && phase == "running" {
							bh, ok := hit(i18n.For(from).Tools.RemoteForceRemove, gfx.RoleCheckbox)
							if !ok {
								t.Fatal("checkbox hit unavailable")
							}
							click(bh)
							checked = true
							if !st.form.checked {
								t.Fatal("click did not retain checkbox selection")
							}
						}
						serial := st.formSerial
						clickSettingsChoice(t, other, other.settingsLanguageLabel(to))
						fresh()
						if st.formSerial != serial || owner.language != to || other.language != to || st.language != to {
							t.Fatal("locale propagation/form identity failed")
						}
						check("switch", to, from, checked)
						nCancel := 0
						cancelDialog := func() {
							t.Helper()
							h, ok := hit(i18n.For(to).Cancel, gfx.RoleButton)
							if !ok {
								t.Fatal("missing cancel")
							}
							click(h)
							if st.modal != modalRemoteTools {
								t.Fatal("Cancel did not return to tools")
							}
							nCancel++
							guard()
						}
						cancelDialog()
						open()
						fresh()
						check("reopen", to, from, false)
						cancelDialog()
						t.Logf("guards=PASS target-preserved=true source-session-preserved=true cancels=%d commands=%d", nCancel, commands.Load())
					})
				}
			}
		}
	}
}

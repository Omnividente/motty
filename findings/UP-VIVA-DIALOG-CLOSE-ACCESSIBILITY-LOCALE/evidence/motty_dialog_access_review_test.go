package workbench

import (
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

// Probe a real Motty form through Viva's public headless Driver. No platform
// screen reader, real connection or command execution is involved.
func TestReviewDialogCloseAccessibleName(t *testing.T) {
	for _, loc := range []i18n.Language{i18n.English, i18n.Russian, i18n.Chinese, i18n.TraditionalChinese} {
		t.Run(loc.String(), func(t *testing.T) {
			w, opts := newWorld(t)
			s := newTestState(t, opts)
			s.setLanguage(loc)
			if s.language != loc {
				t.Fatalf("language = %s want %s", s.language, loc)
			}
			s.Click(hitSettings)
			s.selectSettingsCategory(settingsConnection)
			s.Click(hitSettingsGlobalLogin)
			if s.modal != modalForm {
				t.Fatal("production Global Login settings action did not open form")
			}
			saved := s.globalLoginCommand
			s.form.set(0, "synthetic-draft-not-executed")
			d := modalEventDriverSize(t, s, 1400, 900)
			if err := d.Advance(300 * time.Millisecond); err != nil {
				t.Fatal(err)
			}
			m := i18n.For(loc)
			find := func(id gfx.ID) (app.AccessNode, int) {
				var result app.AccessNode
				n := 0
				for _, node := range d.Accessibility() {
					if node.ID == id {
						result = node
						n++
					}
				}
				return result, n
			}
			closeNode, n := find(hitFormClose)
			if n != 1 || closeNode.Role != gfx.RoleButton || closeNode.Disabled || !closeNode.Focusable || closeNode.Bounds.Width <= 0 || closeNode.Bounds.Height <= 0 {
				t.Fatalf("invalid close node count=%d, node=%+v", n, closeNode)
			}
			cancel, c := find(hitFormCancel)
			submit, k := find(hitFormSubmit)
			if c != 1 || k != 1 || cancel.Label != m.Cancel || submit.Label != m.KeySavePassphraseSubmit {
				t.Fatalf("localized accessible footer missing: cancel=%+v(%d), submit=%+v(%d)", cancel, c, submit, k)
			}
			visible := func(want string) bool {
				for _, label := range d.Snapshot().Labels {
					if label.Value == want && label.Bounds.Width > 0 && label.Bounds.Height > 0 {
						return true
					}
				}
				return false
			}
			if !visible(m.Tools.GlobalLoginCommand) || !visible(m.Cancel) || !visible(m.KeySavePassphraseSubmit) {
				t.Fatalf("visible localized title/footer missing: %q, %q, %q", m.Tools.GlobalLoginCommand, m.Cancel, m.KeySavePassphraseSubmit)
			}
			if visible("Close dialog") {
				t.Fatal("expected icon without visibly drawn English label")
			}
			t.Logf("locale=%s actual visible title=%q cancel=%q submit=%q; AccessNode ID=%v role=%v label=%q Focusable=%t; literal not visibly drawn", loc, m.Tools.GlobalLoginCommand, m.Cancel, m.KeySavePassphraseSubmit, closeNode.ID, closeNode.Role, closeNode.Label, closeNode.Focusable)
			if closeNode.Label != "Close dialog" {
				t.Fatalf("close node differs from suspected framework literal: %q", closeNode.Label)
			}
			handled, err := d.PerformAccess(app.AccessRequest{Node: closeNode.ID, Action: app.AccessPress})
			if err != nil || !handled || s.modal != modalNone {
				t.Fatalf("AccessPress handled=%t err=%v modal=%v", handled, err, s.modal)
			}
			if err := d.Advance(300 * time.Millisecond); err != nil {
				t.Fatal(err)
			}
			_, still := find(hitFormClose)
			if still != 0 || s.globalLoginCommand != saved || len(w.conns) != 0 {
				t.Fatalf("closing left node/saved a draft or dialed: nodes=%d connections=%d", still, len(w.conns))
			}
			t.Log("AccessPress closed modal; unsaved draft was not saved; no fake dial")
		})
	}
}

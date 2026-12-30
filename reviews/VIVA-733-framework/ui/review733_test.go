package ui_test

import (
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"reflect"
	"testing"
)

func TestBounded733LocaleSwitch(t *testing.T) {
	id := gfx.Item(11733)
	var label string
	open := true
	// Reflection lets the very same caller run on the old spec without this field.
	d := openPage(t, func() {
		if !open {
			return
		}
		s := ui.DialogSpec{Title: "Settings", Scope: gfx.Item(11732), CloseID: id}
		f := reflect.ValueOf(&s).Elem().FieldByName("CloseLabel")
		if f.IsValid() {
			f.SetString(label)
		}
		dlg := ui.Dialog(s)
		if dlg.Dismissed() {
			open = false
		}
	})
	var first gfx.Rect
	for idx, v := range []string{"", "Закрыть диалог", "关闭对话框", "關閉對話框", ""} {
		label = v
		d.repaint()
		want := label
		if want == "" {
			want = "Close dialog"
		}
		count := 0
		for _, n := range d.driver.Accessibility() {
			if n.ID != id {
				continue
			}
			count++
			if n.Label != want {
				t.Errorf("phase %d label=%q want %q", idx, n.Label, want)
			}
			if n.Role != gfx.RoleButton || !n.Focusable || n.Disabled || !open {
				t.Fatalf("invalid button %d %+v", idx, n)
			}
			if idx == 0 {
				first = n.Bounds
			}
			if !reflect.DeepEqual(n.Bounds, first) || first.Width <= 0 || first.Height <= 0 {
				t.Fatalf("geometry %d: %+v %+v", idx, first, n.Bounds)
			}
			if idx > 0 && !n.Focused {
				t.Errorf("lost keyboard focus after label changed at phase %d", idx)
			}
			t.Logf("phase %d: %s %q focused=%v bounds=%+v", idx, "button", n.Label, n.Focused, n.Bounds)
		}
		if count != 1 {
			t.Fatalf("phase %d: %d close nodes", idx, count)
		}
		if idx == 0 {
			ok, err := d.driver.PerformAccess(app.AccessRequest{Node: id, Action: app.AccessFocus})
			if !ok || err != nil {
				t.Fatalf("focus=%v %v", ok, err)
			}
		}
	}
	ok, err := d.driver.PerformAccess(app.AccessRequest{Node: id, Action: app.AccessPress})
	if !ok || err != nil || open {
		t.Fatalf("close=%v err=%v open=%v", ok, err, open)
	}
	d.repaint()
	for _, n := range d.driver.Accessibility() {
		if n.ID == id {
			t.Fatal("closed node still present")
		}
	}
}

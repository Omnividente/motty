package workbench

import (
	"fmt"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
	"motty/internal/serial"
	"motty/internal/sftpclient"
)

func holidayReviewWindows(t *testing.T, from i18n.Language) (*State, *State, *world) {
	t.Helper()
	world, o := newWorld(t)
	o = withSystemLanguages(o, from.String())
	o.Group = NewGroup()
	o.Invalidate = func() {}
	first := newTestState(t, o)
	o.WindowID = 2
	other := newTestState(t, o)
	other.Click(hitSettings)
	other.selectSettingsCategory(settingsGeneral)
	if first.language != from || other.language != from {
		t.Fatal("initial language")
	}
	return first, other, world
}

func holidayPaint(t *testing.T, d *app.Driver) {
	t.Helper()
	if err := d.Paint(); err != nil {
		t.Fatal(err)
	}
	if err := d.Advance(300 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if err := d.Paint(); err != nil {
		t.Fatal(err)
	}
}
func holidayLabels(d *app.Driver, box gfx.Rect) map[string]int {
	out := map[string]int{}
	for _, l := range d.Snapshot().Labels {
		b := l.Bounds
		if b.Width <= 0 || b.Height <= 0 || b.X < box.X-1 || b.Y < box.Y-1 || b.X+b.Width > box.X+box.Width+1 || b.Y+b.Height > box.Y+box.Height+1 {
			continue
		}
		if l.Clipped {
			c := l.Clip
			if b.X < c.X-1 || b.Y < c.Y-1 || b.X+b.Width > c.X+c.Width+1 || b.Y+b.Height > c.Y+c.Height+1 {
				continue
			}
		}
		out[l.Value]++
	}
	return out
}

// Only synthetic transfer snapshots are injected. Neither pause nor resume nor I/O is exercised.
func TestHolidayTransferPausedLocale(t *testing.T) {
	for _, from := range []i18n.Language{i18n.English, i18n.Russian} {
		to := i18n.English
		if from == to {
			to = i18n.Russian
		}
		for _, compact := range []bool{true, false} {
			for _, size := range [][2]int{{1400, 900}, {820, 580}} {
				t.Run(fmt.Sprintf("%s-to-%s/compact-%t/%dx%d", from.String(), to.String(), compact, size[0], size[1]), func(t *testing.T) {
					s, o, w := holidayReviewWindows(t, from)
					c := &s.transfers
					c.entries = []transferEntry{
						{id: 1, snapshot: sftpclient.TransferSnapshot{Operation: sftpclient.OperationUpload, State: sftpclient.TransferRunning, Source: "one.bin", StartedAt: time.Unix(1, 0), BytesDone: 24, BytesTotal: 80}},
						{id: 2, snapshot: sftpclient.TransferSnapshot{Operation: sftpclient.OperationUpload, State: sftpclient.TransferRunning, Source: "two.bin", StartedAt: time.Unix(2, 0), BytesDone: 42, BytesTotal: 120}},
						{id: 3, snapshot: sftpclient.TransferSnapshot{Operation: sftpclient.OperationUpload, State: sftpclient.TransferQueued, Source: "wait.bin", BytesTotal: 50}}}
					s.rebuildTransferCenter()
					if c.overview.percent != "33%" || c.overview.amount != "66 B / 200 B" {
						t.Fatalf("running precondition %+v", c.overview)
					}
					for i := range c.entries {
						c.entries[i].snapshot.State = sftpclient.TransferPaused
					}
					s.rebuildTransferCenter()
					c.open, c.compact = true, compact
					d := modalEventDriverSize(t, s, size[0], size[1])
					for phase, lang := range []i18n.Language{from, to} {
						if phase == 1 {
							clickSettingsChoice(t, o, o.settingsLanguageLabel(to))
						}
						holidayPaint(t, d)
						m := i18n.For(lang).Transfers
						title := fmt.Sprintf(m.PausedCountFmt, 3)
						v := holidayLabels(d, c.surface)
						if !c.open || c.compact != compact || s.language != lang || o.language != lang || len(w.conns) != 0 || len(c.entries) != 3 || c.active != 3 || !c.overview.paused || c.overview.percent != "33%" || c.overview.amount != "66 B / 200 B" || c.overview.title != title || c.overview.rate != m.PausedNow {
							t.Fatalf("locale/count/overview guard: %+v", c.overview)
						}
						for i := range c.entries {
							e := &c.entries[i]
							if e.id != i+1 || e.snapshot.State != sftpclient.TransferPaused || e.snapshot.BytesDone != []int64{24, 42, 0}[i] || e.snapshot.BytesTotal != []int64{80, 120, 50}[i] || e.status != m.Paused {
								t.Fatal("row guard")
							}
						}
						if v[m.Title] == 0 {
							t.Fatalf("header %q absent; %+v", m.Title, v)
						}
						if compact {
							if v[m.Paused] != 3 || v["24 B / 80 B"] != 1 || v["42 B / 120 B"] != 1 || v["0 B / 50 B"] != 1 {
								t.Fatalf("compact row labels: %+v", v)
							}
						} else {
							if v[title] == 0 || v["33%"] == 0 || v["66 B / 200 B"] == 0 || (c.listWidth >= 725 && v[m.PausedNow] == 0) {
								t.Fatalf("expanded labels: %+v", v)
							}
						}
						t.Logf("stage=%d locale=%s compact=%t header=%q row-paused-labels=%d aggregate-title-painted=%t aggregate-percent-painted=%t logical=33%% (66 B / 200 B) entries=3 connections=0", phase, lang.String(), compact, m.Title, v[m.Paused], v[title] > 0, v["33%"] > 0)
					}
				})
			}
		}
	}
}

func TestHolidaySerialFieldsLocale(t *testing.T) {
	for _, from := range []i18n.Language{i18n.English, i18n.Russian} {
		to := i18n.English
		if from == to {
			to = i18n.Russian
		}
		for _, receive := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-to-%s/receive-%t", from.String(), to.String(), receive), func(t *testing.T) {
				s, o, w := holidayReviewWindows(t, from)
				h := addStreamHost(s, Host{Label: "Fixture", Protocol: protocolSerial, Address: "synthetic-port", Line: serial.Default, EnterCRLF: !receive, ReceiveCRLF: receive})
				// Persist the synthetic host in the shared temporary profile before changing
				// language in a sibling. An injected memory-only row is not a saved host.
				if err := s.saveWithResult(); err != nil {
					t.Fatal(err)
				}
				if _, ok := o.hostByID(h.ID); !ok {
					t.Fatal("synthetic host was not shared before edit")
				}
				s.openEditHostID(h.ID)
				d := modalEventDriverSize(t, s, 1400, 900)
				holidayPaint(t, d)
				form := &s.editor.form
				scrollHostFormToControl(t, s, hitDialogAdvanced)
				holidayPaint(t, d)
				b := paintedHit(t, d, hitDialogAdvanced).Bounds
				if !s.editor.advancedOpen {
					if err := d.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
						t.Fatal(err)
					}
					holidayPaint(t, d)
				}
				// Scroll the actual pane until both adjacent choice rows are visible.
				for phase, lang := range []i18n.Language{from, to} {
					if phase == 1 {
						clickSettingsChoice(t, o, o.settingsLanguageLabel(to))
					}
					holidayPaint(t, d)
					m := i18n.For(lang).Tools
					v := holidayLabels(d, form.viewport)
					for n := 0; n < 24 && (v[m.FieldEnterKey] == 0 || v[m.FieldReceiveNewline] == 0 || v[receiveNewlineLabel(receive)] == 0); n++ {
						p := form.viewport
						wheelOver(t, d, p.X+p.Width/2, p.Y+p.Height/2, 36)
						holidayPaint(t, d)
						v = holidayLabels(d, p)
					}
					if v[m.FieldEnterKey] == 0 || v[m.FieldReceiveNewline] == 0 || !s.editor.advancedOpen || s.language != lang || o.language != lang || s.modal != modalNewHost || s.selectedHostID != h.ID || s.hostDialogID != h.ID || s.editor.protocol != protocolSerial || s.editor.enterCRLF != !receive || s.editor.receiveCRLF != receive || len(w.conns) != 0 {
						t.Fatalf("editor/visibility guard: titles=%t/%t advanced=%t locale=%t/%t modal=%t selection=%t edited-id=%t serial=%t send=%t receive=%t fake-dials=%d", v[m.FieldEnterKey] > 0, v[m.FieldReceiveNewline] > 0, s.editor.advancedOpen, s.language == lang, o.language == lang, s.modal == modalNewHost, s.selectedHostID == h.ID, s.hostDialogID == h.ID, s.editor.protocol == protocolSerial, s.editor.enterCRLF, s.editor.receiveCRLF, len(w.conns))
					}
					selected := func(label string) bool {
						for _, hit := range d.Snapshot().Hits {
							b := hit.Bounds
							p := form.viewport
							if hit.Label == label && hit.Role == gfx.RoleRadio && (hit.Selected || hit.Checked) && b.Height > 0 && b.Y >= p.Y-1 && b.Y+b.Height <= p.Y+p.Height+1 {
								return true
							}
						}
						return false
					}
					if !selected(enterKeyLabel(!receive)) || !selected(receiveNewlineLabel(receive)) {
						t.Fatalf("selected hit guards: want %q + %q", enterKeyLabel(!receive), receiveNewlineLabel(receive))
					}
					t.Logf("stage=%d locale=%s send-label=%q receive-label=%q selected=%q/%q saved-host-id-preserved=%t connections=0", phase, lang.String(), m.FieldEnterKey, m.FieldReceiveNewline, enterKeyLabel(!receive), receiveNewlineLabel(receive), s.selectedHostID == h.ID)
				}
			})
		}
	}
}

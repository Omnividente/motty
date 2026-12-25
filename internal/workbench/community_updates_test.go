package workbench

import (
	"strings"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
	"motty/internal/i18n"
)

func TestCommunityUpdatesUseOnlyTheFork(t *testing.T) {
	previous := distribution
	distribution = "ru"
	t.Cleanup(func() { distribution = previous })
	options := testOptions(t)
	var opened []string
	options.OpenURL = func(url string) error { opened = append(opened, url); return nil }
	state := newTestState(t, options)
	state.setLanguage(i18n.Russian)
	state.updateAtStart = true
	if !strings.Contains(state.diagnosticReport(), "automatic update check: false\n") || state.snapshot().UpdateCheck == "off" {
		t.Fatal("diagnostics must report the effective policy without changing the saved preference")
	}
	state.scheduleUpdateCheck(time.Hour)
	state.checkForUpdates(false)
	if state.update.timer != nil || state.update.checking || len(opened) != 0 {
		t.Fatal("automatic check in community build")
	}
	state.Click(hitSettings)
	state.selectSettingsCategory(settingsUpdates)
	canvas := new(gfx.Canvas)
	state.Paint(canvas, gfx.Size{Width: 1200, Height: 900})
	if _, ok := hitByID(canvas, hitSettingsUpdateStartToggle); ok {
		t.Fatal("automatic updates offered")
	}
	if hit, ok := hitByID(canvas, hitSettingsUpdateCheck); !ok || hit.Label != "Открыть выпуски" {
		t.Fatalf("release action: %q, present=%v", hit.Label, ok)
	}
	state.Click(hitSettingsUpdateCheck)
	if len(opened) != 1 || opened[0] != "https://github.com/Omnividente/motty/releases/latest" || state.update.checking {
		t.Fatalf("manual update: %v, checking=%v", opened, state.update.checking)
	}
}

package workbench

import (
	"fmt"
	"strings"
	"testing"

	"motty/internal/i18n"
)

// The protocol filter is intentionally a default for unprefixed addresses.
// The SSH example must not advertise its prefix as universally optional.
func TestQuickConnectSSHHelpMatchesFilter(t *testing.T) {
	locales := []struct {
		lang i18n.Language
		desc string
	}{
		{i18n.English, "Default SSH port: 22"},
		{i18n.Russian, "Стандартный порт SSH — 22"},
		{i18n.Chinese, "SSH 默认端口：22"},
		{i18n.TraditionalChinese, "SSH 預設連接埠：22"},
	}
	filters := []struct {
		name     string
		kind     hostConnectionType
		protocol hostProtocol
		port     uint16
		label    string
		files    bool
	}{
		{"all", connectionAll, protocolSSH, 22, "SSH", false},
		{"ftp", connectionFTP, protocolFTP, 21, "FTP", true},
	}
	for _, locale := range locales {
		for _, surface := range []string{"page", "sidebar"} {
			for _, filter := range filters {
				for _, width := range []int{1400, 1024} {
					t.Run(fmt.Sprintf("%s/%s/%s/%d", locale.lang, surface, filter.name, width), func(t *testing.T) {
						world, options := newWorld(t)
						state := newTestState(t, options)
						state.setLanguage(locale.lang)
						exampleID := hitQuickConnectExample.At(0)
						if surface == "sidebar" {
							// The existing fixture opens a synthetic session with
							// the injected fake Dial function, never a real host.
							openHostsPanelForTest(t, state)
							state.hostsPanel.kind, state.hostsPanel.stale = filter.kind, true
							exampleID = hitQuickConnectPanelExample.At(0)
						} else {
							state.hostSearchType = filter.kind
							state.syncVisible()
						}
						beforeDials, beforeSessions := len(world.configs), len(state.sessions)
						driver := modalEventDriverSize(t, state, width, 900)
						if err := driver.Paint(); err != nil {
							t.Fatal(err)
						}
						// Open the actual painted syntax action in the search
						// field, rather than forcing the popover-open flag.
						trigger, found := hitQuickConnectPopover, false
						for _, hit := range driver.Snapshot().Hits {
							if !hit.IsLabel && !hit.Disabled && hit.Bounds.Width > 0 && hit.Label == state.messages.QuickConnectHint.Trigger {
								if found {
									t.Fatal("duplicate syntax trigger")
								}
								trigger, found = hit.ID, true
							}
						}
						if !found {
							t.Fatalf("syntax trigger %q was not painted", state.messages.QuickConnectHint.Trigger)
						}
						clickPaintedHit(t, driver, trigger)
						snapshot := driver.Snapshot()
						row, found := hitByIDSnapshot(snapshot.Hits, exampleID)
						if !found || row.Label != "ssh user@192.168.1.10" || row.Bounds.Width <= 0 {
							t.Fatalf("missing explicit SSH example: %+v", row)
						}
						t.Run("copy", func(t *testing.T) {
							fullText, fullLabel := false, false
							for i, text := range snapshot.Texts {
								if text.Value == row.Hint || text.Value == locale.desc {
									t.Logf("painted copy %q; width %.1f in %.1f", text.Value, snapshot.TextWidths[i], text.Bounds.Width)
								}
								if text.Value == locale.desc && snapshot.TextWidths[i] <= text.Bounds.Width {
									fullText = true
								}
							}
							for _, label := range snapshot.Labels {
								if label.Value == locale.desc {
									fullLabel = true
								}
							}
							t.Logf("SSH example %q; hint=%q", row.Label, row.Hint)
							if row.Hint != locale.desc || !fullText || !fullLabel {
								t.Errorf("SSH explanation = %q, want %q (full measured painted text=%v, rendered label=%v)", row.Hint, locale.desc, fullText, fullLabel)
							}
						})
						t.Run("routing", func(t *testing.T) {
							clickPaintedHit(t, driver, exampleID)
							query := state.typedQuery()
							scope := state.hostsPageConnectionScope()
							if surface == "sidebar" {
								query, scope = state.hostsPanel.search.Text(), quickConnectScope{kind: state.hostsPanel.kind}
							}
							if query != row.Label || scope.kind != filter.kind {
								t.Fatalf("example filled %q, active filter %v; want %q, %v", query, scope.kind, row.Label, filter.kind)
							}
							for _, input := range []struct {
								name     string
								query    string
								protocol hostProtocol
								port     uint16
								label    string
								files    bool
							}{
								{"explicit", query, protocolSSH, 22, "SSH", false},
								{"bare", strings.TrimPrefix(query, "ssh "), filter.protocol, filter.port, filter.label, filter.files},
							} {
								if surface == "sidebar" {
									state.hostsPanel.search.SetText(input.query)
									state.hostsPanel.stale = true
								} else {
									state.clearSearch()
									typeSearch(state, input.query)
								}
								if err := driver.Paint(); err != nil {
									t.Fatal(err)
								}
								preview := state.hostsPageQuickConnectPreview()
								if surface == "sidebar" {
									preview = state.hostsPanelQuickConnectPreview()
								}
								parsed, err := parseConnection(input.query)
								if err != nil {
									t.Fatal(err)
								}
								resolvedScope := scope
								resolvedScope.applyProtocol(&parsed)
								if !preview.canConnect || !preview.isTemporary || preview.protocolLabel != input.label ||
									parsed.protocol != input.protocol || parsed.port != input.port || parsed.files != input.files {
									t.Fatalf("%s %q: preview=%+v protocol=%v port=%d files=%v; want %s port %d files=%v", input.name, input.query, preview, parsed.protocol, parsed.port, parsed.files, input.label, input.port, input.files)
								}
								t.Logf("%s %q: %s port %d files=%v", input.name, input.query, preview.protocolLabel, parsed.port, parsed.files)
							}
							if len(world.configs) != beforeDials || len(state.sessions) != beforeSessions {
								t.Fatal("help/preview opened an unexpected session")
							}
						})
					})
				}
			}
		}
	}
}

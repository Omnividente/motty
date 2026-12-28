package workbench

import (
	"testing"

	"github.com/vivaui/viva/gfx"
)

func TestSnippetDraftPinLocale(t *testing.T) {
	checkSnippetDraftActions(t, func(state *State) gfx.ID { state.toggleCommandPin(0); return hitCommandPin.At(0) })
}

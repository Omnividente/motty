package workbench

import "testing"

func TestSharedRetentionLegacyFixedTen(t *testing.T) {
	legacy := newTestState(t, testOptions(t))
	store := newHistoryFixture(t)
	historyStep(t, "v0.5.23", legacy, store, "legacy", "read,archive,write,prune:10", 10, nil)
}

package workbench

import (
	"context"
	"encoding/json"
	"testing"
)

func TestSharedRetentionTwoInstallations(t *testing.T) {
	a := newTestState(t, testOptions(t))
	b := newTestState(t, testOptions(t))
	if !a.setSyncKeepVersions(30) || a.syncKeepCount() != 30 || b.syncKeepCount() != 10 {
		t.Fatal("fixture settings")
	}
	records, err := a.store().Records()
	if err != nil {
		t.Fatal(err)
	}
	localOK := false
	for _, r := range records {
		if r.Kind == kindDeviceSetting && r.ID == "sync_keep_versions" && !r.Deleted {
			var payload recordPayload
			if err := json.Unmarshal(r.Payload, &payload); err != nil {
				t.Fatal(err)
			}
			localOK = string(payload.Data) == "30"
		}
	}
	if !localOK {
		t.Fatal("missing local-only setting")
	}
	s := newHistoryFixture(t)
	historyStep(t, "A30", a, s, "a1", "read,archive,write,prune:30", 30, nil)
	v, err := s.Versions(context.Background())
	if err != nil || len(v) != 30 {
		t.Fatal("first 30 versions")
	}
	historyStep(t, "B10", b, s, "b1", "read,archive,write,prune:10", 10, nil)
	for _, old := range v[10:] {
		if _, ok := s.versions[old.ID]; ok {
			t.Fatal("old ID unexpectedly retained")
		}
	}
	historyStep(t, "A30-again", a, s, "a2", "read,archive,write,prune:30", 11, nil)
	for _, old := range v[10:] {
		if _, ok := s.versions[old.ID]; ok {
			t.Fatal("raised limit resurrected an old ID")
		}
	}
	historyStep(t, "A-no-new-data", a, s, "", "read", 11, nil)
	s.failPut = true
	historyStep(t, "B-write-fails", b, s, "b2", "read,archive,write", 12, errWriteFixture)
	s.failPut = false
	s.failPrune = true
	// The copy of the preceding (unchanged) main is stored again under the same ID.
	historyStep(t, "B-prune-refuses", b, s, "b3", "read,archive,write,prune:10", 12, nil)
	s.failPrune = false
	historyStep(t, "B-recovers", b, s, "b4", "read,archive,write,prune:10", 10, nil)
	if a.syncKeepCount() != 30 || b.syncKeepCount() != 10 {
		t.Fatal("cross-client setting leak")
	}
	t.Log("profiles=A:30,B:10 after all rounds; at least 20 older IDs remained absent after A uploaded again")
}

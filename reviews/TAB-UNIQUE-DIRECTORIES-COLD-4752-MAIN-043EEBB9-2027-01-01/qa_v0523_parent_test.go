package workbench

import "testing"

// Historical witness, only for v0.5.23. A bounded observation of the original
// line and read sequence, rather than only the timeouts in the forward oracle.
func TestQAV0523ParentSticks(t *testing.T) {
	q := qaNewCold(t, false, true)
	for _, stage := range []string{"old-first", "old-second", "old-third", "old-fourth"} {
		q.tab()
		q.check(stage, qaP, 0)
		if q.pc.cache[qaParent] != nil || q.pc.inflight[qaParent] {
			t.Fatalf("%s unexpectedly scheduled child directory", stage)
		}
	}
	q.reads(qaRoot)
}

package vault

import (
	"fmt"
	"testing"
)

// All values and the keystore are synthetic; openVault uses only t.TempDir.
func TestReviewRUSettingsTerminologyVaultCount(t *testing.T) {
	v, _ := openVault(t, &memoryKeystore{})
	stamp := 0
	v.SetStamper(func() (string, error) { stamp++; return fmt.Sprintf("%04d", stamp), nil })
	n := func(stage string, want int) {
		t.Helper()
		got := v.Len()
		t.Logf("stage=%s count=%d want=%d", stage, got, want)
		if got != want {
			t.Errorf("%s unexpected count", stage)
		}
	}
	n("empty", 0)
	if err := v.Set("aikey:fixture-only", "synthetic-token"); err != nil {
		t.Fatal(err)
	}
	n("token-only", 1)
	if err := v.Set("credential:fixture-only", "synthetic-password"); err != nil {
		t.Fatal(err)
	}
	n("password-and-token", 2)
	if err := v.Delete("aikey:fixture-only"); err != nil {
		t.Fatal(err)
	}
	n("one-live-one-tombstone", 1)
	if err := v.Delete("credential:fixture-only"); err != nil {
		t.Fatal(err)
	}
	n("only-tombstones-key-loaded", 0)
	v.DropKeyForTests()
	n("only-tombstones-key-unloaded-record-count", 2)
}

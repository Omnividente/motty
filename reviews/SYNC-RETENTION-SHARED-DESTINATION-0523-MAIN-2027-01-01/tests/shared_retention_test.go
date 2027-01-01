package workbench

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"motty/internal/backup"
	"motty/internal/cloudsync"
	"motty/internal/configstore"
)

const destination = "synthetic.mottybak"
const fixturePassphrase = "local synthetic fixture"

var errWriteFixture = errors.New("injected fixture write error")
var errPruneFixture = errors.New("injected fixture pruning error")

// Two isolated installations share only this in-memory store. No HTTP, files
// outside the temporary profiles, stored service credentials or actual backups.
type sharedRetentionStore struct {
	data               []byte
	tag                int
	versions           map[string][]byte
	calls              []string
	failPut, failPrune bool
}

func (s *sharedRetentionStore) Test(context.Context) error { return nil }
func (s *sharedRetentionStore) Get(context.Context) ([]byte, string, error) {
	s.calls = append(s.calls, "read")
	return bytes.Clone(s.data), fmt.Sprint(s.tag), nil
}
func (s *sharedRetentionStore) Put(_ context.Context, b []byte, previous string) (string, error) {
	s.calls = append(s.calls, "write")
	if s.failPut {
		return "", errWriteFixture
	}
	if previous != fmt.Sprint(s.tag) {
		return "", cloudsync.ErrChanged
	}
	s.tag++
	s.data = bytes.Clone(b)
	return fmt.Sprint(s.tag), nil
}
func (s *sharedRetentionStore) PutVersion(_ context.Context, when time.Time, b []byte) error {
	s.calls = append(s.calls, "archive")
	s.versions[cloudsync.VersionPath(destination, when, b)] = bytes.Clone(b)
	return nil
}
func (s *sharedRetentionStore) Versions(context.Context) ([]cloudsync.Version, error) {
	var out []cloudsync.Version
	for id, b := range s.versions {
		when, ok := cloudsync.ParseVersionPath(destination, id)
		if !ok {
			return nil, errors.New("invalid fixture ID")
		}
		out = append(out, cloudsync.Version{ID: id, When: when, Size: int64(len(b))})
	}
	cloudsync.SortVersions(out)
	return out, nil
}
func (s *sharedRetentionStore) GetVersion(_ context.Context, id string) ([]byte, error) {
	if b, ok := s.versions[id]; ok {
		return bytes.Clone(b), nil
	}
	return nil, cloudsync.ErrNotFound
}
func (s *sharedRetentionStore) PruneVersions(ctx context.Context, keep int) error {
	s.calls = append(s.calls, fmt.Sprintf("prune:%d", keep))
	if s.failPrune {
		return errPruneFixture
	}
	v, err := s.Versions(ctx)
	if err != nil {
		return err
	}
	if len(v) > keep {
		for _, old := range v[keep:] {
			delete(s.versions, old.ID)
		}
	}
	return nil
}

func newHistoryFixture(t *testing.T) *sharedRetentionStore {
	t.Helper()
	at := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	main, err := backup.Seal(backup.Document{Created: at.Add(40 * time.Hour), Format: configFormat}, fixturePassphrase)
	if err != nil {
		t.Fatal(err)
	}
	s := &sharedRetentionStore{data: main, tag: 1, versions: map[string][]byte{}}
	for n := 0; n < 32; n++ {
		b := []byte(fmt.Sprintf("synthetic-history-%02d", n))
		s.versions[cloudsync.VersionPath(destination, at.Add(time.Duration(n)*time.Hour), b)] = b
	}
	return s
}

// Each new local record forces a real read/merge/upload (not a stubbed upload
// decision). No user records are read: the two profiles come from newWorld.
func historyStep(t *testing.T, label string, st *State, store *sharedRetentionStore, marker string, wantCalls string, wantCopies int, wantErr error) {
	t.Helper()
	if marker != "" {
		_, err := st.store().Commit(configstore.Change{Writer: "retention-test", Put: []configstore.Entry{{Kind: "retention-fixture", ID: marker, Payload: []byte(`"synthetic"`)}}})
		if err != nil {
			t.Fatal(err)
		}
	}
	oldTag := store.tag
	oldMain := bytes.Clone(store.data)
	startCopies := len(store.versions)
	store.calls = nil
	st.sync.manual = true
	st.sync.working = true
	st.sync.err = nil
	st.syncRound(store, fixturePassphrase, 1)
	deadline := time.Now().Add(20 * time.Second)
	for st.sync.working {
		st.drainAI()
		if time.Now().After(deadline) {
			t.Fatal("fixture sync timed out")
		}
		if st.sync.working {
			time.Sleep(3 * time.Millisecond)
		}
	}
	actual := strings.Join(store.calls, ",")
	if actual != wantCalls || !errors.Is(st.sync.err, wantErr) || len(store.versions) != wantCopies {
		t.Fatalf("%s calls=%s err=%v prior=%d after=%d, want %s %v %d", label, actual, st.sync.err, startCopies, len(store.versions), wantCalls, wantErr, wantCopies)
	}
	written := strings.Contains(wantCalls, "write") && wantErr == nil
	if written {
		if store.tag != oldTag+1 || bytes.Equal(oldMain, store.data) || st.sync.etag != fmt.Sprint(store.tag) {
			t.Fatal("main write or reported ETag mismatch")
		}
	} else if store.tag != oldTag || !bytes.Equal(oldMain, store.data) {
		t.Fatal("unexpected main write")
	}
	doc, err := backup.Open(store.data, fixturePassphrase)
	if err != nil {
		t.Fatal("main unreadable:", err)
	}
	containsMark := slices.ContainsFunc(doc.Records, func(r configstore.Record) bool { return r.Kind == "retention-fixture" && r.ID == marker })
	if marker != "" && containsMark != written {
		t.Fatal("marker in main differs from expected write outcome")
	}
	if slices.ContainsFunc(doc.Records, func(r configstore.Record) bool { return r.Kind == kindDeviceSetting || r.ID == "sync_keep_versions" }) {
		t.Fatal("installation record in uploaded document")
	}
	result := "ok"
	if wantErr != nil {
		result = "write-error"
	}
	t.Logf("step=%s operations=%s versions=%d->%d main-written=%t main-readable=true device-records-in-main=0 sync=%s", label, actual, startCopies, len(store.versions), written, result)
}

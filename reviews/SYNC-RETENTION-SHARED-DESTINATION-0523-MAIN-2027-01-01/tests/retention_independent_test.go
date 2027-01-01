package cloudsync_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"
	"testing"

	"motty/internal/cloudsync"
	"motty/internal/s3"
	"motty/internal/webdav"
)

// No request ever reaches a socket. Only the two listing forms and deletion of
// an existing fixture entry are emulated. The production client, not this
// transport, determines whether and which keys it will delete.
type retentionTransport struct {
	backend string
	files   map[string]string
	deletes []string
	fail    bool
}

func (m *retentionTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	reply := func(code int, body string) (*http.Response, error) {
		return &http.Response{StatusCode: code, Status: fmt.Sprintf("%d %s", code, http.StatusText(code)), Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	}
	if r.URL.Host != "fixture.invalid" {
		return nil, fmt.Errorf("unexpected host")
	}
	var b strings.Builder
	switch {
	case m.backend == "WebDAV" && r.Method == "PROPFIND" && r.URL.Path == "/root/" && r.Header.Get("Depth") == "1":
		b.WriteString("<d:multistatus xmlns:d=\"DAV:\">")
		for p := range m.files {
			fmt.Fprintf(&b, "<d:response><d:href>/root/%s</d:href></d:response>", p)
		}
		b.WriteString("</d:multistatus>")
		return reply(207, b.String())
	case m.backend == "S3" && r.Method == "GET" && r.URL.Path == "/fixture/" && r.URL.Query().Get("list-type") == "2" && r.URL.Query().Get("prefix") == "backup.":
		b.WriteString("<ListBucketResult>")
		for p := range m.files {
			if strings.HasPrefix(p, "backup.") {
				fmt.Fprintf(&b, "<Contents><Key>%s</Key><Size>1</Size></Contents>", p)
			}
		}
		b.WriteString("</ListBucketResult>")
		return reply(200, b.String())
	case r.Method == "DELETE":
		prefix := "/root/"
		if m.backend == "S3" {
			prefix = "/fixture/"
		}
		key, ok := strings.CutPrefix(r.URL.Path, prefix)
		if !ok {
			return nil, fmt.Errorf("unexpected deletion path")
		}
		m.deletes = append(m.deletes, key)
		if m.fail {
			return reply(403, "")
		}
		if _, ok := m.files[key]; !ok {
			return nil, fmt.Errorf("attempted to delete unknown fixture key")
		}
		delete(m.files, key)
		return reply(204, "")
	default:
		return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
	}
}
func (m *retentionTransport) client(t *testing.T) cloudsync.VersionPruner {
	t.Helper()
	httpc := &http.Client{Transport: m}
	if m.backend == "WebDAV" {
		c, e := webdav.New(webdav.Config{URL: "https://fixture.invalid/root", Path: "backup.mottybak"}, httpc)
		if e != nil {
			t.Fatal(e)
		}
		return c
	}
	c, e := s3.New(s3.Config{Endpoint: "https://fixture.invalid", PathStyle: true, Bucket: "fixture", Key: "backup.mottybak", AccessKey: "fixture", Secret: "fixture"}, httpc)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func TestIndependentSharedRetentionBackends(t *testing.T) {
	for _, backend := range []string{"WebDAV", "S3"} {
		t.Run(backend, func(t *testing.T) {
			ctx := context.Background()
			m := &retentionTransport{backend: backend, files: map[string]string{}}
			protected := []string{"backup.mottybak", "backup.notes.mottybak", "other.20261201-000000-000000000001.mottybak"}
			for _, p := range protected {
				m.files[p] = "control"
			}
			var names []string
			for i := range 32 {
				// In chronological order, deliberately independent of VersionPath/SortVersions.
				p := fmt.Sprintf("backup.20261201-00%02d00-%012x.mottybak", i, i)
				names = append(names, p)
				m.files[p] = "history"
			}
			a, b := m.client(t), m.client(t)
			check := func(from, to int) {
				t.Helper()
				actual := slices.Clone(m.deletes)
				m.deletes = nil
				sort.Strings(actual)
				if !slices.Equal(actual, names[from:to]) {
					t.Fatalf("deleted keys %v, want %v", actual, names[from:to])
				}
				for _, p := range protected {
					if m.files[p] != "control" {
						t.Fatal("unrelated or primary key changed")
					}
				}
				for i, p := range names {
					_, ok := m.files[p]
					if ok != (i >= to) {
						t.Fatalf("wrong retained set at index %d", i)
					}
				}
			}
			if e := a.PruneVersions(ctx, 30); e != nil {
				t.Fatal(e)
			}
			check(0, 2)
			m.fail = true
			if e := b.PruneVersions(ctx, 10); e == nil {
				t.Fatal("expected remote refusal")
			}
			if len(m.deletes) != 1 {
				t.Fatalf("refused requests=%d", len(m.deletes))
			}
			m.deletes = nil
			check(2, 2)
			m.fail = false
			if e := b.PruneVersions(ctx, 10); e != nil {
				t.Fatal(e)
			}
			check(2, 22)
			if e := a.PruneVersions(ctx, 30); e != nil {
				t.Fatal(e)
			}
			check(22, 22)
			t.Logf("backend=%s older=32->30->30(refused)->10->10 controls=3/3 denied-error=true sockets=0", backend)
		})
	}
}

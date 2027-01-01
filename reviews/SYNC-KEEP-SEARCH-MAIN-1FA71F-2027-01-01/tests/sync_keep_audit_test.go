package workbench

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"motty/internal/gist"
	"motty/internal/i18n"
	"motty/internal/repofile"
)

// Synthetic profiles and manual sync only. Reject standard HTTP transport;
// never dispatch a test/upload/download/remove/restore action to any service.
func keepNoHTTP(t *testing.T) {
	t.Helper()
	orig := http.DefaultTransport
	var attempts atomic.Int32
	reject := func(context.Context, string, string) (net.Conn, error) {
		attempts.Add(1)
		return nil, fmt.Errorf("offline fixture")
	}
	// Remain a concrete *http.Transport: the product clones the defaults.
	r := &http.Transport{DialContext: reject, DialTLSContext: reject}
	http.DefaultTransport = r
	t.Cleanup(func() {
		http.DefaultTransport = orig
		r.CloseIdleConnections()
		if n := attempts.Load(); n != 0 {
			t.Errorf("unexpected HTTP transport dials: %d", n)
		}
	})
}

func keepTarget(kind syncKind) syncState {
	s := syncState{kind: kind, id: "fixture", revision: 1, etag: "fixture-etag", last: time.Unix(1600000000, 0).UTC(), manual: true}
	switch kind {
	case syncWebDAV:
		s.url = "https://dav.invalid/item"
	case syncS3:
		s.s3 = s3Settings{endpoint: "https://s3.invalid", bucket: "fixture"}
	}
	return s
}

func keepPaint(s *State, z gfx.Size) *gfx.Canvas { c := new(gfx.Canvas); s.Paint(c, z); return c }
func keepNorm(s string) string                   { return strings.Join(strings.Fields(s), "") }
func keepParts(c *gfx.Canvas, want string) ([]gfx.Text, bool) {
	norm := keepNorm(want)
	for i := range c.Texts() {
		var part string
		var out []gfx.Text
		for _, x := range c.Texts()[i:] {
			if strings.TrimSpace(x.Value) == "" {
				continue
			}
			part += keepNorm(x.Value)
			if !strings.HasPrefix(norm, part) {
				break
			}
			out = append(out, x)
			if part == norm {
				return out, true
			}
		}
	}
	return nil, false
}
func keepGeometry(t *testing.T, s *State, z gfx.Size, lang i18n.Language) {
	t.Helper()
	var c *gfx.Canvas
	var title, note []gfx.Text
	visible := func(xs []gfx.Text) bool {
		for _, x := range xs {
			if !rectContains(gfx.Rect{Width: z.Width, Height: z.Height}, x.Bounds) || (x.HasClip && !rectContains(x.ClipOf, x.Bounds)) {
				return false
			}
		}
		return len(xs) > 0
	}
	m := i18n.For(lang).Tools
	for step := 0; step < 18; step++ {
		c = keepPaint(s, z)
		title, _ = keepParts(c, m.SyncKeep)
		note, _ = keepParts(c, m.SyncKeepDescription)
		if visible(title) && visible(note) {
			break
		}
		s.Scroll(gfx.ScrollEvent{X: z.Width * .8, Y: z.Height * .65, DeltaY: 70, Precise: true})
	}
	if !visible(title) || !visible(note) {
		t.Fatalf("missing full visible title/warning %s size=%v scroll=%.1f title=%+v note=%+v", lang, z, s.settingsScroll, title, note)
	}
	controls := []gfx.ID{hitSyncKeepMinus, hitSyncKeepValue, hitSyncKeepPlus}
	for _, id := range controls {
		h, ok := hitByID(c, id)
		if !ok || !rectContains(gfx.Rect{Width: z.Width, Height: z.Height}, h.Bounds) {
			t.Fatalf("missing or clipped control: %+v", h)
		}
		for _, x := range append(append([]gfx.Text(nil), title...), note...) {
			if rectsOverlap(x.Bounds, h.Bounds) {
				t.Fatalf("text overlaps control: %s", x.Value)
			}
		}
	}
	t.Logf("display %s %.0fx%.0f font=%d title=%q warning=%q warningLines=%d controls=3 nonoverlap=true", lang, z.Width, z.Height, s.interfaceTextSize, m.SyncKeep, m.SyncKeepDescription, len(note))
}
func TestKeepAuditSecondWindow(t *testing.T) {
	keepNoHTTP(t)
	for _, k := range []syncKind{syncWebDAV, syncS3} {
		for _, size := range [][3]int{{1400, 900, 14}, {820, 580, 18}} {
			for _, l := range []i18n.Language{i18n.English, i18n.Russian} {
				t.Run(fmt.Sprintf("service%d_%dx%d_%d_%s", k, size[0], size[1], size[2], l), func(t *testing.T) {
					w, o := newWorld(t)
					o.Group = NewGroup()
					s := newTestState(t, o)
					target := keepTarget(k)
					s.sync = target
					s.chooseLanguage(l)
					s.setInterfaceTextSize(interfaceTextSize(size[2]))
					if err := s.saveWithResult(); err != nil {
						t.Fatal(err)
					}
					other := newTestState(t, o)
					s.Click(hitSettings)
					z := gfx.Size{Width: float32(size[0]), Height: float32(size[1])}
					title := s.messages.Tools.SyncKeep
					if x := settingsSearchEnter(t, s, title, z); x != title {
						t.Fatalf("search opened %q want %q", x, title)
					}
					keepGeometry(t, s, z, l)
					if s.syncKeepCount() != 10 {
						t.Fatal("default is not 10")
					}
					s.Click(hitSyncKeepPlus)
					if s.syncKeepCount() != 11 {
						t.Fatal("plus did not store 11")
					}
					s.Click(hitSyncKeepValue)
					if !s.syncKeepEdit.editing {
						t.Fatal("numeric field not editing")
					}
					in := &s.syncKeepEdit.input
					if x := in.Selection(); x.Start != 0 || x.End != 2 {
						t.Fatalf("initial selection %+v", x)
					}
					app.TextEvent{Kind: app.TextInsert, Text: "73"}.Apply(in)
					in.SetSelection(text.Range{Start: 1, End: 2})
					to := i18n.Russian
					if l == i18n.Russian {
						to = i18n.English
					}
					other.chooseLanguage(to)
					if err := other.saveWithResult(); err != nil {
						t.Fatal(err)
					}
					if s.language != to || s.interfaceTextSize != interfaceTextSize(size[2]) {
						t.Fatalf("peer language/font not propagated %v/%v", s.language, s.interfaceTextSize)
					}
					keepGeometry(t, s, z, to)
					if !s.syncKeepEdit.editing || in.String() != "73" || in.Selection() != (text.Range{Start: 1, End: 2}) {
						t.Fatalf("draft editing=%t text=%q range=%v", s.syncKeepEdit.editing, in.String(), in.Selection())
					}
					if !s.Key(gfx.KeyEvent{Key: gfx.KeyEscape, Target: hitSyncKeepValue}).Handled || s.syncKeepEdit.editing {
						t.Fatal("Escape did not discard edit")
					}
					if !s.sync.sameRevision(target) || s.sync.etag != target.etag || !s.sync.last.Equal(target.last) || !s.sync.manual || s.sync.working || s.sync.timer != nil || len(w.configs) != 0 {
						t.Fatalf("changed target or activity")
					}
					loaded, _, err := loadState(o.StatePath)
					if err != nil || loaded.SyncKeepVersions != 11 || loaded.Sync == nil || loaded.Sync.ID != target.id || loaded.Sync.ETag != target.etag || !loaded.Sync.target().sameRevision(target) {
						t.Fatalf("persisted count/target mismatch err=%v", err)
					}
					if s.syncKeepCount() != 11 {
						t.Fatalf("cancel changed count to %d", s.syncKeepCount())
					}
					t.Logf("second-window %s→%s exact-title Enter; stored=11 draft=73 selection=1:2 preserved; Escape=11 target/revision/ETag/time unchanged; no sync timer or fake dial", l, to)
				})
			}
		}
	}
}
func keepHit(s *State, query string) bool {
	if !s.settingsSearching() {
		return false
	}
	for _, v := range s.settings.results[:s.settings.count] {
		if v.anchor == query {
			return true
		}
	}
	return false
}
func TestKeepAuditFreshVisibility(t *testing.T) {
	keepNoHTTP(t)
	for _, l := range []i18n.Language{i18n.English, i18n.Russian} {
		w, o := newWorld(t)
		s := newTestState(t, o)
		s.setLanguage(l)
		s.Click(hitSettings)
		s.selectSettingsCategory(settingsBackup)
		s.selectSettingsTab(settingsTabBackupSync)
		for _, v := range []struct {
			name   string
			target syncState
			want   bool
		}{
			{"none", syncState{}, false}, {"incomplete-S3", syncState{kind: syncS3, s3: s3Settings{endpoint: "https://s3.invalid"}}, false}, {"WebDAV", keepTarget(syncWebDAV), true}, {"S3", keepTarget(syncS3), true},
			{"GitHub-Gist", syncState{kind: syncGist}, false}, {"Gitee", syncState{kind: syncGist, gist: gistSettings{provider: gist.Gitee}}, false},
			{"Gitea", syncState{kind: syncRepofile, repofile: repofileSettings{provider: repofile.Gitea, repository: "fixture/repo"}}, false}, {"GitLab", syncState{kind: syncRepofile, repofile: repofileSettings{provider: repofile.GitLab, repository: "fixture/repo"}}, false}, {"CNB", syncState{kind: syncRepofile, repofile: repofileSettings{provider: repofile.CNB, repository: "fixture/repo"}}, false},
		} {
			s.clearSettingsSearch()
			s.sync = v.target
			s.sync.manual = true
			c := keepPaint(s, gfx.Size{Width: 1400, Height: 3000})
			_, paint := hitByID(c, hitSyncKeepValue)
			query := s.messages.Tools.SyncKeep
			typeInto(s, hitSettingsSearch, query)
			matched := keepHit(s, query)
			if paint != v.want || matched != v.want || len(w.configs) != 0 {
				t.Errorf("%s %s paint=%t search=%t want=%t", l, v.name, paint, matched, v.want)
			}
			t.Logf("fresh %s %s painted=%t search=%t", l, v.name, paint, matched)
		}
	}
}

// Read the actual search menu hit, not the query input echo or the index alone.
func keepMenuHit(s *State, z gfx.Size, q string) bool {
	c := keepPaint(s, z)
	for _, h := range c.Hits() {
		if h.ID.Scope() == hitSettingsResultList && h.Label == q && !h.Offscreen && !h.IsLabel && h.Bounds.Width > 0 && rectContains(gfx.Rect{Width: z.Width, Height: z.Height}, h.Bounds) {
			return true
		}
	}
	return false
}
func TestKeepAuditLiveQuery(t *testing.T) {
	keepNoHTTP(t)
	for _, l := range []i18n.Language{i18n.English, i18n.Russian} {
		t.Run(l.String(), func(t *testing.T) {
			w, o := newWorld(t)
			o.Group = NewGroup()
			s := newTestState(t, o)
			s.sync = keepTarget(syncWebDAV)
			s.chooseLanguage(l)
			if err := s.saveWithResult(); err != nil {
				t.Fatal(err)
			}
			other := newTestState(t, o)
			s.Click(hitSettings)
			q := s.messages.Tools.SyncKeep
			typeInto(s, hitSettingsSearch, q)
			z := gfx.Size{Width: 1400, Height: 900}
			for range 3 {
				keepPaint(s, z)
			}
			if !keepHit(s, q) || !keepMenuHit(s, z, q) {
				t.Fatal("initial WebDAV query missing retention")
			}
			other.stopCloudSync()
			if s.sync.configured() {
				t.Fatal("stop did not propagate")
			}
			for range 3 {
				keepPaint(s, z)
			}
			retained := keepHit(s, q)
			if ui := keepMenuHit(s, z, q); ui != retained {
				t.Fatalf("WebDAV→off index=%t painted menu=%t", retained, ui)
			}
			s.clearSettingsSearch()
			s.selectSettingsCategory(settingsBackup)
			s.selectSettingsTab(settingsTabBackupSync)
			c := keepPaint(s, gfx.Size{Width: 1400, Height: 3000})
			_, row := hitByID(c, hitSyncKeepValue)
			typeInto(s, hitSettingsSearch, q)
			fresh := keepHit(s, q)
			if row || fresh {
				t.Fatalf("stopped target still has row=%t fresh=%t", row, fresh)
			}
			// Reconnect only the inert local configuration: no activation/test request.
			if err := other.commitSyncTargets(keepTarget(syncWebDAV), nil, nil); err != nil {
				t.Fatal(err)
			}
			if !s.sync.configured() {
				t.Fatal("local config did not propagate")
			}
			for range 3 {
				keepPaint(s, z)
			}
			restored := keepHit(s, q)
			if ui := keepMenuHit(s, z, q); ui != restored {
				t.Fatalf("off→WebDAV index=%t painted menu=%t", restored, ui)
			}
			s.clearSettingsSearch()
			typeInto(s, hitSettingsSearch, q)
			freshRestored := keepHit(s, q)
			t.Logf("unchanged query %s: after WebDAV→off menu=%t actual-row=%t fresh-query=%t; after local off→WebDAV menu=%t fresh-query=%t", l, retained, row, fresh, restored, freshRestored)
			if retained || !restored || !freshRestored || len(w.configs) != 0 || s.sync.working || s.sync.timer != nil {
				t.Errorf("persistent search and visible state disagree or side effect")
			}
		})
	}
}

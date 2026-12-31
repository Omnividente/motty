package workbench

import (
	"errors"
	"fmt"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"motty/internal/repofile"
	"net/http"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type deny4542 struct{ calls atomic.Int64 }

func (d *deny4542) RoundTrip(*http.Request) (*http.Response, error) {
	d.calls.Add(1)
	return nil, errors.New("synthetic transport disabled")
}
func words4542(s string) string { return strings.Join(strings.Fields(s), "") }
func paint4542(t *testing.T, d *app.Driver) string {
	t.Helper()
	if err := d.Paint(); err != nil {
		t.Fatal(err)
	}
	var a []string
	for _, l := range d.Snapshot().Labels {
		if l.Layer >= dialogLayer+4 {
			a = append(a, l.Value)
		}
	}
	return words4542(strings.Join(a, ""))
}
func TestReview4542(t *testing.T) {
	v := os.Getenv("REVIEW_TAG")
	if v != "20" && v != "21" {
		t.Fatal("set REVIEW_TAG to 20 or 21")
	}
	deny := new(deny4542)
	oldHTTP := http.DefaultTransport
	http.DefaultTransport = deny
	t.Cleanup(func() { http.DefaultTransport = oldHTTP })
	for _, p := range []struct {
		name     string
		provider repofile.Provider
		action   gfx.ID
	}{{"Gitea", repofile.Gitea, hitSyncConfigureGitea}, {"GitLab", repofile.GitLab, hitSyncConfigureGitLab}, {"CNB", repofile.CNB, hitSyncConfigureCNB}} {
		for _, l := range []struct{ tag, clause string }{{"en", "Leave the repository empty to stop syncing."}, {"ru", "Чтобы остановить синхронизацию, оставьте поле репозитория пустым."}, {"zh-CN", "仓库留空则停止同步。"}, {"zh-TW", "倉庫留空則停止同步。"}} {
			t.Run(p.name+"/"+l.tag, func(t *testing.T) {
				opts := withSystemLanguages(freshOptions(t), l.tag)
				opts.Group = NewGroup()
				s := newTestState(t, opts)
				s.sync = syncState{kind: syncRepofile, manual: true, etag: "test-tag", last: time.Unix(1600000000, 0), repofile: repofileSettings{provider: p.provider, repository: "synthetic/catalog", path: "stored.mottybak"}}
				if !s.saveResult() {
					t.Fatal("seed target save failed")
				}
				opts.WindowID = 2
				other := newTestState(t, opts)
				other.Click(hitSettings)
				open := func() {
					if v == "20" {
						s.Click(p.action)
					} else {
						s.Click(tree.ID(backupUiHits, "edit-active-server"))
					}
					if s.modal != modalForm || s.form.value(2) != "synthetic/catalog" || s.form.value(3) != "stored.mottybak" {
						t.Fatal("existing target editor not opened")
					}
				}
				existing := s.sync.repofile
				open()
				d := modalEventDriverSize(t, s, 1500, 1000)
				before := paint4542(t, d)
				desc := s.form.description
				if desc == "" || !strings.Contains(before, words4542(desc)) {
					t.Fatal("full description not found in painted dialog")
				}
				promises := strings.Contains(before, words4542(l.clause))
				s.form.set(2, "")
				s.form.set(3, "draft.mottybak")
				clickPaintedHit(t, d, hitFormSubmit)
				after := paint4542(t, d)
				stopped := !s.sync.configured() && s.modal == modalNone
				if v == "20" && !stopped {
					t.Fatal("unexpected legacy blank-submit result")
				}
				if v == "21" {
					if s.modal != modalForm || s.form.dialogError != s.messages.Tools.RepofileErrFields || !strings.Contains(after, words4542(s.messages.Tools.RepofileErrFields)) || s.form.value(2) != "" || s.form.value(3) != "draft.mottybak" || !reflect.DeepEqual(s.sync.repofile, existing) || s.sync.etag != "test-tag" || !s.sync.last.Equal(time.Unix(1600000000, 0)) || !s.sync.manual {
						t.Fatal("new validation/target/draft guard failed")
					}
					persisted, _, err := loadState(s.options.StatePath)
					if err != nil || persisted.Sync == nil || persisted.Sync.Repofile == nil || persisted.Sync.Repofile.Repository != existing.repository || persisted.Sync.Repofile.Path != existing.path {
						t.Fatal("persisted target changed")
					}
					lang := other.messages.SettingsLanguageEnglish
					if l.tag == "en" {
						lang = other.messages.SettingsLanguageChinese
					}
					prev := s.language
					clickSettingsChoice(t, other, lang)
					sw := paint4542(t, d)
					if s.language == prev || s.modal != modalForm || s.form.value(2) != "" || s.form.value(3) != "draft.mottybak" || s.sync.repofile != existing {
						t.Fatal("open locale switch changed target/draft")
					}
					oldDesc := strings.Contains(sw, words4542(desc))
					oldErr := strings.Contains(sw, words4542(s.form.dialogError))
					t.Logf("open-switch oldDescriptionPainted=%t existingErrorPainted=%t draftPreserved=true", oldDesc, oldErr)
					clickPaintedHit(t, d, hitFormCancel)
					if s.modal != modalNone || s.sync.repofile != existing {
						t.Fatal("cancel changed target")
					}
					open()
					if s.form.value(3) != existing.path {
						t.Fatal("reopen retained cancelled draft")
					}
					s.Click(hitFormCancel)
				}
				if deny.calls.Load() != 0 {
					t.Fatal("unexpected HTTP attempt")
				}
				t.Logf("observed tag=. %s provider=%s locale=%s blankStopsCopy=%t blankStopped=%t httpAttempts=0", v, p.name, l.tag, promises, stopped)
				if promises != stopped {
					t.Error(fmt.Sprintf("copy mismatch: blankStopsCopy=%t actualStop=%t", promises, stopped))
				}
			})
		}
	}
}

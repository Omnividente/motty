//go:build !js

package sessionlog

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

// A literal, case-insensitive substring is the parity oracle, not an
// assumption about a specific implementation or SQL function.
func TestReviewSessionLogSearchParity(t *testing.T) {
	store, _ := openTestStore(t)
	at := testBase()
	cases := []struct{ id, host, address, account string }{
		{"A", `Сервер-Ёж_100%\Тест`, "one.invalid", "unit-a"},
		{"B", "Сервер-2", "Узел-Резерв.invalid", "unit-b"},
		{"C", "Server-Test", "three.invalid", "Аккаунт"},
		{"D", "other", "four.invalid", "unit-d"},
	}
	for i, c := range cases {
		rec := sampleRecord(c.id, at.Add(time.Duration(i)*time.Second))
		rec.Host, rec.Address, rec.Account = c.host, c.address, c.account
		startRecord(t, store, rec)
	}
	scenarios := []struct {
		name, query string
		ids         []string
	}{
		{"host-exact", "Сервер", []string{"B", "A"}},
		{"host-lower", "сервер", []string{"B", "A"}},
		{"host-mixed", "сЕрВеР", []string{"B", "A"}},
		{"yo-exact", "Ёж", []string{"A"}}, {"yo-lower", "ёж", []string{"A"}},
		{"yo-not-e", "еж", nil}, {"address-exact", "Узел", []string{"B"}}, {"address-lower", "узел", []string{"B"}},
		{"account-exact", "Аккаунт", []string{"C"}}, {"account-upper", "АККАУНТ", []string{"C"}},
		{"ascii-exact", "Server", []string{"C"}}, {"ascii-lower", "server", []string{"C"}}, {"ascii-upper", "SERVER", []string{"C"}},
		{"literal-percent", "%", []string{"A"}}, {"literal-underscore", "_", []string{"A"}}, {"literal-backslash", `\`, []string{"A"}},
		{"no-match", "absent", nil},
	}
	for _, c := range scenarios {
		t.Run(c.name, func(t *testing.T) {
			q := Query{Search: c.query, Limit: 1}
			var got []string
			first := mustList(t, store, q)
			page := first
			for {
				for _, r := range page.Records {
					got = append(got, r.ID)
				}
				if !page.More {
					break
				}
				if len(got) > len(cases) {
					t.Fatal("cursor did not progress")
				}
				q.Cursor = page.Next
				page = mustList(t, store, q)
				if page.Total != first.Total || page.Matched != first.Matched {
					t.Fatal("counts changed across pages")
				}
			}
			q.Cursor = Cursor{}
			before, e := store.Reconcile(q, []string{"A", "B", "C", "D"})
			if e != nil {
				t.Fatal(e)
			}
			if e = store.SetFavorite("A", true); e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() {
				if e := store.SetFavorite("A", false); e != nil {
					t.Error(e)
				}
			})
			after, e := store.Reconcile(q, []string{"A", "B", "C", "D"})
			if e != nil {
				t.Fatal(e)
			}
			end := mustList(t, store, q)
			check := before.Matched == first.Matched && after.Matched == end.Matched && end.Matched == first.Matched && end.Total == 4 && before.Total == 4 && after.Total == 4 && !before.States["A"] && after.States["A"]
			fav := true
			q.Favorite = &fav
			favPage := mustList(t, store, q)
			f, e := store.Reconcile(q, []string{"A"})
			if e != nil {
				t.Fatal(e)
			}
			wantFav := int64(0)
			if slices.Contains(got, "A") {
				wantFav = 1
			}
			check = check && favPage.Matched == wantFav && f.Matched == wantFav && f.States["A"]
			t.Logf("case=%s rows=%v expected=%v list=%d reconcile=%d pageGuard=%t favoriteGuard=%t", c.name, got, c.ids, first.Matched, after.Matched, first.Matched == int64(len(got)), check)
			if !slices.Equal(got, c.ids) || !check || first.Matched != int64(len(got)) || first.Total != 4 {
				t.Errorf("parity/guards: actual=%s", fmt.Sprint(got))
			}
		})
	}
}

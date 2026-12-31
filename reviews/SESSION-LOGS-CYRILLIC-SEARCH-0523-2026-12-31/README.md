# Session Logs: Cyrillic case in literal substring search

**Scope: independent evidence and a product decision, not a production patch.**

In the Session Logs journal, a Cyrillic term must retain the stored capitalization in the cases tested. The same search finds a Latin name regardless of ASCII letter case. On an isolated database, `Сервер` matched both synthetic hosts; `сервер` and `сЕрВеР` matched neither. `Ёж` matched one, `ёж` matched none. These are stored lifecycle records, not terminal output or AI conversations. The stored labels were not changed by search.

## Revisions and source

| Subject | Exact revision | What was exercised |
|---|---|---|
| [Motty v0.5.23](https://github.com/t8y2/motty/tree/b49e1b1db90bb573614ca6dccaee7870c675b7a5) | `b49e1b1db90bb573614ca6dccaee7870c675b7a5` | Native SQLite store; Russian desktop UI source fixture |
| [Observed official main](https://github.com/t8y2/motty/tree/3a7fe80a197127fbc467f5ed6d461655493014ec) | `3a7fe80a197127fbc467f5ed6d461655493014ec` | Native SQLite store, not a second UI run |
| [Viva pinned by the release](https://github.com/vivaui/viva/tree/17f0f53ab392ad91c7a7043bb2585eea51f290d0) | `17f0f53ab392ad91c7a7043bb2585eea51f290d0` | Headless rendering with the release source, not a packaged executable |

Both Motty revisions have the same `internal/sessionlog` tree (`d2a5af1a92978dc5bb79fe14d39d86a9df6191ca`), search input (`06330b5f`) and journal paint code (`5c5c68e4`). The [search field](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/workbench/session_logs_input.go#L29-L63) trims text and forwards it. [The store](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/sessionlog/store_sqlite.go#L554-L598) uses the same escaped LIKE filter for the record list and for count reconciliation. [Query's documented contract](https://github.com/t8y2/motty/blob/b49e1b1db90bb573614ca6dccaee7870c675b7a5/internal/sessionlog/model.go#L201-L207) promises literal substring matches, not a particular case policy.

## Store results

For each revision, 12 of 17 literal case-parity scenarios passed. The same **five** did not: lowercase and mixed-case Cyrillic host, lowercase ё, lowercase Cyrillic address, uppercase Cyrillic account. The same-case forms passed. So did all three ASCII forms, literal percent, underscore and backslash, no-match, and a negative control distinguishing е from ё. The oracle intentionally asks for the same simple case behavior as the Latin control, not transliteration or accent stripping.

All 17 scenarios agreed between the list and its reconciled counts on each revision: four total records throughout, and the same match count before and after toggling the favorite on record A. The favorites-only count agreed with the observed search result. Small pages (limit one) continued without losing or duplicating the two same-case matches; the other cases had at most one result. These are real store methods on disposable SQLite files, not direct SQL or an assertion about large database performance. Six focused stock tests passed on each revision: literal LIKE escaping, filters, keyset paging, sorting/counts, duration sorting and outcome filtering.

[DeanCen's favorite fix](https://github.com/t8y2/motty/commit/f9f39bd7c0f140693219f9838331e7a32f6162a3) moved the pre-existing predicate into a shared helper; it did **not** introduce this difference. The [AI conversation-history report](https://github.com/t8y2/motty/issues/4434) concerns a different UI and a live-versus-saved mismatch. Neither should be reopened for these results.

## What the Russian interface actually displayed

On the exact release source at 1400 × 900, click the journal's search field and type a term. Each of four independent runs started from the same two synthetic rows, `Сервер-Ёж` and `Server-Test`. The table reloaded through the normal search-input, wake and database paths. Two searches returned and painted their row: `Сервер` and `server`. With `сервер` or `ёж`, the result count was zero out of two, neither target row was painted, and the localized no-matches heading appeared. The second value is not a request to match е to ё: it is the lower-case form of the same stored Ё. This fixture uses real headless pointer/text events and inspects rendered texts as well as result state; it did not test a physical keyboard or installed package. The parity witness exited 1 solely in the two lower-case Cyrillic scenarios.

## Decision and limits

Please decide whether the journal should apply the same literal, case-insensitive substring policy to Cyrillic as it does to ASCII. If so, preserve filtering before pagination and identical predicate semantics for the count, rows and favorite reconciliation. Respect literal punctuation; do not normalize or replace stored host, account or address values. The neighboring AI store uses its own SQLite driver and a Unicode lowercase matcher. A journal implementation would need its own scoping and performance checks across the three fields (including large favorite histories); that existing solution was not benchmarked or ported here. No schema change, production patch, UI catalog edit or duplicate PR is proposed.

## Reproduce

Use the project's Go 1.26.12 environment. The two test files are additive. Copy `tests/sessionlog/review_search_test.go` to `internal/sessionlog/` in each named checkout. Copy `tests/workbench/review_search_ui_test.go` to `internal/workbench/` in the tag checkout and use the exact sibling Viva checkout above. Use a disposable workspace; no real user profile, connection or history is needed.

```sh
go test -count=1 -p=1 -vet=off -v -run '^TestReviewSessionLogSearchParity$' ./internal/sessionlog
go test -count=1 -p=1 -vet=off -v -run '^TestReviewSessionLogSearchPaint$' ./internal/workbench
go test -count=1 -p=1 -vet=off -v -run '^Test(SearchEscapesLikeWildcards|ListFilters|KeysetPaginationIsStable|ListSortAndCountsAcrossPages|DurationSortPutsOngoingLast|OutcomeFilterMatchesTerminalClasses)$' ./internal/sessionlog
```

The two witnesses intentionally fail on case-parity misses; the stock command should succeed. Evidence files are ordered excerpts, not entire logs. No installation, physical keyboard, Windows/macOS binary, web relay, data migration, remote service or benchmark was tested.

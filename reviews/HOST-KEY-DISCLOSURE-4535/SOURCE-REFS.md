# Exact evidence sources

Fresh source/release checks during the observation and again at 16:56 UTC on 2026-12-29:
- Motty main: `d14124dae664b856973c4998735046a2112d280b`, tree `d72ca9c4d8d1cbcf5b135b996e00767320284a3c` (canonical Git tree reconstructed before the fixture was added; same tree in GitHub Git commits API).
- [Motty v0.5.18](https://github.com/t8y2/motty/releases/tag/v0.5.18), release 502108409, published 09:06:04 UTC, commit `52a41fee7e7e38c5d86b5f069a390d030f51e960`; do not equate this tag with the newer tested main.
- Main [tests.yml](https://github.com/t8y2/motty/blob/d14124dae664b856973c4998735046a2112d280b/.github/workflows/tests.yml#L32-L36) pins Viva `04631c190a86e8053b38ee523741f29073ae2edc`, tree `bbd8e97d2f6844797991a2712615af4a8358041e` (independently reconstructed before adding the fixture).
- Maintainer statement: https://github.com/t8y2/motty/issues/4535#issuecomment-8191797869. The documented intention is automatic first-seen acceptance/saving disclosure on the page plus separate connection log record. Fix source: https://github.com/t8y2/motty/commit/d14124dae664b856973c4998735046a2112d280b.
- [Status producer](https://github.com/t8y2/motty/blob/d14124dae664b856973c4998735046a2112d280b/internal/sshconn/hostkey.go#L100-L146): known path advances authentication without the new-key info; pre-existing successful new-key save now reports `AutoTrusted` and `PhaseAuthenticating` together. There is no change to the save/accept predicates in this commit.
- [State adoption](https://github.com/t8y2/motty/blob/d14124dae664b856973c4998735046a2112d280b/internal/workbench/connection.go#L1624-L1656); [backing string](https://github.com/t8y2/motty/blob/d14124dae664b856973c4998735046a2112d280b/internal/workbench/connect_page.go#L321-L347); [current-stage rendering](https://github.com/t8y2/motty/blob/d14124dae664b856973c4998735046a2112d280b/internal/workbench/connect_page.go#L621-L631); [display stage](https://github.com/t8y2/motty/blob/d14124dae664b856973c4998735046a2112d280b/internal/workbench/connect_page.go#L800-L810).
- [Connection event recording](https://github.com/t8y2/motty/blob/d14124dae664b856973c4998735046a2112d280b/internal/workbench/connection_log.go#L55-L76) and [in-memory serialization](https://github.com/t8y2/motty/blob/d14124dae664b856973c4998735046a2112d280b/internal/workbench/connection_log.go#L121-L164); the renderer does not gain a verification of the open log or an exported file from these tests.
- [Stock tests](https://github.com/t8y2/motty/blob/d14124dae664b856973c4998735046a2112d280b/internal/workbench/connect_page_test.go#L142-L219), [synthetic world & test fingerprint](https://github.com/t8y2/motty/blob/d14124dae664b856973c4998735046a2112d280b/internal/workbench/connection_test.go#L473-L549).

`GIT-BLOBS` contains canonical Git blob object IDs from the verified source trees for the relevant originals, not the additional fixture. Representative exact line-numbered excerpts (not modified code; original public line numbering supplied) are in `source/SOURCE-EXCERPTS.txt`. The two projects use Apache-2.0; their exact LICENSE, NOTICE and THIRD_PARTY_NOTICES.md from the pinned trees are included under source/licenses/. Source archives and full original source are not re-distributed. The scope is Motty; Viva supplies the pinned headless renderer.

## Duplicate check
Public GitHub issue/PR search rerun 16:56–16:57 UTC, in both t8y2/motty and Omnividente/motty, using the following repository-qualified queries:

| Query suffix | t8y2/motty number(s) | Omnividente/motty |
|---|---|---|
| "host key" "Russian" | #3610, #4222, #4255, #4292 | 0 |
| "fingerprint" "truncation" | #4222 | 0 |
| "ConnDetailAutoTrustedFmt" | 0 | 0 |
| "auto-trusted" | #4125 | 0 |
| "host key" "connection page" | 0 in public search; independent issue connector returned unrelated #2782, #4286; PR connector returned 0 | 0 |

None identifies the demonstrated visibility observation. #4535 is the already-known original report and maintainer fix, linked above. Search indexing and terminology constrain the duplicate check; this is not a guarantee of absence of unindexed work.

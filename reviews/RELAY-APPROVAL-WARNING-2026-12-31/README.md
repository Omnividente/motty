# Imported relay approval warning: full readable note and reachable controls

**Status: independently reviewed local display-only candidate; awaiting OMP adaptation/acceptance.** No upstream PR, release, packaging, enforcement or physical accessibility claim.

## Exact provenance and problem

Motty v0.5.22 `c53a6533942c79c315666c3240cc8d0bc7b90008`, release-declared Viva `b9897f56cc978cccd3cbf30d0833fa36a4d8fc3f`, Go `go1.26.12 linux/amd64`. Source `internal/workbench/proxy_paint.go:494–501,567–570,603–607` fixes the dialog width at 500, declares the localized `ProxyRelayUnconfirmedNote` paragraph with a two-line cap, then budgets a fixed 44 pixels for it. In this exact release, Viva `base/elements.go:91–95` delegates the cap to paragraph wrapping. `internal/i18n/russian.go:5585` contains the complete 148-character warning, whose second sentence tells the user to review and save the route to approve it. The official main revision `5b7db07cbc7aa8a6279b1f8c0f218a8ca9258ad1`, checked at about 11:27 UTC on 2026-12-31, returns the same exact `proxy_paint.go` source blob `7c481235c5d53ea6df4cb41f7bd3e13902d1f6fc` (source parity only; no main runtime test).

The exact tagged-source, painted headless comparison confirms English full at both 1400×900/14 and 820×580/18 but Russian truncated in both: normal ends `Проверьте и сохраните маршрут дл…`, narrow ends `хосте. Пр…`; in the latter the review/save instruction is almost entirely missing. Both emitted lines fit entirely within the viewport and are not clipped. In the inspected headless UI, hover and nine distinct focus targets per case do not expose the full warning, and no full note occurs in inspected hit fields. These are bounded UI snapshot/focus/hover observations, not a platform screen reader test. The painted truncation matches the source two-line limit, not a viewport clip. No statement about actual relay execution, approval enforcement or security bypass is made.

## Candidate scope

`candidate.patch` changes only `internal/workbench/proxy_paint.go` (+51/−15). Measure the complete warning at the dialog body's actual width, remove the two-line cap, budget its line height dynamically, and place the warning in a readable area beside the footer. For the pending-warning editor only, the existing scroll component lets the form fields scroll if needed. Where the body is too short to reserve a field row and note, scroll the whole body rather than the footer. The regular nonpending declaration uses the same fill geometry, and all footer actions/callbacks, route editor data, approval/submit logic and command handling are unchanged. No translation or security behavior is changed. The exceptionally short fallback branch is source-inspected; the tested short viewport was 820×420 at font 18; smaller dimensions, platform screen readers and physical desktop are not claimed.

## Reproduction and before/after actual paint

`zz_review_relay_warning_test.go` presents **only** the synthetic editor flag combination for a pending approval warning; no route exists, no workbook or catalog is imported, no route is saved/approved, the command field is empty and no command, service, network host or connection is exercised. Two synthetic `.invalid` endpoints are seeded into an isolated test profile. The test verifies actual warning-color labels in the headless driver snapshot; both emitted lines fit completely within the viewport and are not clipped. It hovers the displayed lines and existing help control, checks the inspected hit Label/Value/Hint/Description fields and walks a bounded actual Tab focus cycle without executing controls. The ordinary Cancel path is invoked directly; no changed host or route state, no chooser or fake dial is permitted.

| Exact source pass | EN full note (both sizes) | RU full note (both sizes) | Guarded original paint cases |
| --- | ---: | ---: | ---: |
| v0.5.22 | 2/2 | 0/2 | 4/4 |
| Local candidate | 2/2 | 2/2 | 4/4 |

Before: Russian two-line note truncates the final approval instruction; after: three fully visible, unclipped lines in both sizes. At 820×580/18, the entire final line now reads `Проверьте и сохраните маршрут для подтверждения.` The same regression fixture is used before and after. Actual exit1 before (two RU failures), exit0 after.

## Additional candidate-only reachability

`zz_review_relay_reachability_test.go` uses the same guarded artificial pending editor across six EN/RU cases at 1400×900/14, 820×580/18, 820×420/18. All six retain the **full visible warning** initially and after an actual scroll; Save and Cancel are fully painted and reachable, Tab reaches the relay field and both footer controls. In both 820×420/18 cases the relay field is not visible initially but becomes visible after an actual wheel scroll, with the warning still present. Only the verified focused Cancel button is activated by keyboard (Enter) to close the editor. Six of six cases pass; zero route commits, fake dials, save/pick callbacks or executed commands. Save is not activated. Additional reachability was tested on the candidate only, not presented as a paired baseline result. No native desktop, real target or actual approval path was exercised.

## Test and evidence files

Place both `.go` test files in `internal/workbench/` of the exact source checkout. The release Viva revision must be the sibling checkout used by the local Go replacement. Use the same `zz_review_relay_warning_test.go` before and after; on baseline this test deliberately fails in two Russian cases. On the candidate, run both fixtures together.

```sh
export GOMAXPROCS=2 GOGC=25 GOPROXY=off GOTOOLCHAIN=local
go test -p=1 -vet=off -run '^TestReviewRelayApprovalWarningPaint$' -count=1 -v ./internal/workbench
git apply --check /path/to/candidate.patch
git apply /path/to/candidate.patch
go test -p=1 -vet=off -run '^(TestReviewRelayApprovalWarningPaint|TestReviewRelayWarningReachability)$' -count=1 -v ./internal/workbench
```

The first command matches the original source-only paint regression; the latter also includes the six additional candidate-only reachability cases. Do not execute real imports, route saves, commands, credentials or connections. `paint-matrix.tsv` is strictly derived from four paired cases; `reachability-candidate-only.tsv` separately records six candidate-only cases; selected excerpts retain exact observed line text and bounds with original line numbers, while the actual original transcripts remain private. `provenance.tsv` records original byte counts/SHA-256/exit. `SHA256SUMS` covers the candidate and sanitized artifacts. No upstream change or OMP acceptance is asserted.

Targeted official issues searches at the initial audit for relay warning clipping/Russian/imported warnings had no matches. At ~11:27 UTC targeted open PR searches for `relay approval localization` returned zero; `relay warning` and `relay warning Russian` each returned only #4222 (directory compare/sync dual-pane workspace, unrelated title). Such searches are bounded, not exhaustive.

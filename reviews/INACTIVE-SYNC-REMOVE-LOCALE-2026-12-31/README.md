# Inactive sync server: refresh the already-open removal confirmation

**Status: READY_FOR_OMP, independently reviewed source/headless candidate only.** This is a presentation defect in the Settings → Backup → Sync row for a saved **inactive** server. It is not a restore problem, an active-server transfer, or a claim that data was removed. No upstream PR, acceptance, integration or release is implied. See the [independent review and candidate repetition](INDEPENDENT.md).

## Result

I opened Remove on a synthetic inactive server in window A, then changed the interface language in window B. On the original release source the title and **entire warning** still used the opening language in **24/24** transitions. The warning contains the original target location, the local saved-sign-in and backup-password deletion clause, and the remote backup retention clause. Cancel used the current language in 24/24. The primary caption remained visibly old in 20/24: Simplified and Traditional Chinese both use “移除”, so their four size/direction combinations cannot distinguish the caption languages. Closing via Cancel and opening the same row again gave the current title, warning and both buttons in 24/24.

| Check | Release source | Display-only candidate |
|---|---:|---:|
| Original open: all expected text | 24/24 | 24/24 |
| Same form after switch: current title and full warning | 0/24 | 24/24 |
| Same form after switch: current Remove / current Cancel | 4/24 / 24/24 | 24/24 / 24/24 |
| Open again: all expected text | 24/24 | 24/24 |
| Target unchanged and both inert markers survived after both Cancel clicks | 24/24 | 24/24 |
| Neighbor stock tests | 4/4 (+2 named children) | 4/4 (+2 named children) |

No translation is missing from the catalog. At open, `confirmRemoveSyncTarget` cached three rendered strings. The generic secondary action reads the current catalog at paint time; the already-existing locale-change path refreshes an open form only when it has a label-refresh callback. The candidate binds those three display fields to that callback, using the original captured display location. It does not reopen the form, reselect the target, execute an action, or touch catalogs. The submit callback, target revision check, error handling (including the old captured error catalog), vault changes, remote behavior, danger flag and initial Cancel focus setting are unchanged. Fixing stale errors produced *after submitting* is not part of this test or patch.

## Method and limits

- Exact Motty [v0.5.22 source](https://github.com/t8y2/motty/commit/c53a6533942c79c315666c3240cc8d0bc7b90008), source file blob `7abe990de4815782d86b56df6db82c9e4fb2ef02`; release [Viva b9897f56](https://github.com/vivaui/viva/commit/b9897f56cc978cccd3cbf30d0833fa36a4d8fc3f). Not the separate tests.yml CI pin `a36caca69d63d45e313c151d7f67bde621eabfbf`.
- One isolated temporary profile per transition; two real workbench state windows in a shared preference group; one inactive synthetic WebDAV target with an RFC-reserved `.invalid` location, no active target. Two harmless made-up vault markers stand in for the local sign-in and backup password. Their values and the complete saved target record (including ID, revision and ETag) were compared in both windows throughout.
- All **12 ordered distinct pairs** across en, ru, zh-CN and zh-TW, at both 1400×900/14 and 820×580/18. These are two test configurations, not the whole range of font sizes/screens. The second window changes language with the stock painted Settings choice event. The first uses headless pointer clicks on the **painted row** and then **Cancel only**, once before and once after reopening. The form serial must not change during the language switch.
- The oracle checks only in-bounds dialog-layer paint, excluding tooltip text and clipped fragments. Title, complete warning for the original location (allowing actual wrap boundaries), and the action captions must be visible. The same form must persist. The original source fails only the switched-locale comparison; the test does not stop at that expected failure, so the real Cancel, reopen and guard checks still run.
- Throughout the fixture: no active sync or sync work, zero intercepted default-transport HTTP requests, zero fake SSH connections and zero invocations of the three instrumented file-chooser callbacks. Synthetic inactive configuration only, no service identity or live connection. No claim about every possible OS API or device. There were **no destructive submits**, remote requests to a live provider, package installs or physical desktop checks. Remote retention is the wording that was painted, not a live-service behavior tested here.
- Neighbor tests cover cloud action layout; language propagation to existing and new windows; modal focus/Cancel; and the HTTP consent form (GitLab and Gitea child tests, draft checkbox and Cancel only). These stock tests are not evidence of provider connectivity. The full stock suite was not run.

## Reproduce

Use the exact sibling Motty and Viva checkouts above and Go 1.26.12. Copy `zz_review_inactive_remove_test.go` to `motty/internal/workbench/` in a scratch clone. From the Motty root run:

~~~sh
go test -p=1 -vet=off -count=1 -v -run '^(TestReviewInactiveRemoveLocale|TestLanguageSwitchPropagatesToOpenAndNewWindows|TestSyncActionsStayReadableAcrossLocalesAndNarrowWidths|TestFormOverDetailsTrapsFocusInItsOwnScope|TestRepositorySyncFormOffersHTTPConsent)$' ./internal/workbench
~~~

First run on the unmodified tag (expected exit 1), then apply `candidate.patch` to scratch source with `git apply` and repeat unchanged (expected exit 0). Preserve the fork's normal division of responsibilities; do not treat this packet as an instruction to merge.

`matrix.tsv` has 24 matched before/after rows. TWRC = matching current title, complete warning, Remove and Cancel, one bit per field (1 = current). “Old trio” requires equality with all three preceding-language title/warning/Remove strings, not necessarily that each one differs from the current catalog. `stock.tsv` lists individual neighboring results. `*-excerpt.txt` are strict, ordered selections of actual output lines; `provenance.tsv` identifies the retained raw outputs by SHA-256, byte count and exit code. No raw profiles, screenshots or complete journals are distributed.

Motty source excerpts in the candidate are from the [upstream source](https://github.com/t8y2/motty/blob/c53a6533942c79c315666c3240cc8d0bc7b90008/internal/workbench/sync_targets.go) (Motty contributors; see [LICENSE](https://github.com/t8y2/motty/blob/c53a6533942c79c315666c3240cc8d0bc7b90008/LICENSE) and [NOTICE](https://github.com/t8y2/motty/blob/c53a6533942c79c315666c3240cc8d0bc7b90008/NOTICE)).

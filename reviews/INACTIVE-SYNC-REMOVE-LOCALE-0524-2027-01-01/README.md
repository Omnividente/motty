# Inactive sync server: rebase the display-only language fix for v0.5.24

The [v0.5.22 candidate and independent review](https://github.com/Omnividente/motty/tree/9d894b6f09ac615378d452cc2e14746cf198725e/reviews/INACTIVE-SYNC-REMOVE-LOCALE-2026-12-31) are unchanged historical evidence. That patch no longer passes `git apply --check` on [v0.5.24](https://github.com/t8y2/motty/releases/tag/v0.5.24). Do not apply it with fuzz: the release adds a fresh-store check at the start of the destructive action. This replacement patch targets the exact new source; it does not revert or move that check.

**Status: READY_FOR_OMP.** Source/headless candidate, not an installed-package test or an upstream integration. No action was confirmed.

## What appears in the form

Open the Remove confirmation from the row for a saved **inactive** sync server in one window and change the interface language in another. Across 12 directed locale changes (English, Russian, Simplified Chinese and Traditional Chinese) at two sizes/fonts, the original tag kept the opening-language title and full warning in 24/24 cases while Cancel immediately followed the current language. The warning names the selected location, describes removal of local sign-in and backup password, and says the remote backup stays. The Remove caption stayed visibly old in 20/24 cases; the other four Chinese-direction/size cases share the primary caption “移除”. This is a stale display, not a missing catalog entry or a demonstrated data-loss bug.

| Observation | v0.5.24 | v0.5.24 + candidate |
|---|---:|---:|
| Initial open: title, full warning, Remove and Cancel current | 24/24 | 24/24 |
| Same form after a locale switch: title and full warning current | 0/24 | 24/24 |
| Same form: current Remove / current Cancel | 4/24 / 24/24 | 24/24 / 24/24 |
| Cancel and reopen: all four current | 24/24 | 24/24 |
| Original target and both inert vault markers retained through both Cancels | 24/24 | 24/24 |
| Four neighboring stock tests (plus both named children) | pass | pass |

The original language assertion failed once per switched form. It was nonfatal so that real Cancel clicks, the reopened form and target guards were exercised on both builds. Same form serial before/after language switch, current whole warning for the original location from unclipped in-bounds dialog-layer paint; no tooltip-only substitute. Through all 48 cases: 96 Cancel clicks, zero calls through the instrumented HTTP transport, zero fake SSH dials and zero calls to the three instrumented file-chooser callbacks. Original fixture compares both windows' saved inactive-target fields including ID, revision and ETag, with initially empty last-sync time, and two harmless marker values. It does not exercise actual submission, real servers, remote retention, deletion, a live transfer or every possible I/O endpoint.

## What changed in the code

- Exact [Motty release source](https://github.com/t8y2/motty/blob/eb0f2c2e6646eaa3188e3a43a61d561ee0b74ef9/internal/workbench/sync_targets.go#L455) and declared [Viva dependency](https://github.com/vivaui/viva/commit/72b651cce754c19fa4b7e62de4743ed5e58e10f0), not the separate CI Viva `6a61d4d49743e54c1fdb3661f8f0f4f40a85cdf7`.
- One file, +10/−3, no catalog or storage changes. Before blob `4f204823ed9c71a6db2db9f4dcf821b57daa5404`, after `11c6921b02e354db1d5990a26fb93f9587041f55`. The open form reads three label strings through its existing locale-refresh hook; the location is captured from the same target once at open. Danger flag and initial Cancel focus unchanged.
- The `run:` callback, including its closing comma and indentation (780 bytes, SHA-256 `0455ecced83fa3937f2f1501547323d80383e93eca904e78f45e96dae3e8b1cf`), is byte-identical. The release's `refreshSyncScopeFromStore` still precedes ID/revision lookup, and the original error paths and commit are untouched. This is a **source comparison**, not a runtime test of submission, error handling, deletion or provider behavior. The error catalog captured at open is not changed by this patch.

## Reproduce

Use Go 1.26.12. Check out the exact Motty and release Viva revisions linked above as sibling directories (Motty uses its own `../viva` replacement). In a temporary checkout copy `zz_review_inactive_remove_test.go` to `internal/workbench/` and run the following from the Motty root. The fixture is byte-identical to the public v0.5.22 fixture; only the product source under test and the patch context changed.

~~~sh
go test -p=1 -vet=off -count=1 -v -run '^(TestReviewInactiveRemoveLocale|TestLanguageSwitchPropagatesToOpenAndNewWindows|TestSyncActionsStayReadableAcrossLocalesAndNarrowWidths|TestFormOverDetailsTrapsFocusInItsOwnScope|TestRepositorySyncFormOffersHTTPConsent)$' ./internal/workbench
~~~

First use the unmodified tag (expected exit 1), then apply `candidate.patch` with `git apply --check --whitespace=error-all` followed by `git apply --whitespace=error-all` and rerun (expected exit 0). `matrix.tsv` contains 24 paired observations from the fresh runs; TWRC bits = current title, whole warning, Remove, Cancel; “old trio” compares title, warning and primary caption to the previous language. The two configurations are 1400×900/14 and 820×580/18, not a range of all desktop sizes. `stock.tsv` lists individual stock test outcomes. Excerpts are strict ordered selections of actual output lines; `provenance.tsv` gives the original byte counts, SHA-256 and exits. Full journals and profiles are not included. No packaged binary, physical display or complete stock suite was tested. The licensed source is from Motty contributors; see LICENSE and NOTICE.

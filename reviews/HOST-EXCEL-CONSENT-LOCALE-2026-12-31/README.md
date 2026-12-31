# Excel host-catalog consent and pending preview: refresh labels in open forms

**Status: independently reviewed local candidate; awaiting OMP adaptation/acceptance.** No upstream PR, release, or package/physical-desktop test is asserted.

## Problem

An already-open Excel host export dialog and Excel import-password preview cache four strings from the old UI language in `formDialog`. Changing the interface language in another window updates Cancel immediately but leaves the title, primary action, choice and full detail in the old language. The export choice is the optional saved-password inclusion checkbox; its plain-text-file warning is rendered by hovering the adjacent help icon, not as a body paragraph. The import preview choice is “connections only”; its full detail includes the count and explains existing passwords are not overwritten. Closing and reopening both forms yields current-language strings.

The defect affects presentation. The fixture never commits an import, saves a file, exports a workbook, submits an action, opens a chooser or connects to a host. It checks selection/count invariants and Cancel only; no claim is made about password handling/enforcement or a security vulnerability. The source constructions also exist in the previous stable source, so this is not described as newly introduced in v0.5.22.

## Exact provenance

- Motty v0.5.22 annotated tag `98a51600422d9e4a08390d21ebff10d488616611` → commit `c53a6533942c79c315666c3240cc8d0bc7b90008`.
- Release-declared framework Viva `b9897f56cc978cccd3cbf30d0833fa36a4d8fc3f`, checked out as the sibling replacement. Not the CI-only pin `a36caca69d63d45e313c151d7f67bde621eabfbf`.
- Previous stable v0.5.21 source `e99aa746ca6e576271f5e06d5bcd3fd46bd1d5e8` already had the same cached label constructions (source inspection only).
- Go `go1.26.12 linux/amd64`, `GOMAXPROCS=2 GOGC=25 GOPROXY=off GOTOOLCHAIN=local`, `-p=1 -vet=off -count=1 -v`.
- Official main `5b7db07cbc7aa8a6279b1f8c0f218a8ca9258ad1` consulted 2026-12-31 11:11–11:13 UTC. The connector returned the exact same three source blob IDs as v0.5.22: `host_catalog_excel.go` `05f300e6568d89712621ba4ce50efcf905fa2fb5`, `form_dialog.go` `60537401f30ed3733631e6b20d30ff8cf5754989`, `settings.go` `8e1131b4c77f8514a0e072e2857e9dc711ea4eea`. Main source parity, not a main runtime test.

## Source and narrow candidate

At v0.5.22, `internal/workbench/host_catalog_excel.go:138–160,426–442` construct the two forms from a snapshot of `state.messages`. `internal/workbench/form_dialog.go:375–405,422–430` paints cached fields but reads live Cancel; `internal/workbench/settings.go:806–808` already refreshes a live form when `refreshLabels` is supplied. `candidate.patch` changes only the two form constructions: +16/−11 in `internal/workbench/host_catalog_excel.go`. It calls the existing refresh hook once for initial labels and again through the established locale-change route; the preview closure retains only the original integer count. Existing submit, alternate, Cancel and file operations are unchanged, as are translations, form state and credential logic. No new behavior on export/import is introduced.

## Reproduction and bounded test

`zz_review_excel_locale_test.go` belongs in `internal/workbench/` of the exact source checkout. It opens export via its ordinary action and reaches import preview by parsing **two artificial in-memory workbook rows**, with `.invalid` endpoints and inert marker strings; it verifies the parser selected the pending preview branch before invoking it. No actual file or catalog import/export occurs. Another window changes the interface language using an actual painted settings-choice event, then the open form is explicitly repainted. At each opening, switch and reopening it checks actual visible title, action, checkbox/alternate and complete note, as well as Cancel. The warning on export is checked by real hover/tooltip paint; the preview detail is checked by matching visible complete text across line wrapping. Checkbox is selected through an actual painted click before switch; the existing selection, stage and pending data (including count and artificial marker values) remain unchanged. Two actual Cancel clicks per case close the form, discard preview and reopen cleanly. The fixture checks no save/pick callback, no fake connection, no changed hosts, selection, counters or form reopening on language change.

The matrix covers 2 dialog types × 2 viewport/font sizes (1400×900/14 and 820×580/18) × 12 ordered pairs among EN, RU, simplified Chinese and traditional Chinese = 48 cases. This is a deterministic headless source test; not an installed binary, live desktop, native dialog, real vault/host, release-package or cross-platform smoke.

The commands must be run sequentially from the exact clean source checkout with the test installed and sibling Viva release revision above:

```sh
export GOMAXPROCS=2 GOGC=25 GOPROXY=off GOTOOLCHAIN=local
go test -p=1 -vet=off -run '^TestReviewExcelLocale$/(export|preview)/820x580-px18/en-to-ru$' -count=1 -v ./internal/workbench
go test -p=1 -vet=off -run '^TestReviewExcelLocale$' -count=1 -v ./internal/workbench
go test -p=1 -vet=off -run '^(TestRussianHostSheetHeadersAcrossLanguages|TestHostCatalogExcelRejectsInvalidEncoding|TestConsentHelpIconShowsDescriptionOnHover|TestLanguageSwitchPropagatesToOpenAndNewWindows)$' -count=1 -v ./internal/workbench
git apply --check /path/to/candidate.patch
git apply /path/to/candidate.patch
go test -p=1 -vet=off -run '^(TestReviewExcelLocale|TestRussianHostSheetHeadersAcrossLanguages|TestHostCatalogExcelRejectsInvalidEncoding|TestConsentHelpIconShowsDescriptionOnHover|TestLanguageSwitchPropagatesToOpenAndNewWindows)$' -count=1 -v ./internal/workbench
```

The second and fourth commands deliberately compare the same unchanged regression fixture. Only the isolated source checkout is changed; never apply to a shared branch or run with actual credentials.

## Duplicate check

Targeted official issues searches for `Excel locale` and `Excel language` returned no matching issues at the initial audit. Targeted open PR searches for `Excel locale`, `Excel language`, `Excel localization` returned zero each on 2026-12-31 around 11:13 UTC (all `incomplete_results=false`). The broader `"host catalog" "language"` open PR search returned two unrelated titles (#4601 sudo saved-password picker, #4194 built-in local network/port scanner). These are targeted checks, not an exhaustive proof of uniqueness.

## Results and retained evidence

The selected transcript excerpts contain only a strict subset of the original lines from narrow EN↔RU transitions, with original line numbers. `matrix.tsv` is a validated derived table of the complete paired 48-case matrix; `stock.tsv` records the four safe existing neighboring tests separately. `provenance.tsv` records retained private original byte counts, SHA-256 and actual exit codes; the raw originals are not included. `SHA256SUMS` covers the published-ready artifact bytes. No personal data, real secrets, raw journals or private embargoed materials are included.

| Exact source pass | Synthetic case transitions | Valid fresh open + reopen | Cancel guards | Existing neighboring tests |
| --- | ---: | ---: | ---: | ---: |
| Stable v0.5.22 | 0/48 current; 48/48 all four cached fields exactly previous language | 96/96 | 96/96 | 4/4 |
| Local candidate | 48/48 current; 0/48 prior-language sets | 96/96 | 96/96 | 4/4 |

Both before and after, Cancel is current-language in 48/48 switches; checkbox is preserved selected in 24/24 export switches, and the full two-password preview is unchanged in 24/24 preview switches. All 48 guarded cases in each run completed both Cancel clicks with zero chooser callbacks or fake dials and unchanged saved host selection/data. The baseline regression fails intentionally with exit 1; the candidate combined test exits 0. No claim beyond those controlled source-test results.

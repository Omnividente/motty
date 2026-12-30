# Reproduce: connected-only saved-host list

These are focused **native Go headless source tests**, not a recording from an installed application or a live SSH service. Use two fresh working directories, or two clean worktrees, for the baseline and candidate. In both, use the same Go version, exact Motty commit, exact adjacent Viva checkout, and the same two fixture files. The Go module uses `../viva`. Avoid running this against a personal profile. Tests use temporary profiles and Motty's in-memory Dial implementation. Addresses are reserved for documentation. No external host, credentials, SSH server, account, clipboard or saved user configuration are needed.

1. With Go 1.26.12 and ordinary dependencies available, check out Motty commit `e5a3dad52d5a0d168521fb7ed84f106cca46dbe4` (official v0.5.20) and, adjacent to the Motty directory, Viva commit `e2e94d9d262bd86fa47538114ba7587b7c9a2891` (the dependency recorded for the published release).
2. In each Motty worktree, copy the two Go files from `tests/` into `internal/workbench/` with the same names. Do not apply any production change to the baseline.
3. On the candidate worktree only, run `git apply --check /path/to/changes.patch`, then `git apply /path/to/changes.patch`. No filter or layout code is changed.
4. In each Motty directory, run the focused workbench test command:

   ```sh
   go test -vet=off -p=1 -count=1 -v -run '^(TestReviewSavedHostFilterCopy|TestReviewSavedHostFilterEmptyGeometry|TestHostsPanelConnectedOnly.*|TestRevealHostInHostsPanelClearsConnectedOnly)$' ./internal/workbench
   ```

5. On the candidate, run `go test -p=1 -count=1 -v ./internal/i18n`. The specific changes to the Traditional Chinese catalog are generated from the Simplified Chinese row by the project's `tools/zhtw/gen.py` conversion.

The `ROW` observations distinguish live connections, all session tabs and rows in the saved-host list. `fakeDials` counts only the stock in-memory connection constructor invoked by test setup for synthetic SSH sessions; the filter itself must not create one. `BUTTON` records the rendered tooltip and its control label. `GEOMETRY` measures the painted label, using headless reference metrics, with a 1400 × 900 viewport, at minimum/default panel widths and body text sizes 14 and 18. It is not a platform font, screenshot or screen-reader claim.

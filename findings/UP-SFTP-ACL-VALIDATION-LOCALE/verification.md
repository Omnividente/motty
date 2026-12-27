# ACL validation warning language-change — verification receipt

## Exact source and scope

- Official main [663da642b4916af73882fe17b265f55ad8bbf69a](https://github.com/t8y2/motty/commit/663da642b4916af73882fe17b265f55ad8bbf69a), reconstructed 4,253-file Git tree `839362eafcf3d04543867ef96fe761a87e91f2cf` matching GitHub's exact commit tree. The NFSv4 ACL feature was added post-v0.5.10 in [b37229e2](https://github.com/t8y2/motty/commit/b37229e202a9e419afaf6c97054766fe261af082), associated with closed [#4078](https://github.com/t8y2/motty/issues/4078). Not a defect in v0.5.10, missing Russian text, or a permission bypass.
- Repository-scoped issue and PR searches in both Motty repositories for ACL/NFSv4 language, translation, Russian and BadName found no matching active correction; #4078 is the completed feature. Only three already documented OMP commit comments were present.
- [clickACL lines 46–64](https://github.com/t8y2/motty/blob/663da642b4916af73882fe17b265f55ad8bbf69a/internal/workbench/sftp_acl_ui.go#L46-L64) stores localized `m.BadName`, `m.BadRights` or `m.BadFlags` in the open editor. [declareACL lines 118–188](https://github.com/t8y2/motty/blob/663da642b4916af73882fe17b265f55ad8bbf69a/internal/workbench/sftp_acl_ui.go#L118-L188) builds current-catalog title/footer but paints the old string. [Group settings propagation](https://github.com/t8y2/motty/blob/663da642b4916af73882fe17b265f55ad8bbf69a/internal/workbench/window_group.go#L183-L204) reloads shared settings in other States; supported interaction is demonstrated by the stock `TestLanguageSwitchPropagatesToOpenAndNewWindows`.
- All three local validation reasons independently reproduced on the unchanged exact main via an actual second-window Settings choice, with first window's live SFTP ACL draft retained. Empty name, empty rights for valid principal, and one-level inheritance without file/folder inheritance (directory). Current nearby title and Done label render in the chosen language; old English validation warning persists. No loss of draft or actual permission change.
- Candidate tree `a514c29a5e729bd7a7f435b774ff2eb4a9a4d3c1`. Patch `acl-validation-warning.patch` 16,747 bytes SHA-256 `fcac459fabe7004004678f13c851f58e216956b7e306cfdc228204cfe3e0e0f6`. Production changes limited to `internal/workbench/sftp_acl.go` (+51/-14) and `sftp_acl_ui.go` (+12/-11); one existing assertion in `sftp_acl_test.go` changed to explicitly check visible current BadName rather than nonempty cached string; new identical before/after 232-line regression test `sftp_acl_language_test.go`. No translations or command/permission validation algorithms modified.
- Typed local validation reason resolves against the current ACL catalog when painting the warning and calculating dialog height. Old validation reason and text are replaced/cleared at the same existing validation/operation transitions; operation errors, including opaque server detail, remain textual and unmodified in meaning. The code does not compare localized strings to detect state or change reads/writes. Other localized operation error paths are not claimed fixed.
- `gofmt -l` empty, `git diff --check` and reverse `git apply --check --whitespace=error-all` succeeded. No public/product repository write.

## Exact local test procedure

Go 1.26.12 linux/amd64, Viva `e903c958290a13edc29999377983c75462b2edb5`. Local disposable profile, separate HOME/XDG/TMP; cached dependencies and offline Go `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOTELEMETRY=off GOWORK=off GOENV=off CGO_ENABLED=0`. Mock connection and fixture from stock tests. No real SSH/SFTP, actual remote commands or permission changes.

The exploratory direct-state test reproduced old warning after EN→zh and EN→ru, EN control passed. A separate cross-window probe then confirmed the actual choice event and Group reload route in an isolated two-State profile. The final regression uses actual Settings choice in a second window, verifies both States' current and saved languages, checks first window's painted validation message and nearby current labels, and asserts same live session/view/draft object and contents, one mock ACL read and no mock writes. It covers English selection with no language change, EN→zh-CN and EN→ru for each of the three validation reasons. It repairs the invalid draft, accepts it only into the local in-memory ACL list, verifies warning recovery and replacement, and checks cancel/reopen does not retain a stale warning or lose the list. Separate synthetic raw-read-error test preserves the original message across language change.

Same final regression test bytes on base and candidate; command:

```sh
GOMAXPROCS=2 GOGC=70 go test -mod=readonly -p 1 -vet=off \
  ./internal/workbench \
  -run '^TestACL(ValidationWarningFollowsWindowLanguage|RawReadProblemSurvivesWindowLanguage)$' \
  -count=1 -v -timeout=90s
```

- Before: exit 1, all three EN controls passed, all six EN→zh/ru cases failed solely because stale English validation text persisted. Nearby labels current, same draft, mock reads 1/writes 0. Repair, cancel/reopen and raw-read-error control passed. Package runtime 4.679s.
- After: exit 0, 2/2 top-level plus 9/9 nested scenarios passed. Target warning current; old English absent on switches; current title/Done, same draft and mock reads 1/writes 0. Draft recovery/cancel/reopen and raw-read-error control passed. Runtime 9.549s.

Distinct stock check against candidate (one isolated synthetic mock write through `aclTestConn.RunCommandInput`, not a real service):

```sh
GOMAXPROCS=2 GOGC=70 go test -mod=readonly -p 1 -vet=off \
  ./internal/workbench \
  -run '^(TestSFTPNFSACLDialog|TestSFTPNFSACLFailurePreservesChmod|TestNFSACLOrderedRoundTrip)$' \
  -count=1 -v -timeout=60s
```

3/3 tests passed, runtime 0.772s, exit 0. The official main [CI run 52037906863](https://github.com/t8y2/motty/actions/runs/52037906863) reports Linux/Windows Go tests and Format/vet success; this is not CI for the local candidate. Local targeted tests do not establish full suite, race, physical multi-window runtime, production ACL behavior, or live SFTP.

| Receipt | SHA-256 |
| --- | --- |
| sftp_acl_language_test.go (same exact before/after) | `56e4e192be1b623388af64b8805fcf39100e24b11a230db13f4ee81b4790f3ae` |
| expanded-before.log | `37ec355d5cca2f59769bca93e8cb20b84c1194a9b6a177b1115449ed1a9e2b81` |
| expanded-after.log | `948f9fe4d5d879da42b1c0b753cb897dd149a40c91a1046dc62f7061ac59a057` |
| stock-after.log | `bcd482fc91a9d06b088c7f2a52bbb350b0dcb76ee1281ebea97f4daca8109795` |

## Repeat on a disposable checkout

Start with a clean, isolated public checkout of the exact official commit above, Go 1.26.12, Viva at the pinned revision in the sibling `../viva` (the `go.mod` replacement), cached dependencies, and a disposable HOME/XDG/TMP. Save the public patch outside or in this disposable checkout. The baseline uses only the new regression test, with original production source unchanged. From the Motty source root:

```sh
git apply --index --include=internal/workbench/sftp_acl_language_test.go acl-validation-warning.patch
sha256sum internal/workbench/sftp_acl_language_test.go
```

Run the final regression command above on the base, then apply the remainder with the same test and repeat the command. Also run the distinct stock-test command above on the candidate:

```sh
git apply --index --exclude=internal/workbench/sftp_acl_language_test.go acl-validation-warning.patch
git diff --cached --check
git write-tree
```

The staged tree should equal `a514c29a5e729bd7a7f435b774ff2eb4a9a4d3c1`; the new test SHA-256 must be unchanged. The three [final-run logs](logs/) match the digests in the table byte for byte. `alice@example.org` in the failed validation strings is the public example already in the official catalog, not an actual account or credential. Exploratory logs are not included.

## Independent review and final public recheck

A separate independent reviewer checked the exact public base blob IDs/tree, candidate tree, patch bytes and hash, the full new test and actual three log receipts. It confirmed the three local validation reasons, unchanged scope of the operation/remote I/O code, raw-error preservation, all expected before/after results and stock mock test results. The reviewer did not repeat compilation or run tests a second time. This is review of the patch and evidence, not a second execution.

For this delivery, a fresh public check again returned official main `663da642b4916af73882fe17b265f55ad8bbf69a` / tree `839362eafcf3d04543867ef96fe761a87e91f2cf`, latest v0.5.10. Repository-scoped issue/PR searches on the official and fork repositories for ACL/NFSv4 language, Russian, translation, localization, BadName/BadRights and open ACL/NFSv4 items found no matching active correction; [#4078](https://github.com/t8y2/motty/issues/4078) is the closed feature request. Searches are bounded by public indexed results, not proof that no private work exists.

The outer handoff diff contains a verbatim unified diff as a new text file; the leading space-plus-tab on unchanged indented context lines is required by that format. The outer `git diff --check` was run excluding that patch file. The patch itself is unchanged, and the original source-level `git diff --check` and reverse `git apply --check --whitespace=error-all` succeeded.

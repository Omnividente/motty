# RU-WEB-MCP-WARNINGS — verification receipt

## Exact source and scope

- Official main: `0b8ad8101a6911b0443d8c809ca099c55b130f7b`, a post-v0.5.10 change. [Commit](https://github.com/t8y2/motty/commit/0b8ad8101a6911b0443d8c809ca099c55b130f7b).
- The public Codeload snapshot contained 4,251 tracked files; the Git tree reconstructed from their bytes and modes was `02c1034d95a5e697b3d6a321f7e7cf4139d0669f`, identical to the official API commit tree. The local disposable candidate tree is `86c2a30d1ad8b5404653236a97fd91b798246888`.
- Patch `ru-web-mcp-warnings.patch`: 3,328 bytes, SHA-256 `72839e1f71266f19257421a13cc1cae6f561f2e1ae35c1f74fbfa310691a18e9`. Two replacements only in the Russian case of `internal/i18n/web_mcp.go` (+2/-2), plus new 25-line `internal/i18n/web_mcp_test.go`. Test SHA-256 `3ff7265449b960ec5fa012893bb37ddebc7043ef36ca7fcdaaa7f7627cf16ce6`. The identical test was used against the unmodified base and candidate. Candidate production file SHA-256 `39e199df9328d33746d4d5946db471892fce2ee4915c2ea7f7d22ab2c6888643`.
- `gofmt -l` returned empty; `git diff --check` and reverse `git apply --check --whitespace=error-all` succeeded. No behavior changes, grants, permissions, approvals, credential use, remote operations, or server enablement.
- [web_mcp.go lines 17–26](https://github.com/t8y2/motty/blob/0b8ad8101a6911b0443d8c809ca099c55b130f7b/internal/i18n/web_mcp.go#L17-L26): the Russian confirmation omitted possible system damage, present in **all three** other languages. The Russian persistent warning described a restart rather than explicitly re-enabling the service. This does not establish a permissions bypass or a false guarantee about restart itself. The patch restores the complete consequence and the explicit trigger.
- [i18n.go lines 1880–1884](https://github.com/t8y2/motty/blob/0b8ad8101a6911b0443d8c809ca099c55b130f7b/internal/i18n/i18n.go#L1880-L1884) applies the Web overlay for JS; [ai_settings_paint.go lines 1220–1221](https://github.com/t8y2/motty/blob/0b8ad8101a6911b0443d8c809ca099c55b130f7b/internal/workbench/ai_settings_paint.go#L1220-L1221) and [1339–1344](https://github.com/t8y2/motty/blob/0b8ad8101a6911b0443d8c809ca099c55b130f7b/internal/workbench/ai_settings_paint.go#L1339-L1344) consume the two warnings. [ai_settings.go lines 770–788](https://github.com/t8y2/motty/blob/0b8ad8101a6911b0443d8c809ca099c55b130f7b/internal/workbench/ai_settings.go#L770-L788) changes the web token alone; [web_mcp.go lines 138–147](https://github.com/t8y2/motty/blob/0b8ad8101a6911b0443d8c809ca099c55b130f7b/internal/workbench/web_mcp.go#L138-L147) reads token and saved access mode separately.

## Test method and results

Go 1.26.12 linux/amd64, verified official archive SHA-256 `625e6b3f7170876645a980a9c5813c1bba8b3182ba2d06f002b8dcbb599b9f1f`; Node v24.24.0. Disposable isolated HOME, TMPDIR, caches. Go offline with `GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOWORK=off GOENV=off GOTELEMETRY=off CGO_ENABLED=0`. No MCP runtime or live SSH connection was invoked. The new test exercises `For(Russian)` on actual JS/WASM and the same overlay directly on native Go; it asserts the Web MCP overlay and both warning clauses. No browser GUI/relay runtime, full application suite, or race test.

Native full package (same command before and after):

```sh
GOMAXPROCS=2 go test -mod=readonly -p 2 ./internal/i18n -count=1 -v -timeout=90s
```

- Before: exit 1, all 12 stock package tests passed, new test failed on both assertions.
- After: exit 0, 13/13 passed.

Actual JS/WASM targeted (same command before and after; use the verified Go distribution's exec wrapper):

```sh
GOMAXPROCS=1 GOOS=js GOARCH=wasm go test -mod=readonly -p 1 \
  -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./internal/i18n \
  -count=1 -run '^TestRussianWebMCPWarnings$' -v -timeout=90s
```

- Before: exit 1, new test executed and both assertions failed.
- After: exit 0, 1/1 passed.
- A first full WASM attempt with GOMAXPROCS=2 failed during runtime initialization before any tests. It was repeated with GOMAXPROCS=1, which executed tests. The initial failure is not counted as evidence.

Full JS/WASM package (same as targeted, without `-run`):

- Before: exit 1; 10/13 passed, warning test and two stock literal validators failed.
- After: exit 1; 11/13 passed, both stock failures unchanged: `TestAISettingsCatalogIsCompleteInBothLanguages` reports `MCPHTTPTitle: "Web MCP" has no Chinese text`; `TestRussianCatalog` reports `AISettings.MCPHTTPTitle: review untranslated text "Web MCP"`. The new warning test passes. The pre-existing shared title literal is a separate validator/terminology concern; this narrowly scoped patch does not change it. **Full WASM package is not green.**

| Receipt | SHA-256 |
| --- | --- |
| before-native.log | `9d522ac4feb561331ea0e379c22956db292f62f7a56a136d1e35ae493e2011a7` |
| before-wasm-targeted.log | `9e95ccb825e5781e6428b3b12d5839c0349a956b80adb5b3b99b2e1d4d4c5b09` |
| before-wasm-single.log | `1f4994bc0bb3dcd8ce1a75a70050708dc76c44f049bfe1721e2391a24bb70fa6` |
| after-native.log | `643e4b951f5ed2f07605914fb39ac35caa72995f563f1d1330d6a355a55874f0` |
| after-wasm-targeted.log | `3867f93633f94a6ff9b1fb0cc7c9f8bc28100921b1b131444b99a6baae92ec01` |
| after-wasm-full.log | `930333edb42f7c1f22d58bec33943b346deb697945e6683c37fbade03fbb5609` |

Official base [CI run 52034935883](https://github.com/t8y2/motty/actions/runs/52034935883) completed Linux/Windows Go tests and Format/vet successfully; the local candidate has not been submitted to GitHub. Repository-scoped issue and PR searches for Web MCP, Russian/translation and MCPAllowAllBody found no matching active correction; the [feature issue #4069](https://github.com/t8y2/motty/issues/4069) closed after the original commit. The official main ref was rechecked after the candidate tests and remained the exact base SHA above.

## Repeat on a disposable checkout

Start from a fresh isolated copy of the exact official commit above. Run the following separately from any working profile; use only the public patch and verified Go/Node installations. Install the same new test first, without changing production strings, and run all three commands above (targeted and full JS/WASM with one processor).

```sh
git apply --index --include=internal/i18n/web_mcp_test.go ru-web-mcp-warnings.patch
sha256sum internal/i18n/web_mcp_test.go
```

Then apply only the production hunk and repeat with the identical test:

```sh
git apply --index --include=internal/i18n/web_mcp.go ru-web-mcp-warnings.patch
git diff --cached --check
git write-tree
```

The staged tree should equal `86c2a30d1ad8b5404653236a97fd91b798246888`; the test SHA-256 must be unchanged. The six [completed-run logs](logs/) are copied byte for byte and match the digests in the table. The first runtime initialization error log is not included; it was corrected before the testing run and is not a test result.

## Independent review and final public recheck

A separate independent reviewer checked the exact public base tree, the candidate tree, patch bytes and hash, the changed Russian clauses, test source and actual six log receipts. It confirmed the scope of only two Russian production lines and one 25-line test, both before/after assertions, the unchanged stock WASM title-validator failures and the absence of GUI/SSH evidence. The reviewer did not repeat compilation or run tests in a second environment. This is review of the patch and evidence, not a second execution.

For this delivery, a fresh public check again returned official main `0b8ad8101a6911b0443d8c809ca099c55b130f7b` / tree `02c1034d95a5e697b3d6a321f7e7cf4139d0669f`, latest v0.5.10. Repository-scoped issue/PR searches on both official and fork repositories for the exact keys and Web MCP/Russian/localization/translation/open items found no matching active correction; the broad search returned unrelated #4255 (SFTP synchronization) and older #2506 (settings IA). #4069 is the closed feature request, not a report of these two translations. Searches are bounded by public indexed results, not proof that no private work exists.

The outer handoff diff contains a verbatim unified diff as a new text file; the leading space-plus-tab on unchanged indented context lines is required by that format. The outer `git diff --check` was run excluding that patch file. The patch itself is unchanged, and the original source-level `git diff --check` and reverse `git apply --check --whitespace=error-all` succeeded.

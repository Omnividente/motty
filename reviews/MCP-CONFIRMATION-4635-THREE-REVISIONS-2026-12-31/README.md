# Independent confirmation-dialog layout check (#4635)

Scope: [Motty PR #4635](https://github.com/t8y2/motty/pull/4635), requested historical revision and final submitted revision. The check compares three isolated source trees against the framework pinned by each tree's `.github/workflows/tests.yml`. It does not activate a service, approve an authorization, execute a remote command, or run a packaged application. All data is synthetic.

| Revision | Motty commit | Viva CI checkout |
| --- | --- | --- |
| Before | `fd99b06ad151f2ade082f9fb27ebffa6f68b18e1` | `cdacfcd19221c901b1e3ef12800f5f3042daf29d` |
| Historical requested head | `8481309062df1a311f52df8bac8540b2d83ebe8b` | same |
| Final submitted head | `d51213d6ae9398b5c86d352e26db868ca2c2f3f9` | same |

The independent fixture is identical in each isolated source tree. It uses Motty's actual headless window driver, 820×580, system text sizes 14 and 18, English, Russian, Simplified Chinese and Traditional Chinese, HTTP MCP and stdio agent confirmation. It checks the pending dialog before and after activating a second window's ordinary Settings language choice, matches the entire currently visible text or verifies it is a correctly localized prefix and that the final line is reachable by scrolling, and clicks the actual Cancel button. No confirmation is accepted. A separate synthetic long Russian HTTP notice tests wheel delivery and PageDown/PageUp, with Cancel focus and unchanged permission mode/disabled MCP/no fake dials. The long notice does not claim to model a real error; it guarantees overflow and includes a unique tail marker.

For each revision, checked out as sibling directories `motty` and `viva`, place `tests/zz_review_4635_modal_test.go` in `motty/internal/workbench`. Go 1.26.12, Linux amd64; dependencies cached; offline Go proxy. From the Motty directory, the actual selector was:

```sh
GOMAXPROCS=2 GOGC=30 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off \
  go test -p=1 -count=1 -v -timeout=8m ./internal/workbench \
  -run '^Test(Review4635Independent|Review4635Overflow|MCPAllowAllConfirmationShowsCompleteText|MCPAllowAllConfirmationScrollsAtMinimumHeight)$'
```

The two stock tests are absent from the pre-change tree; their absence is not a failure. The actual original exit markers and ordered diagnostic excerpts are indexed in RESULTS.tsv. Raw complete logs remain separately retained, and excerpts are actual ordered subsequences rather than reconstructed logs.

## Actual result on 31 December 2026

| Source | Ordinary warning paints with complete text on first frame | Final line reachable | Normal subcases | Long notice wheel | Long notice keyboard | Process exit |
| --- | ---: | ---: | ---: | --- | --- | ---: |
| Before | 28/32 | 28/32 | 12/16 | FAIL: no movement, tail absent | FAIL: no movement, tail absent | 1 |
| Historical #4635 | 32/32 | 32/32 | 16/16 | PASS: one scroll reaches tail | FAIL: PageDown does not move; tail absent | 1 |
| Final #4635 | 32/32 | 32/32 | 16/16 | PASS: one scroll reaches tail | PASS: two PageDown events reach tail; PageUp returns to top | 0 |

All four pre-change incomplete paints were Russian HTTP MCP warnings, at 14 and 18 px, both when Russian was the starting language and after the second-window language change. The visible text remained a prefix of the correct current-language warning; wheel input did not reveal the omitted tail. The other 28 paints already matched the catalog text. The historical change fixed all four omissions and wheel scrolling. Its non-zero exit is due solely to the independent keyboard-overflow scenario, which is intentionally included to distinguish the later paging addition. The final change preserves the ordinary warning and fixes the keyboard route as well. In both historical/final source trees, the stock complete-text test passed all 40 subcases and the stock minimum-height test passed. The two stock tests were absent in the before tree. The long notice guards passed on all six runs: cancel remained operative, modes unchanged, MCP disabled, and zero recorded fake dials; `topRestored=true` on a failed keyboard run alone means no movement ever occurred, not successful paging. Every ordinary subcase reached its Cancel guard; the before tree had four non-fatal final-line assertion failures, not permission/mode failures.

## Layout versus wording

The PR changes only `internal/workbench/ai_settings_paint.go` and `internal/workbench/ai_confirm_dialog_test.go`. Across all three source trees, the sorted catalog source lines for `AgentAllowAllBody` and `MCPAllowAllBody` are identical (SHA-256 `8faf547950a2b210ab83437b5ce70da99275a6f873fcf067817e4ce6f0627036`). Reading every supplied word is now possible, but this proves no warning wording restoration: [#4631](https://github.com/t8y2/motty/issues/4631) tracked clipping and was closed by #4635. The missing clauses in the catalog are a separate wording question, outside that fix. In particular, the stdio catalog warning in all four languages and the HTTP catalog warning in both Chinese variants still omit the explicit data-loss/system-damage and trusted-client clauses; the English and Russian HTTP warning source includes them.

## Release relationship and limitations

The official squash `51bf7925d6583758bf830b175a35901c5bfb4903` is an actual ancestor of the v0.5.21 source commit `e99aa746ca6e576271f5e06d5bcd3fd46bd1d5e8`. The two changed files' Git blobs are identical in the final PR head, squash, and release source: `ai_settings_paint.go` = `d3ef3acd68c8284bd93eac8115214f405247cc5f`; `ai_confirm_dialog_test.go` = `1b4f78079659d8f376b4ad752a775c14181247b0`. The actual tests above use the three PR-era source trees and their CI-pinned Viva. They are not a fresh test on the release tag or release Viva pin, not execution of an installed .21 application, and not a desktop accessibility/screen-reader/physical-input certification. No permissions were granted or service activated. No independent product patch beyond the accepted PR is proposed.

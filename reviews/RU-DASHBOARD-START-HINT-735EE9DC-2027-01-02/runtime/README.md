# The Russian panel-creation hint names a different button

While creating a monitoring panel, the Russian picker tells the user to press **«Начать мониторинг»** after creation. Once the panel has been created and the picker closes, the enabled button reads **«Запустить мониторинг»**. The finding concerns only the quoted caption; Start was not pressed. The proposed change replaces the quoted word in the Russian hint, leaving the button, other languages, monitoring logic and target selection untouched.

**Version:** reproduced on [main at 735ee9dc](https://github.com/t8y2/motty/commit/735ee9dcd8070e6fbef45e2bbb46d7c62bf811f6), with the exact tests.yml Viva pin `6db0e0fe750d7e4006015565744eee84a626dc0b`. Checked all 4,516 Motty and 4,241 Viva tracked source paths against the corresponding Git blobs and modes before adding evidence code. [6213dc91](https://github.com/t8y2/motty/commit/6213dc917edd51905a8d91b370d36a12edfca244) introduced the new hint. The [v0.5.25 Russian catalog](https://github.com/t8y2/motty/blob/v0.5.25/internal/i18n/russian.go) instead has the previous wording with the correct button name (blob `8da7c6987ac1309ea69b33361992ef01be1d07a8`). The tag comparison is source-only; this is **not a v0.5.25 defect**.

**What the regression does:** In a temporary profile, open the real dashboard and new-panel editor; require the full hint inside the paint viewport and its clip. Select the synthetic local target, name and create the stopped panel. Read the enabled Start control's actual accessibility name and require the same fully painted label; compare the quoted instruction to that control. Reopen the editor, verify the full hint again, cancel and confirm the same stopped panel and target remain. At both 1400 × 900 and 1680 × 1050:

| Locale | Baseline: instruction names button | With one-line candidate |
|---|---:|---:|
| Russian | 0/2 | 2/2 |
| English, Simplified Chinese, Traditional Chinese | 6/6 | 6/6 |

The baseline exits 1 on exactly the two Russian comparisons; the candidate exits 0 on all eight cases. All cases passed the stopped-panel, one-target, zero wanted/sources, zero sessions and zero fake SSH dials guards. Start was **never pressed**. Monitoring collection and commands were not exercised. Five adjacent stock dashboard tests passed on both sides. The full stock i18n suites passed on both sides (14 top-level tests per side).

**Replay** (Go 1.26.12): check out the exact Motty and adjacent Viva source revisions above, copy `zz_dashboard_hint_test.go` to Motty's `internal/workbench/` and run the test below on an otherwise unchanged tree. Apply `dashboard-hint-ru.patch` only for the second run. Run in a disposable development environment.

```sh
go test -count=1 -v -run '^TestDashboardSetupNamesPaintedStart$' ./internal/workbench
go test -count=1 -v -run '^TestDashboard(LocalHostIsEligibleAndNamed|LocalHostControlsUseItemZero|PickerOffersThisComputer|HostAddressNamesThisComputer|PanelKeepsThisComputer)$' ./internal/workbench
go test -count=1 -v ./internal/i18n
```

Files ending in `.excerpt.txt` contain ordered, verbatim selections of the relevant test output, not full logs. Source-level Motty paint and dispatched actions, not an installed app, physical mouse, actual system-monitor source, live host or released fix. This package contains one application diff and one separate evidence test.

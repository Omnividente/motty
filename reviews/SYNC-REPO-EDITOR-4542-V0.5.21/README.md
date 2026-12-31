# Existing repository target: what does submitting an empty repository do?

Scope: [Motty #4542](https://github.com/t8y2/motty/issues/4542), [release retest invitation](https://github.com/t8y2/motty/issues/4542#issuecomment-8226084202), [previous observation on main](https://github.com/t8y2/motty/issues/4542#issuecomment-8231797635). This comparison concerns the Gitea, GitLab and CNB editors. It does not evaluate forced remote overwrite, remote backup integrity, every multi-server feature, or credentials in a real installation.

| Official tag | Annotated tag object | Peeled Motty commit | Viva declared in release body |
| --- | --- | --- | --- |
| [v0.5.20](https://github.com/t8y2/motty/releases/tag/v0.5.20) | 7f4539dd960c212dba4b1004419edac0ed362ad5 | e5a3dad52d5a0d168521fb7ed84f106cca46dbe4 | e2e94d9d262bd86fa47538114ba7587b7c9a2891 |
| [v0.5.21](https://github.com/t8y2/motty/releases/tag/v0.5.21) | ee200a6f445c21b29e0d169b657adcd8916b7a4e | e99aa746ca6e576271f5e06d5bcd3fd46bd1d5e8 | 09aa4318b4c771b3309c54d63f5beddd1640eab8 |

## Source comparison

The [.20 empty-field branch](https://github.com/t8y2/motty/blob/e5a3dad52d5a0d168521fb7ed84f106cca46dbe4/internal/workbench/sync_backends.go#L602-L608) invokes clearSync and returns success. The [.21 branch](https://github.com/t8y2/motty/blob/e99aa746ca6e576271f5e06d5bcd3fd46bd1d5e8/internal/workbench/sync_backends.go#L517-L522) returns the localized missing-fields message before saving. The multi-target change 55510e6893877224ce4499baf88aafa10b4e5725 is an ancestor of .21, not .20. In .21 the English and Russian descriptions no longer instruct the user to clear the field, but the [Simplified](https://github.com/t8y2/motty/blob/e99aa746ca6e576271f5e06d5bcd3fd46bd1d5e8/internal/i18n/chinese.go#L3818-L3822) and [Traditional](https://github.com/t8y2/motty/blob/e99aa746ca6e576271f5e06d5bcd3fd46bd1d5e8/internal/i18n/traditional.go#L3817-L3821) Chinese descriptions still do.

## How to repeat

Use separate disposable checkouts of each exact Motty commit and its matching Viva commit as siblings named motty and viva. Use Go 1.26.12 on Linux amd64. Copy the fixture into internal/workbench in each temporary Motty checkout. Run this command from each Motty root with REVIEW_TAG set to 20 or 21 respectively:

```sh
go test -p=1 -vet=off -count=1 -v -run '^TestReview4542$' ./internal/workbench
```

This is a native headless source test with Viva's event driver, not a downloaded package run or a physical display test. The fixture seeds a synthetic manual target in an isolated profile, opens the appropriate editor action, changes only draft fields, reads actual painted dialog labels and clicks the painted submit control. It uses no credentials or real service. The copy assertion asks whether the displayed description's promise that blank stops sync matches what submitting a blank field actually does. Neither a request to stop sync nor a committed change is sent to any external system.

## Observed results

| Version | Existing target, blank repository on submit | Copy matched behavior |
| --- | --- | --- |
| v0.5.20 | The form closed and the active target was cleared in 12/12 cases. All twelve painted descriptions told the user that leaving the repository blank stops sync. | 12/12; process exit 0. |
| v0.5.21 | The form stayed open and painted the current locale’s required-fields message in 12/12 cases. The synthetic target, its ETag and last-sync time, and the persisted repository/path stayed unchanged. | 6/12. The six mismatches were Gitea, GitLab and CNB in zh-CN and zh-TW. All six EN/RU controls passed. Process exit 1 solely from the six explicit copy assertions. |

All twelve .21 cases retained the edited draft across a second-window language change. Cancel closed the dialog and reopening restored the saved repository/path, not the cancelled draft. This checks preservation, not complete live translation of every open form label. Across all cases the rejecting HTTP transport observed zero requests. The six reported failures describe misleading text, **not remote data loss or a change to the saved target**.

No production change is included. The narrow copy correction to consider is removal of the final stop-on-blank sentence from the three descriptions in each Chinese catalog. The upstream issue also tracks a separate force-overwrite request; these tests neither exercised it nor justify closing the issue.

The two files under logs/ are strict, ordered excerpts of the respective actual test outputs. PROVENANCE.tsv gives the exit status, original/excerpt line counts and original byte digests. The same test source was used in both release checkouts. No full private log is included.

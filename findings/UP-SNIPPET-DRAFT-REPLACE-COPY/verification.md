# Snippet parameters: label a populated draft replacement

On the ordinary command-bar chip, open the context menu and choose **Edit and run** («Изменить и выполнить» in the Russian catalog; see the fixture's exact localized menu value). In the parameter dialog, the EN/RU button currently says **Insert into draft / Вставить в черновик**. On a populated draft the action loads the resolved snippet as the **whole draft**, rather than inserting it at the caret. In a separate, newer pinned-chip action the insertion wording is accurate. The existing Simplified/Traditional Chinese strings mean “fill the input field”; the change there adds the same scope distinction, not a claim that the old wording promised caret insertion.

**Small fix.** Select the localized replacement label in the regular compose dialog when the target terminal's existing editor has nonzero length. Retain the current label for an empty draft. Keep it on the newer pin path, including the pin tooltip. Leave dispatch, selection, editor, undo, focus and shell handling alone. Existing direct Run and Cancel are unchanged. The label is “Replace draft / Заменить черновик / 替换草稿 / 取代草稿”. Four catalog entries and one schema field were added. No changes proposed to the release branch; the stable adaptation is verification-only.

**How to repeat.** Use two clean Motty checkouts and adjacent Viva checkouts as required by go.mod. Stable: Motty `45df49c3d6fefa3f97a82b8ed6f7e547ac31f4dc` (`v0.5.15`) + release-declared Viva `760137cdc2726ca4352d21fc9072156330d7f8c2`. Main: Motty `41e9df4eb46e3d307080ab869295f19763309b6f` + its CI-pinned Viva `40e269eb614f4523a9c88fd412b75244027c714b`. Go 1.26.12, Linux amd64. Copy snippet_draft_action_locale_test.go to internal/workbench in both; snippet_draft_pin_locale_test.go only on main. Run the following before and after the matching production patch:
```sh
go test -p 2 -count=1 -v -timeout=90s -run '^TestSnippetDraft(Action|Pin)Locale$' ./internal/workbench
go test -p 2 -count=1 -v -timeout=90s -run '^(TestCommandComposerSnippet|TestCommandPinsDraftIsolation)$' ./internal/workbench
go test -p 2 -count=1 -v ./internal/i18n
```
Only the first command is used for baseline-versus-candidate comparison; the other two are post-change controls. Pin test and stock pin test exist only on main. The fixtures use a synthetic terminal and the real headless paint, pointer events, menu, dialog and submission. For direct Run we cancel the dialog: no command is run, and the draft stays untouched. For the ordinary menu/pin actions we submit the resolved snippet through its painted button, then compare text, saved snippet, fake-shell input and dial count.

**Bounds.** A synthetic collapsed caret at rune index 4 in `left|right`, and an empty draft. No physical GUI, real SSH, external shell execution, packaged executable, OS-specific interaction, real-user data loss, native undo recovery, or release acceptance asserted. The pin feature exists on tested main only, not in v0.5.15. Repository keyword searches are not exhaustive.

**Rebase and final main verification.** The pinned main above was followed by Motty `39bd842deaffa30d59cf12a1bdfab87eee2a6b6a` with CI Viva `02c8798307fb35a210ce30f32fde8339b7bf9d2f`. The update added an FTP caret regression test and changed the Viva test pin. None of the six production blobs in the patch changed. The identical main-candidate.patch and both fixtures were reapplied and rerun before/after on the exact new pair; latest-* logs are the final main results, main-* logs preserve the first main pair. Stable source was tested against the release-declared Viva pin, not as a packaged GUI. No upstream writes or PR were made as part of this verification.

## Execution receipts

main candidate production-only tree fc4bd90522cda480016e83530265a34e721013e8; red: label pass 20/24, effect pass 24/24, expected label failures 4; green: label pass 24/24, effect pass 24/24, expected label failures 0; stock: 2 top-level tests passed; i18n: 13 top-level tests passed

stable candidate production-only tree 453e7ee460e1cf4ea535ea9935d717251c71db86; red: label pass 12/16, effect pass 16/16, expected label failures 4; green: label pass 16/16, effect pass 16/16, expected label failures 0; stock: 1 top-level tests passed; i18n: 13 top-level tests passed

latest candidate production-only tree d3bea7a5317b21123394d3c834aab2996e745f6d; red: label pass 20/24, effect pass 24/24, expected label failures 4; green: label pass 24/24, effect pass 24/24, expected label failures 0; stock: 2 top-level tests passed; i18n: 13 top-level tests passed

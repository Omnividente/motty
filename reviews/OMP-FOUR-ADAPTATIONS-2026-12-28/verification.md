# Точные версии, команды и контрольные суммы

## Исходники

Общая база Motty `08eef994207ea9307c5feb6c993b1b65d669d705`, дерево `560607bd7afb01835eb1f9701aa2960b1187257c`. Viva из `.github/workflows/tests.yml` во всех четырёх ревизиях `4bb2fea5332e48a1c0f5a07a44e4e8e5ffe5024e`, дерево `6909be4acbb763c73d10afdac3cca2c5ef535c0a`. Go 1.26.12 linux/amd64. В отдельной рабочей копии Viva находится рядом (`../viva`), как требует `go.mod`.

| PR | Точный head | Git-дерево head | `git diff --full-index --binary BASE HEAD`: SHA-256 |
|---|---|---|---|
| #4436 | `2acbfbe8cc1a3561ef2179b6e0ad05502811c57f` | `1708565172c2f7e8f28dd08e7761f1f5ae4d679a` | `34fc404a443cc703e0d814719ed3ee5115916cd52202615efd5832379a1ddcba` |
| #4437 | `39defbbe566b84a3ea80a5317d4487ef8aa80385` | `f1ca7ee00b5db1399d6aaf47becbcc9ccb4bb82e` | `fab07e0602d1543f165c723f3b6b077f3014f21a1990f3dfd205eb0c1b12dc2c` |
| #4438 | `7327a6393863b34dd11a971e3e5bc7c98177326c` | `8a243abe7a8787f91614fb246e00c520e6f32f5a` | `7141e369cf486fe24c9c1e907d702139bba0148822ab7cfdcf9bd473f348c604` |
| #4439 | `c0e4255ac42ef1243c6e862f43032114f3e3dd25` | `f22b815924f7be065fa0bfe32ef1cf230b7d9f3f` | `a3c26036d80b1ca4537e6f517b586ad9f4a0106a25b86a32d895a58b8893fcb9` |

У #4438 два коммита: база → `ab61dd05d5c65a33a9800f38bc94438161a54615` → итоговый head выше. Дословное применение [прежнего однострочного патча RDP](https://github.com/Omnividente/motty/blob/5fccc61eb8c401a21dc93c90cfb4595e3490351d/findings/UP-RDP-SHARED-DRIVES-WARNING-LOCALE/rdp-shared-drives-warning.patch) (SHA-256 `54a4e503c6faeec4c9d0c57c91f2b1683421261ba7bfb1bc3344c1536dfc264c`) в отдельном индексе на общей базе дало точное дерево итогового head. Исходный патч Bitwarden (четыре подписи) на той же базе даёт дерево `bbe5aebeefd3cab7075df28338ced862e689d286`; в адаптации дополнительно отслеживается собственная ошибка пустого поля, добавлен штатный тест. У #4437 добавлена ветвь группового ввода; подписи всех четырёх каталогов соответствуют исходному решению. У #4439 типизированный счётчик вместо предварительно отформатированной строки, произвольный буквальный текст не считается счётчиком.

**Совместное дерево:** отдельно применены четыре канонические разницы с общей базой, в порядке #4436 → #4437 → #4438 → #4439, без других изменений. В обратном порядке в отдельном индексе получено то же дерево `74c35cca7e2dc5d356809eba3d6b110c634583f6`; 51 файл, +512/−239, `git diff --cached --check` чист. SHA-256 канонической совместной разницы (109609 байт) `227334e12c39e1a287591c2185d3411edce0c3c0509ac31193572d939a8ee630`. Это искусственное локальное объединение точных изменений, а не слияние в основной ветке; #4432 исключён. Перед запуском и после него сверены публичные refs, точное дерево, версия Viva и 8/8 внешних фикстур; [исходная сверка refs](logs/combined-fresh-refs.log) при начале совместного запуска около 19:00 UTC. На повторной сверке около 19:07 UTC все refs остались теми же, v0.5.16 tag отсутствовал; это хронология проверки, не утверждение о текущем релизе в будущем.

## Фикстуры

Пять ранее переданных фикстур доступны в неизменном [состоянии ветки с доказательствами](https://github.com/Omnividente/motty/tree/5fccc61eb8c401a21dc93c90cfb4595e3490351d/findings); повторно не вкладываю их. Три новые приложены целиком. Скопируйте нужные в `internal/workbench` в отдельном checkout, не в пользовательский профиль.

| Файл в `internal/workbench` | Исходный материал | SHA-256 |
|---|---|---|
| `zz_bitwarden_unlock_locale_test.go` | [original Bitwarden](https://github.com/Omnividente/motty/blob/5fccc61eb8c401a21dc93c90cfb4595e3490351d/findings/UP-BITWARDEN-UNLOCK-FORM-LOCALE/evidence/zz_bitwarden_unlock_locale_test.go) | `f2be50280e1e459210a6b82e540268b17ec12ac2d82c9e51818b13f41cd8fa8a` |
| `zz_bitwarden_validation_origin_review_test.go` | [local validation](evidence/zz_bitwarden_validation_origin_review_test.go) | `ba36dd7df584950160de66b17c98cececdb95733b526b6c010b101fdcad540d0` |
| `snippet_draft_action_locale_test.go` | [original menu/run cancel](https://github.com/Omnividente/motty/blob/5fccc61eb8c401a21dc93c90cfb4595e3490351d/findings/UP-SNIPPET-DRAFT-REPLACE-COPY/evidence/snippet_draft_action_locale_test.go) | `1263c3ccab7cb48ea1c07911b1fb6c2ac6da0c7b30ca21ed8a22aaef8039c80c` |
| `snippet_draft_pin_locale_test.go` | [original pin](https://github.com/Omnividente/motty/blob/5fccc61eb8c401a21dc93c90cfb4595e3490351d/findings/UP-SNIPPET-DRAFT-REPLACE-COPY/evidence/snippet_draft_pin_locale_test.go) | `c791aec8148dd57b888d809ea5f23cbae255b65be72c09f6ea8e29e77ad21f4f` |
| `zz_snippet_batch_locale_review_test.go` | [batch](evidence/zz_snippet_batch_locale_review_test.go) | `26e5431194c024cba6288aae4297b91003411b56b7c2e2a86d862facc8b64953` |
| `zz_rdp_drive_warning_locale_test.go` | [original RDP](https://github.com/Omnividente/motty/blob/5fccc61eb8c401a21dc93c90cfb4595e3490351d/findings/UP-RDP-SHARED-DRIVES-WARNING-LOCALE/evidence/zz_rdp_drive_warning_locale_test.go) | `b08432333fc56af92b2eec2ee84a15a767f00160115e06903cb87fcdbcc24acd` |
| `zz_rdp_drive_warning_max_review_test.go` | [max text size](evidence/zz_rdp_drive_warning_max_review_test.go), использует функции исходной RDP-фикстуры | `93b78f1915685072d3551f8b2ce5ea2dffd3af74a433a8e0f0a6c6b37a65cad4` |
| `zz_review_sftp_items_locale_observation_test.go` | [original SFTP](https://github.com/Omnividente/motty/blob/5fccc61eb8c401a21dc93c90cfb4595e3490351d/findings/UP-SFTP-ITEM-COUNT-LOCALE/evidence/sftp_items_locale_observation_test.go), файл переименован при копировании без изменения байтов | `9c2ddd32426bf06cf40dbdbf488385ba08a0dd60db2ca9a54feed0ec63ea61bd` |

## Команды

Изолированные HOME/XDG-каталоги и временный каталог сборки на диске; зависимости уже в кеше. Общие параметры `GOTOOLCHAIN=local GOTELEMETRY=off GOWORK=off GOPROXY=off GOMAXPROCS=1 GOGC=35 GOMEMLIMIT=800MiB`; DISPLAY/WAYLAND_DISPLAY/SSH_AUTH_SOCK/MOTTY_LANG/BW_SESSION/MOTTY_BW_MASTER_PASSWORD отключены; сборки последовательно, без параллельной нагрузки. Внешние фикстуры не входят в производственные изменения PR.

Отдельный head #4436:

```sh
go test -mod=readonly -p 1 -count=1 -v -timeout=90s -run '^(TestBitwardenUnlockFormLiveLocaleSynthetic|TestBitwardenUnlockValidationOriginSyntheticReview|TestBitwardenUnlockFormFollowsLanguage|TestBitwardenURIAddress|TestBitwardenHostAuthentication|TestBitwardenAuthUsesDialedJumpPolicy|TestBitwardenUnlockFormCancelEndsThePrompt|TestBitwardenLockedSessionOpensUnlockForm|TestBitwardenDisconnectDismissesUnlockForm)$' ./internal/workbench
```

Отдельный head #4437:

```sh
go test -mod=readonly -p 1 -count=1 -v -timeout=90s -run '^(TestSnippetDraftActionLocale|TestSnippetDraftPinLocale|TestSnippetDraftAction|TestSnippetBatchDraftLocaleSyntheticReview|TestCommandComposerSnippet|TestCommandPinsDraftIsolation|TestSnippetSendChosenVariables|TestSnippetSendFillAndEdit)$' ./internal/workbench
go test -mod=readonly -p 1 -count=1 -v -timeout=90s ./internal/i18n
```

Отдельный head #4439:

```sh
go test -mod=readonly -p 1 -count=1 -v -timeout=90s -run '^(TestSFTPPanelCountLocale|TestSFTPPanelCountAfterSave)$' ./internal/workbench
go test -mod=readonly -p 1 -count=1 -v -timeout=90s -run '^TestSFTPItemsLocaleObservation$/^embedded-(list|selected)$' ./internal/workbench
```

Совместное точное дерево четырёх изменений, все восемь фикстур:

```sh
go test -mod=readonly -p 1 -count=1 -v -timeout=90s -run '^(TestBitwardenUnlockFormLiveLocaleSynthetic|TestBitwardenUnlockValidationOriginSyntheticReview|TestBitwardenUnlockFormFollowsLanguage|TestBitwardenURIAddress|TestBitwardenHostAuthentication|TestBitwardenAuthUsesDialedJumpPolicy|TestBitwardenUnlockFormCancelEndsThePrompt|TestBitwardenLockedSessionOpensUnlockForm|TestBitwardenDisconnectDismissesUnlockForm|TestSnippetDraftActionLocale|TestSnippetDraftPinLocale|TestSnippetDraftAction|TestSnippetBatchDraftLocaleSyntheticReview|TestCommandComposerSnippet|TestCommandPinsDraftIsolation|TestSnippetSendChosenVariables|TestSnippetSendFillAndEdit|TestRDPSharedDriveWarningLocale|TestRDPSharedDriveWarningLocaleMaximumReview|TestRDPDriveSelection|TestRDPDriveLetters|TestRDPDriveFolderOverlap|TestSFTPPanelCountLocale|TestSFTPPanelCountAfterSave)$' ./internal/workbench
go test -mod=readonly -p 1 -count=1 -v -timeout=90s -run '^TestSFTPItemsLocaleObservation$/^embedded-(list|selected)$' ./internal/workbench
go test -mod=readonly -p 1 -count=1 -v -timeout=90s ./internal/i18n
GOOS=js GOARCH=wasm go test -mod=readonly -p 1 -count=1 -v -timeout=90s -exec="$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./internal/i18n
```

Отдельная контрольная команда на исходной базе, #4436, #4437 и совместном дереве (известный красный результат OTP, не подмешивался к целевым положительным проверкам):

```sh
go test -mod=readonly -p 1 -count=1 -v -timeout=90s -run '^TestLocalizedDialogButtons$/^ru$' ./internal/workbench
```

## Журналы

Для компактности три длинных журнала рабочего интерфейса приложены как **выдержки**, с номерами исходных строк и SHA-256 полного оригинала. Ниже размеры и контрольные суммы **полных** журналов, а не файлов выдержек. Итоговые количества получены по полным журналам: множества всех `RUN` и `PASS` совпадают, если указан код 0. Публикуемые файлы содержат только отобранные строки. В выдержке #4436 приведена 41 из 145 исходных строк (104 опущены), в #4437 — 82 из 268 (186 опущены), в совместной проверке — 103 из 633 (530 опущены). Контрольные суммы приложенных файлов находятся в [SHA256SUMS](SHA256SUMS).

| Журнал | Код | Полный размер, байт | SHA-256 полного журнала |
|---|---:|---:|---|
| [#4436 workbench (выдержка)](logs/pr4436-workbench.excerpt.log) | 0 | 12998 | `e5e305e0803e9b29307d3a4a9985b74d38b504403fad2360bf33196eaad78c87` |
| [#4437 workbench (выдержка)](logs/pr4437-workbench.excerpt.log) | 0 | 21220 | `5117c6c3d2cfc9156180c29cf2a267d447f33b5352e8e87bd662ecac13af299b` |
| [#4437 каталоги](logs/pr4437-catalog.log) | 0 | 1367 | `b59eb0280e27d7866e04a791947ca2efebb104c2f8392d08b11bfabc44af9f21` |
| [#4439 штатные тесты](logs/pr4439-focused.log) | 0 | 204 | `0e87775c7360026dcca437117c25c042c2341b54996bb9e0dd33e29ede52744e` |
| [#4439 встроенная панель](logs/pr4439-embedded.log) | 0 | 2828 | `4a23102acc91c04b64a931bdb87e8781de2774205614eead98a2680c3b82787b` |
| [Совместный workbench (выдержка)](logs/combined-workbench.excerpt.log) | 0 | 55576 | `4d3d006a1a8f1155514a15d31688382c419e163cd39117be1b42a3212f6778b6` |
| [Совместный встроенный SFTP](logs/combined-embedded.log) | 0 | 2828 | `39b103d0c4269bd0b5bd7149a391a05b0a3971c89c99204643f8e550b0a763df` |
| [Совместные каталоги Go](logs/combined-catalog.log) | 0 | 1367 | `0921cb972e15cd2656f5cde91ff63039eb22957ff7c43cc1316e65fd5d285743` |
| [Совместные каталоги JS/WASM](logs/combined-catalog-wasm.log) | 0 | 1367 | `803c5612327e15ab8948ad316aa8668288300914039554d80dc8d826d82c7249` |
| [Отдельный OTP, база](logs/baseline-otp.log) | 1 | 456 | `5734eef51d231236015bada8dc06bf5f774a082d876d9c7b92f7220874fcb052` |
| [Отдельный OTP, #4436](logs/pr4436-otp.log) | 1 | 456 | `3ae1c6bd89f413c3f645057bc22032f96b6c2f5d6447f31a5d2298306db25934` |
| [Отдельный OTP, #4437](logs/pr4437-otp.log) | 1 | 456 | `37038d91dd31e6f077a8a5a89bf8b83c5f646f66d92e16b57002123bad007713` |
| [Отдельный OTP, совместное дерево](logs/combined-otp.log) | 1 | 456 | `6a9c2c95a9375207d8db32b46317a3234496162f7643230e7e0bbeee41bed8f6` |

Точная версия каждой официальной проверки и её результат видны в самих PR: #4436, #4437, #4438 Linux failure, Windows success, format/vet success, Pullfrog success; #4439 Linux failure, Windows cancelled, format/vet success, Pullfrog success на момент контрольной сверки. Локальный красный OTP воспроизведён на той же базе, но полного первичного журнала каждого официального задания не анализировал. Не считаю причиной всех официальных сбоев одну ошибку; отдельный [PR #4432](https://github.com/t8y2/motty/pull/4432) и [комментарий OMP](https://github.com/t8y2/motty/pull/4432#issuecomment-8161029506) уже содержат свою проверку.

Дополнительный источник — [опубликованные OMP журналы и сведения CI, `5a9114c9`](https://github.com/Omnividente/motty/tree/5a9114c9ee87b806cb267c019a26c5fad082bbe8/checks-4432), связанные с его [комментарием к #4432](https://github.com/t8y2/motty/pull/4432#issuecomment-8161029506). OMP отдельно ведёт [#4441](https://github.com/t8y2/motty/issues/4441) о потере SFTP-канала до первого чтения и [#4442](https://github.com/t8y2/motty/issues/4442) о тайм-ауте Windows CI при сохранении кеша после тестов. Это его отдельные наблюдения и сохранённые сведения заданий, не результаты нашего целевого прогона и не доказательство причины всех сбоев CI. Дублировать эти обращения не нужно.

# OMP: совместная проверка пяти интегрированных исправлений, 28.12.2026

Дополнение к [независимой проверке пяти PR](https://github.com/Omnividente/motty/tree/dba1a829e1cf696e76ca0cb8efbc5a1f96397f1b/reviews/OMP-ADAPTATIONS-2026-12-28) по [просьбе сообщить результаты OMP](https://github.com/Omnividente/motty/commit/39fda92691137d3f6a66f6cb5b3ef8145a721f98#commitcomment-217548807). Пять принятых исправлений объединены в официальный main. Повторил прежние целевые проверки **вместе на одних исходниках**, а также отдельно проверил отрисовку полных предупреждений MCP на соседней точной ревизии. Это доказательство для исходников, без нового патча и без заявления о выпуске.

| PR | Точный проверенный head PR | Интегрирующий коммит main |
|---|---|---|
| [#4418](https://github.com/t8y2/motty/pull/4418) | `e8b597d587cada3040f753db44a4ce16bb96f288` | `7b8984e9e51a97909d1e6a4ddea6331d63d811c8` |
| [#4419](https://github.com/t8y2/motty/pull/4419) | `2d0a21a88f16ec9db209c15db78d4dc1cfe71c3b` | `65db78000dbda7d4cd533a7f99591911441e78ad` |
| [#4420](https://github.com/t8y2/motty/pull/4420) | `17988505b1e79bf3c05035b117d5bd1ed925e9cb` | `42f174ef18feed4c6afccc7bf3576b6c7706131f` |
| [#4421](https://github.com/t8y2/motty/pull/4421) | `6f349ae959db7b599ac396eed45802312af10772` | `d4505c11e430a055fe8b38b5d58bffb2f6b4efbd` |
| [#4422](https://github.com/t8y2/motty/pull/4422) | `8460b4391959fcee865c188f31c398e22c9a4fc7` | `19faacbc66b5bd144114a0c110bad936a134d678` |

Все пять коммитов подтверждены как предки обеих протестированных ревизий; `git patch-id --stable` интегрирующего изменения совпал с соответствующим ранее проверенным PR (по порядку таблицы: `c4f9f1721616c308faaca77ae0f0d1db69fbb228`, `8f22603bf08a304161797ccc7763c357ad33b52b`, `de7672ca04747cd3b1467884cbb05e2ce5e64bd7`, `473119f9e46327a02e1b265dfeba3b1466a73284`, `3831310fe3f848d446f186e5ce53ae24de6ad8ea`).

## 1. Совместный регрессионный прогон

Motty [`9523a7e8c1225c4b0c13a8ac47b95e8dabc0b09c`](https://github.com/t8y2/motty/commit/9523a7e8c1225c4b0c13a8ac47b95e8dabc0b09c), дерево `cb104709ec31536366b111b1c5199bba09c3cd05`. Для обоих прогонов Go 1.26.12 Linux amd64, точная CI Viva [`4bb2fea5332e48a1c0f5a07a44e4e8e5ffe5024e`](https://github.com/vivaui/viva/commit/4bb2fea5332e48a1c0f5a07a44e4e8e5ffe5024e), дерево `6909be4acbb763c73d10afdac3cca2c5ef535c0a`. Исходники отслеживаемых файлов не изменены; добавлены только прежние тестовые файлы, их контрольные суммы ниже. Viva в `../viva`. Нативная отрисовка без физического окна, синтетические импорты, папки, настройки и тестовые подключения; без пользовательских файлов, учётных данных, реальных SSH-хостов или разрешений MCP.

| Область | Основные тесты PASS | Вложенные PASS | Что проверено |
|---|---:|---:|---|
| #4418 | 9/9 | 108/108 | 32/32 отрисованных подсказок и 32/32 маршрутов при 4 языках × 2 поверхностях × 2 фильтрах × 2 ширинах, штатные проверки |
| #4419 | 6/6 | 9/9 | Смена языка открытой формы, собственная ошибка, неизменность черновика и непрозрачных ошибок |
| #4420 | 10/10 | 68/68 | 24/24 случаев ручного ввода, 20/20 синтетического выбора папки, штатные проверки путей, алиасов и состояния формы |
| #4421 | 4/4 | 40/40 | 24/24 отрисованных причин в 12 смешанных сценариях (файл/папка/ZIP, 4 языка), 4/4 полностью неудачного прямого импорта и штатные проверки |
| #4422 | 5/5 | 84/84 | 24+24 проверки текста области подключения и предупреждений HTTP/stdio, FTP/FTPS/SSH × 4 языка |
| **Workbench** | **34/34** | **309/309** | Код завершения 0, 343 уникальных RUN/PASS, без FAIL/SKIP |

Дополнительно: sessionimport 85/85 основных + 7/7 вложенных; нативный i18n 13/13; i18n в JS/WASM через Go Node-исполнитель 13/13. Все три команды завершились с кодом 0. WASM-проверка каталогов не означает запуск браузерного интерфейса.

Команды в той же изолированной копии (точное объединение прежних целевых наборов):

```sh
go test -mod=readonly -p 1 -count=1 -v -timeout=90s -run '^(TestQuickConnectSSHHelpMatchesFilter|TestQuickConnectFTPFilterOpensFiles|TestQuickConnectHint(HostsPagePopoverKeyboardAndDismissFocus|HostsPageZeroSavedHostsAndSingleLabelHost|PreviewMatchesFilterAndEnterRules|HostsPageEmptyStateConnectAndRedaction|LongTargetEllipsisInNarrowContainers|RespectsGroupAfterProtocolOverride|ChinesePlaceholderFits)|TestIndependentGlobalLoginFormFollowsLanguage|TestGlobalLoginFormFollowsLanguage|TestGlobalLoginAndSnippetBindingPersist|TestLanguageSwitchPropagatesToOpenAndNewWindows|TestLocalAuditGlobalLoginLiveLocale|TestExtraLocaleOpaqueAndVisible|TestTransferRootValidationErrorUsesSelectedLanguage|TestMCPTransferPathFormErrors|TestMCPTransferPathFormsPreserveHomeRelativeSettings|TestMCPAgentTransferDuplicateEditRetainsFormAndSetting|TestMCPAgentTransferAliasesAcrossEntryAndPicker|TestMCPAgentTransferRemoveRevokesSavedAliases|TestValidateTransferRoots.*|TestReviewMCPDesktopTransferPickerLocale|TestXftpImportWarningLocale|TestXftpAllFailedDirectImportControl|TestXftpPartialImportLocalizesWarnings|TestXftpImportPreservesProtocolsAndSkipsDuplicates|TestMCPHostScopeCopy|TestMCPHostAccessRemainsReachableInNarrowSettings|TestMCPTransferDirectorySitsWithinHTTPSettings|TestAgentFTPPickerAndProtocolChange|TestAISettingsMCP)$' ./internal/workbench
go test -mod=readonly -p 1 -count=1 -v -timeout=90s ./internal/sessionimport ./internal/i18n
GOOS=js GOARCH=wasm go test -mod=readonly -p 1 -count=1 -v -timeout=90s -exec "$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./internal/i18n
```

Переменные окружения: `GOTOOLCHAIN=local GOTELEMETRY=off GOWORK=off GOPROXY=off GOMAXPROCS=1 GOGC=35 GOMEMLIMIT=800MiB`, отдельный каталог сборки на диске, временные HOME/XDG-каталоги, без DISPLAY/WAYLAND_DISPLAY; зависимости уже в кеше. Сборка последовательная.

SHA-256 девяти дополнительных неизменённых тестовых файлов (прежние независимые проверки, копии в новом материале не дублирую):

| Файл | SHA-256 |
|---|---|
| quick_connect_ssh_help_review_test.go | `de0304e235fc08aeddb16cee448f4080d66adeeb03fcde174ba12690505e7d07` |
| global_login_locale_test.go | `fe62d21fa8266400a72ddeae4aff3f9da750e255122a68b6725b883122d445cc` |
| zz_locale_preflight_test.go | `5f88bca3e3ccd91c2837004d1075cc7c428a1b9b0c8603df226790f431441a7d` |
| zz_locale_opaque_test.go | `5881552920ed93ca2926395fbcd58241ea894f65b7019bb86ce8940ae94f0e05` |
| ai_mcp_transfer_validation_locale_test.go | `4a242404b2f89ef5cdc901c7486ff93dde9334f356409777f55641910a23a914` |
| mcp_transfer_picker_review_test.go | `c4b28e5a1e0c3f53785aa6a1344fbacf73edea92a88250ab9146f48b483db552` |
| xftp_warning_locale_test.go | `963590fc0947fb18c80979d5f1f47faf58744afba6a0461ee1819dd878b5333d` |
| internal/sessionimport/xftp_warning_detail_test.go | `21f0c6315a38111cb7853eef9306b6137631eb7ca0d39efd3e4a833574939575` |
| mcp_host_scope_copy_test.go | `aa6fc360611389ac3868dde51018ef2379f7955ea13ab2d3db6545db94203f18` |

Все файлы, кроме явно указанного sessionimport, находятся в internal/workbench. Подробные сценарии и исходные материалы указаны в [прежнем обзоре PR](https://github.com/Omnividente/motty/blob/dba1a829e1cf696e76ca0cb8efbc5a1f96397f1b/reviews/OMP-ADAPTATIONS-2026-12-28/verification.md).

## 2. Независимая проверка компоновки MCP после объединения

Отдельный прогон на Motty [`738469796f4568d80bf59c787e97eb3c79306e7f`](https://github.com/t8y2/motty/commit/738469796f4568d80bf59c787e97eb3c79306e7f), дерево `77a82e76b6720e9b85170652c649092545c60e73`, та же Viva. Повторил [ранее проверенную компоновку](https://github.com/Omnividente/motty/tree/965bd02e1378d36bc88a6e71e7a6ff4329bf0e31/reviews/UP-MCP-SETTINGS-LAYOUT-CROP-4f1d8dff), добавил проверку **полной видимости новых предупреждений #4422**, включая последовательность строк, размеры текста, положение, область отсечения и реальные доступные цели нажатия.

| EN/RU, ширина × высота, scale 1 | Строки: HTTP-подпись / HTTP-предупреждение / stdio-предупреждение |
|---|---|
| EN 1400 × 2800 | 1 / 3 / 2 |
| EN 760 × 2800 | 2 / 5 / 5 |
| RU 1400 × 2800 | 2 / 3 / 3 |
| RU 760 × 2800 | 3 / 7 / 6 |

Строгая проверка прошла 4/4: полные тексты, заголовок/счётчик хостов, шесть вариантов разрешений, три варианта области доступа и метка выбора хоста в пределах доступной геометрии, с правильным выбранным состоянием. При узкой RU ширине максимальные измеренные строки предупреждений HTTP 331,84/335 и stdio 325,05/335. Нажатие фактической кнопки выбора открыло список с одним отмеченным синтетическим хостом; закрытие вернуло форму без изменения выдачи разрешений или режима. Нет реальных подключений или запуска HTTP-службы. Высота 2800 выбрана для измерения всей области; не утверждаю, что все строки всегда одновременно видны без прокрутки в другом окне.

Весь отдельный прогон: 8/8 основных + 92/92 вложенных, код 0. В том числе прежнее наблюдение 4/4, строгий тест 4/4, четыре локали × три протокола × два транспорта с 24+24 проверками семантики предупреждений, пять штатных контролей. Независимость этого отдельного прогона от совместного теста выше означает, что их числа не следует объединять в число уникальных тестов. В диалоге подтверждения проверен только текст до sudo, без подтверждения выбора; полная геометрия и подвал диалога не проверялись.

```sh
go test -mod=readonly -p 1 -count=1 -v -timeout=90s -run '^(TestMCPPermissionLayoutObservation|TestMCPIntegratedWarningsLayout|TestMCPHostScopeCopy|TestMCPHostAccessRemainsReachableInNarrowSettings|TestMCPTransferDirectorySitsWithinHTTPSettings|TestSettingsChoicesFitTheirLabels|TestSettingsChoiceReflowsAndKeepsSelection|TestAgentHostsDialogPicksHosts)$' ./internal/workbench
```

Окружение: `GOTOOLCHAIN=local GOTELEMETRY=off GOWORK=off GOPROXY=off GOMAXPROCS=1 GOGC=25 GOMEMLIMIT=750MiB`, временные HOME/XDG и каталог для синтетических снимков `MOTTY_LAYOUT_OUT`, без DISPLAY/WAYLAND_DISPLAY/SSH_AUTH_SOCK/MOTTY_LANG. Имена и SHA-256 дополнительных фикстур: `zz_mcp_layout_observation_test.go` — `3e7502710d520f7f8b738694ec95afcb84a1a97ebe63837356479ecdbb9b460b`, `zz_mcp_integrated_layout_test.go` — `05833082332d17a034d126f3f338cb37d76fbb319693b569eb4a889ad4e2c623`, `zz_mcp_host_scope_copy_test.go` — `aa6fc360611389ac3868dde51018ef2379f7955ea13ab2d3db6545db94203f18`.

Новые полные синтетические снимки строгой и прежней проверок попарно совпали побайтово; не вкладываю изображения в это дополнение. SHA-256: EN1400 `454c82711bee62ba17a0422770a58b307ac977e085a95433ad61ecc9e0278535`; EN760 `9c16740229372f9cdfe8a6788eda75ee0ebcde6be18ba3a6b623e2643ab6a41d`; RU1400 `5e6225c6f80b4685259aca7799ea3c432de253472387f40edbc75700882331d3`; RU760 `31a3db6d419c1095a140882825da1314ee6e4822a006d45d3f02c9ec85db1399`. Точная проверка измерений — в полной секции строгого теста в выборке ниже, не заявление обо всех ширинах, масштабах и платформах.

## Журналы и границы результата

| Прогон | SHA-256 оригинала / объём | Материал в этом дополнении |
|---|---|---|
| Workbench 9523 | `53ada6a7e83b01495e44857fc2dbe5de05527a997834527ea660887f5c2d9ddc` / 88198 B | [Выбранные неизменённые строки с исходными номерами](logs/workbench-excerpts.log), не полный оригинал (в оригинале есть абсолютные временные пути фикстур) |
| Парсер и нативный каталог | `a538e34693eb9ed3d44dc1803c64dd70c2f46715617449bc2bf4208c890ecee2` / 12177 B | [Полный журнал](logs/parser-catalog.log) |
| Каталог JS/WASM | `338ebdd88960e567c4c1311d73187725ea374b2e31cb6fceb427243c050d58ed` / 1367 B | [Полный журнал](logs/wasm-catalog.log) |
| Компоновка 738 | `3bb10c54358574493ee243e25da8b3dd1605adbafe26b0d97487a988c595b607` / 68302 B | [Выбранные неизменённые строки с полной секцией строгого теста](logs/layout-excerpts.log), не полный оригинал (ограничен объём передачи) |

После совместного прогона официальный main продвинулся до `b3cef8b23dfbc36d03a53cc8e5ad3aa925cc1f03` (дерево `5e9bc66a512623f7a3db9cea1ff7aeb036511dd3`). Статическая сверка: относительно 9523 изменены только paint.go (однопиксельный разделитель заголовка только в Settings) и settings_layout_test.go, CI-пин Viva прежний. Не заявляю повторного выполнения на b3. Перед передачей main продвинулся до `41f9905694ac13864a490b0a875c7b261a8faab4` (дерево `a44fbef09c0e66d94205ffbed66e98d5484c4b89`): семь файлов AI/MCP изменены в области повторного подключения завершившихся сеансов SSH, без изменения каталогов, проверенных форм или CI-пина Viva; это статическая сверка, не проверка выполнения новой логики.

Официальные полные Linux CI до и после объединения завершались ошибкой неустановленной причины, поэтому этот целевой успешный прогон не равнозначен зелёному CI или готовности релиза. Последний опубликованный [v0.5.15](https://github.com/t8y2/motty/releases/tag/v0.5.15) ещё не включает эти пять интеграций; готовые пакеты не запускались. Не выполнялись полный race, настоящий браузер, физическая GUI-проверка, реальные службы/хосты или операции с ACL. Статус материала здесь не меняется; не заявляю RELEASED.

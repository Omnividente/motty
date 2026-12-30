# Как повторить

Используйте временный каталог, Git, Go 1.26.12, Linux amd64 со штатными зависимостями сборки. Каждый тег проверяйте в отдельной паре соседних каталогов `motty/` и `viva/`: в первом checkout официального тега, во втором — точного **release** SHA Viva из README. Сопоставьте фактические `git rev-parse HEAD` обоих checkout с таблицей. Теговый go.mod указывает на `../viva`. Нужны разрешения на loopback для локального тестового SSH/SFTP-сервера; внешние подключения во время сценариев не нужны. Настоящие серверы, профили, резервные копии или ключи не задавайте.

На .16 и .20 из каталога motty, до применения тестового diff:

```sh
go test -p=1 -count=1 -v -run '^Test(InitialDownloadStagesShareOneReplacement|InitialRecoveryGetsNoSecondReplacement|InitialRecoveryRequiresLiveSSH|CanceledInitialOpenDoesNotReplaceTheSubsystem|InitialOpenRecoveryChecksThePlannedFile|DirectoryDownloadDoesNotReplaceALostSubsystem)$' ./internal/sftpclient
go test -p=1 -count=1 -v -run '^Test(ConversationsUnicodeSearch|SearchEscaping)$' ./internal/ai/store
```

Применить `fixtures/schedule.patch` только к тестовому checkout: изменение порядка запуска, прежние проверки без послаблений. Затем:

```sh
go test -p=1 -count=5 -v -run '^TestDownloadsAndAListingOpenBesideEachOther$/^the_server_allows_one_channel_at_a_time$' ./internal/sftpclient
```

Скопировать `fixtures/zz_history_case_parity_test.go` и `fixtures/sftp_items_locale_observation_test.go` в `internal/workbench/` на .16 и .20. В первом тесте исходная синтетическая [матрица глобального поиска](https://github.com/Omnividente/motty/tree/5fccc61eb8c401a21dc93c90cfb4595e3490351d/findings/UP-AI-HISTORY-UNICODE-SEARCH-CASE). Второй — адаптация [исходного наблюдения встроенной панели](https://github.com/Omnividente/motty/tree/5fccc61eb8c401a21dc93c90cfb4595e3490351d/findings/UP-SFTP-ITEM-COUNT-LOCALE): явные требования к языку и выбранной строке; запрашиваются только режимы embedded-list/embedded-selected.

```sh
go test -p=1 -count=1 -v -run '^Test(AIHistoryCaseParitySynthetic|AIHistorySearchFindsOlderMessagesAndLiveConversations|AIHistorySearchMatchesSavedAndLiveCyrillicCaseInsensitively|SFTPPanelCountLocale|SFTPPanelCountAfterSave|SFTPItemsLocaleObservation)$' ./internal/workbench
```

Отдельно на .10 и .20:

```sh
go test -p=1 -count=1 -race -v -run '^Test(CloseBeforeConnectSkipsDial|CloseDuringDial|CloseInterruptsHandshake|CloseStopsAutoReconnect|EGFXSenderCannotFollowReconnect|OpenCancellation)$' ./internal/rdpcore ./internal/desktop/rdp
go test -p=1 -count=3 -race -v -run '^TestEGFXPendingAckOnReusedChannel$' ./internal/rdpcore
```

Исходный тест Quick Connect не запускайте против адреса локальной сети. В приложенном изолированном варианте выберите только `selected_RDP`; используется `rdp.invalid` и функциональный параметр DialDirect, который не отправляет сетевой запрос. Не считать его точным исходным воспроизведением: поведение реального TCP и расписание ОС отличаются.

```sh
# Только после копирования fixtures/zz_review_quickconnect_isolated_test.go в internal/workbench/
go test -p=1 -count=1 -race -v -run '^TestReviewQuickConnectIsolatedCancellation$/^selected_RDP$' ./internal/workbench
```

`logs/` содержит выбранные неизменённые строки фактических прогонов без путей профиля, системных журналов, секретов или приватных адресов. Название начинается с младшего номера тега. Повторять стоит при смене Motty или release-пина Viva.

# Повторение

Использовать отдельные чистые копии Motty с коммитами `fd99b06ad151f2ade082f9fb27ebffa6f68b18e1` и `2e909410d4b122b338466d363d3681a30e16411f` и соседнюю копию Viva на `cdacfcd19221c901b1e3ef12800f5f3042daf29d`, как предписывает замена зависимости в go.mod. Никаких пользовательских профилей для тестов каталогов не требуется. Скопировать один и тот же `fixtures/zz_review_ru_terms_catalog_test.go` в internal/i18n обеих копий. Выполнить под Go 1.26.12 при заранее доступных зависимостях:

```sh
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMAXPROCS=1 go test -p=1 -count=1 -v ./internal/i18n
```

Ожидаемо код завершения 1 на исходной ревизии (ровно три группы новых проверок текста), 0 на кандидате. Все 14 штатных тестов проходят в обоих случаях. Отдельная проверка формата количества использует целые 1 и 2; не используется ни один реальный секрет.

Отдельно поместить идентичный `fixtures/zz_review_ru_terms_vault_test.go` в internal/vault обеих копий, затем выполнить:

```sh
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMAXPROCS=1 go test -p=1 -count=1 -v -run '^TestReviewRUSettingsTerminologyVaultCount$' ./internal/vault
```

Оба прогона успешно завершились; тест использует `openVault` с t.TempDir и `memoryKeystore`.

Для фактической отрисовки скопировать `fixtures/zz_review_ru_terms_ui_test.go` в internal/workbench копии кандидата и выполнить:

```sh
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMAXPROCS=1 GOGC=20 GOMEMLIMIT=1800MiB go test -p=1 -count=1 -v -run '^(TestReviewRUSettingsTerminologyUI|TestAISettingsHintsFollowLiveValues|TestSettingsCategoriesWithSubPagesShowOneAtATime)$' ./internal/workbench
```

Ожидаемо код завершения 0; шесть сценариев и два соседних штатных теста. Нативный прогон исходной ревизии в этом пакете не заявлен.

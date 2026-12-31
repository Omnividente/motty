# Проверка на исходниках

В двух чистых изолированных каталогах Motty, поочерёдно на `fd99b06ad151f2ade082f9fb27ebffa6f68b18e1` и `92e0d8de9a9da923f84151c91aa35b8ab51b42a4`, поместить четыре файла из `tests/` в `internal/workbench/`. Деревья Git исходников до добавления тестов: `1b6c2a386d618f50da80588fc02f7899fbfd3832` и `fae37fc918b6e25b2a69c5f45753251198809558`. Для каждой копии `../viva` должен указывать на чистый checkout ревизии CI `cdacfcd19221c901b1e3ef12800f5f3042daf29d` (дерево `900c671e82122af0fc5737f1376d4759cfd5b91b`). Использован Go 1.26.12 linux/amd64, подготовленные зависимости и последовательные тесты:

```sh
export GOMAXPROCS=1 GOGC=20 GOMEMLIMIT=1800MiB GOTOOLCHAIN=local
export GOPROXY=off GOSUMDB=off CGO_ENABLED=1
go test -vet=off -p=1 -count=1 -v -run '^(TestReviewSavedHostFilterCopy|TestReviewSavedHostFilterEmptyGeometry|TestReviewSavedHostFilterEmptyScope|TestReviewSavedHostFilterPendingShell|TestHostsPanelConnectedOnly.*|TestRevealHostInHostsPanelClearsConnectedOnly)$' ./internal/workbench
go test -p=1 -count=1 -v ./internal/i18n
```

Команды запускают отдельно даже после ожидаемого несовпадения старых подписей в базе. Фикстура вводит строку поиска событиями интерфейса. Очистка текста и выбор/сброс протокола в дополнительном сценарии задаются напрямую в модели, затем проверяются фактические строки списка и результат `Paint`. Инфраструктура `newWorld` подменяет транспорт объектом в памяти. Проверка не вводит команд в работающую SSH-сессию и не требует пользовательского профиля.

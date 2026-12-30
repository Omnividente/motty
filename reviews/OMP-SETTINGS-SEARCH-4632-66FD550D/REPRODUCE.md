# Как повторить

Используйте временный каталог, Git, Go 1.26.12 и Linux amd64. В соседних `motty/` и `viva/` checkout точные SHA `66fd550d518d7daae61473950f80f3eefe0c136a` и `cdacfcd19221c901b1e3ef12800f5f3042daf29d`; теговый `go.mod` указывает `../viva`. Сверьте фактические ревизии и деревья с README. Тестовые файлы из `tests/` скопируйте в `motty/internal/workbench/`; они добавлены только в тестовый checkout. Параметры профиля, кейсы языка и размера, синтетические режимы находятся в фикстурах. Не запускайте подключение к реальному хосту/службе, не используйте собственные сохранённые профили.

При ограниченной памяти задайте временный каталог на диске (не tmpfs), например `GOTMPDIR` и `TMPDIR` на новый временный рабочий каталог, и ограничьте параллелизм:

```sh
export GOMAXPROCS=1 GOGC=20 GOMEMLIMIT=1800MiB GOTOOLCHAIN=local
# После получения зависимостей выключите их сетевое получение для повторного прогона:
export GOPROXY=off GOSUMDB=off
go test -p=1 -count=1 -v -run '^Test(ReviewOMPSettingsAliasMatrix|ReviewOMPSettingsMCPAliasesHints|Review4245SearchUI|ModuleDefaultsLocalizedSearchCompatibility|SettingsSearchFormerRussianLabels|SettingsSearchOldLabelsAndTabMode|SettingsSearchEnterOpensTheRowsItNowFinds|SettingsSearchFindsEveryRowThePagesPaint)$' ./internal/workbench
go test -p=1 -count=1 -v -run '^TestAISettingsHintsFollowLiveValues$' ./internal/workbench
```

Оба повтора были выполнены с указанными ограничениями памяти, после того как первая сборка при двух процессорах была убита компилятором. В `RUNS.tsv` зафиксированы действительные коды завершения и SHA-256 полного исходного вывода, в `logs/` только неизменённые выбранные строки из соответствующих прогонов. Для публикации из успешных прогонов удалены повторяющиеся строки запуска штатных тестов `=== RUN`; сохранены метки языка и размера, все 168 результатов матрицы, сообщения проверок и строки завершения. Исходные SHA-256 и коды возврата не менялись, число выбранных строк обновлено. Строки `ALIAS ... opened=false` при `index=-1` — зафиксированное отсутствие старого нерусского результата в исследовательской матрице, не успешный результат поиска. Для доказательства новой регрессии по этим строкам нужен отдельный парный прогон идентичной фикстуры на прежней и новой ревизиях. `index` в журнале начинается с нуля.

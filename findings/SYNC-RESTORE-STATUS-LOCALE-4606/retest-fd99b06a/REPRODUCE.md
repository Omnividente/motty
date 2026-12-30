# Как повторить на fd99b06a

Используйте одноразовые соседние копии Motty `fd99b06ad151f2ade082f9fb27ebffa6f68b18e1` и Viva `cdacfcd19221c901b1e3ef12800f5f3042daf29d` под именами `motty/` и `viva/`, Go 1.26.12. Go-модули для воспроизведения без сети должны быть предварительно доступны в кеше. Не используйте личный профиль и настоящую облачную службу.

1. Из исторического пакета скопируйте [zz_review_sync_restore_locale_test.go](../tests/zz_review_sync_restore_locale_test.go) в `motty/internal/workbench/` неизменным. Из текущего приложения к отчёту скопируйте [zz_review_sync_target_epoch_test.go](tests/zz_review_sync_target_epoch_test.go) в тот же каталог. Второй файл использует блокирующий HTTP-транспорт из первого.
2. Из каталога `motty/` выполните:

```sh
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
go test -p=1 -count=1 -v -run '^TestReviewSync(RestoreFailureLanguage|TargetFailureIsolation)$' ./internal/workbench
go test -p=1 -count=1 -v -run '^(TestAISettingsSaveFailureKeepsWorkers|TestBackupAutoSyncSwitchDisabledUntilSyncConfigured|TestSyncRunningShowsProgressOnSettingsPage|TestSyncRestoreShowsApplyFailureOnSettingsPage|TestSyncTargetChangeCancelsOldWindowWorkAndRejectsOldProgress)$/^unsupported_backup$' ./internal/workbench
```

3. В отдельной чистой копии тех же версий скопируйте оба теста, примените [candidate-fd99b06a.patch](candidate-fd99b06a.patch) обычным `git apply` и повторите ровно те же команды.

Сценарий A→B начинается с сохранения двух вымышленных конфигураций в одноразовом профиле. Проверяется программное завершение загрузки (из памяти), а не соединение со службой. Новая проверка включает только категорию заметок, поскольку вспомогательный штатный конструктор по умолчанию исключает все категории. Иначе отказ произошёл бы раньше проверяемой ветки версии. Вызов переключения проходит через тот же commitSyncTargets и конфликт старого писателя, что и в штатном тесте; это не нажатие кнопки подключения на реальном сервере. Обе копии работают в ручном режиме, перехватчик отклоняет попытку HTTP перед обращением к сети. Исторический тест отдельно проверяет смену языка штатным элементом настроек во втором окне.

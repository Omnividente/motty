# Motty Terminal RU: проверка сборки и совместимости для OMP

**COMPAT-2026-12-26 / READY_FOR_OMP.** Исторический отчёт совместимости (приоритет: границы приёмки дистрибутива). Публичная копия для передачи: 2026-12-26 08:33 UTC. Текущие статусы и связанные материалы: [STATUS.md](../STATUS.md), [INDEX.md](../INDEX.md).

26 декабря 2026 г. • Отдельный облачный Linux/amd64, временные профили и синтетические данные. **Полная приёмка не подтверждена.** В этом направлении не найдено доказанного дефекта русификации, требующего PR. В ходе именно проверки совместимости исходники продукта и рабочие ветки GitHub не менялись.

## Что сравнивалось

| Снимок | RU, точный SHA | Чистая база, точный SHA |
|---|---|---|
| [Совместная ветка #4212](https://github.com/t8y2/motty/pull/4212) | `c65bef9a385e9e210c1684f76d74150c8182af9c` | `f707faed24732484bf6bb3cb3bcfa1a675f764d3` (общий предок) |
| [Stable](https://github.com/Omnividente/motty/tree/54e7f4ae36a1cd5e479637b33e7084a2ba69cc6c) | `54e7f4ae36a1cd5e479637b33e7084a2ba69cc6c` | `89eee9e1c6f4d63befab64857466b70a5ac6e4e2` (v0.5.9) |

Текущий upstream/main при фиксации: `3a9b915463e3bfce07ccdd863c7099eaab32a1ea`, это не исходная база #4212. Все четыре дерева имеют одинаковые go.mod/go.sum. Go `1.26.11 linux/amd64`; SHA-256 исходного архива Go проверен: `9849f4e04ee35303714e34fbc3ac8ab44ea3e448a95aa182f91e3b9b79c710ec`. Соседний `../viva` на всех четырёх: `78261eeb053c2611a2fbbe61900691ad755a7dc0`. Во время тестов `GOTOOLCHAIN=local`, `GOPROXY=off`.

## Собственные результаты

| Проверка | Где | Результат |
|---|---|---|
| `test -z "$(gofmt -l .)"`; `make audit`; `go test ./internal/i18n -count=1` | Все четыре SHA | Успех |
| `go test -count=1 -json ./internal/i18n ./internal/appconfig ./internal/datadir ./internal/configstore ./internal/selfupdate` | Все четыре SHA | По 155 тестов/подтестов прошли на RU, по 154 на чистых базах. На каждом SHA ещё 2 штатных платформенных пропуска: настоящий Windows installer directory и macOS bundle. `appconfig` без тестов. Есть фикстуры portable-профилей и обновлений. |
| `go test -race ./internal/i18n -count=1`; `(cd third_party/golang.org/x/crypto && go test ./ssh -count=1)` | Обе RU | Успех. Это целевой, а не полный `-race`. |
| `go test -count=1 -json ./tools/checkbuild ./tools/portablezip ./tools/packages` | Обе RU | По 22 теста/подтеста, без пропусков. Фикстуры архивов, программ и шаблонов; не дистрибутив Terminal RU. |
| `go vet` для пяти `./internal/...` и трёх `./tools/...` из строк выше | Обе RU | Успех, без вывода. |
| `go test -c -o "$OUT/stable-workbench.test" ./internal/workbench` | Чистое дерево `ru-stable` | Успех, без подмены файлов. Для сборки `GOFLAGS=-p=1 GOMAXPROCS=1 GOGC=25 GOMEMLIMIT=2GiB`. SHA-256 локального тестового бинарника `989e3600d6f8bf8aa4e17a74ab3da316cdf31eac26a6d5d5dafbc339af5c9aea`. |
| `MOTTY_SETTINGS_ROUNDTRIP=1 "$BIN" -test.count=1 -test.run='^TestAISettingsRoundTrip$/^language$'` | Обе RU | Обе фикстуры `en → zh-CN`: изменение подтверждено, сохранено на диск и прочитано заново. Это не `ru → …` и не физический UI. Для #4212 использован бинарник с дополнительным диагностическим тестом D-01; он не запускался. |

**Полный пакет `internal/workbench`, stable.** Из `internal/workbench` запущен один и тот же неизменённый штатный бинарник с `-test.count=1 -test.timeout=15m -test.v`, `GOMAXPROCS=2`, без фильтров. Сначала длинные изолированные TMPDIR/HOME, затем короткие отдельные TMPDIR/HOME.

| Путь | Прошли | Штатно пропущены | Упали | Итог процесса |
|---|---:|---:|---:|---|
| Длинный изолированный каталог | 3 086 | 7 | 3 | exit 1 |
| Короткий каталог (`mktemp -d /tmp/mq.XXXXXX`, внутри `t/` и `h/`) | 3 087 | 7 | 2 | exit 1 |

Числа включают родительские тесты и подтесты из `-test.v`, это не число независимых сценариев. В коротком прогоне: 2 070 верхнеуровневых PASS, 4 верхнеуровневых SKIP, 2 верхнеуровневых FAIL. Штатные SKIP включают неактуальную ОС и opt-in сценарии. SHA-256 исходных журналов двух полных запусков (длинный/короткий): `23aab1f7aa778d1df23b8a32d894d36c3857828240d6b65eeeb63c6d292e369e` / `ebd0a194ebeb6c9a48e339a91619fd475f541f56041aecee8363a18da9a6e03e`.

Выделенные контрольные прогоны:

- `TestDownloadBatchEarlyFailure` прошёл сам по себе с коротким путём. Эта проверка ищет на холсте в том числе полный текст локального пути; первоначальный сбой нельзя выдавать за потерю файла или дефект русского перевода.
- `TestVaultSSHAgentIsOffByDefaultAndCanBeEnabledForTheRun` и `TestVaultSSHAgentStopsWhenWorkbenchCloses` не прошли и с коротким путём. На **той же чистой v0.5.9 и ru-stable** `go test -count=1 -v -run='^TestServiceUnixSocketPermissions$' ./internal/sshagent` вернул одинаковое `listen unix …: socket: operation not permitted`. Путь был коротким. Независимая попытка создать новый пустой `AF_UNIX/SOCK_STREAM` дала `EPERM` ещё до bind. Соответствующие тесты и backend Unix-сокета не менялись между этими SHA. Не отключали проверки и не обходили ограничение.

## Внешние свидетельства и непроверенное

- Штатный GitHub CI [#4212, точный head](https://github.com/Omnividente/motty/actions/runs/51910746951) и [stable, точный head](https://github.com/Omnividente/motty/actions/runs/51910747248): Linux, Windows и Format and vet успешны. Контрольные [f707faed](https://github.com/t8y2/motty/actions/runs/51909049990) и [v0.5.9](https://github.com/t8y2/motty/actions/runs/51906246121). [Workflow](https://github.com/Omnividente/motty/blob/54e7f4ae36a1cd5e479637b33e7084a2ba69cc6c/.github/workflows/tests.yml) включает `go vet ./...`, `go vet -tags dev ./internal/workbench`, Go-тесты и отдельное vendored SSH; `make test-dev` и полный `-race` не входят в обычный CI.
- [Сборка portable-архивов CI](https://github.com/Omnividente/motty/actions/runs/51910750023): success, artifact `17897267600`, 57 841 410 байт. SHA-256 **в метаданных** `bc94e9f7e2ec9076e852bdbfc6df0491d5221d02b5d6a948e332ef666ca1b464`. Auth-required download вернул HTTP 401; это не проверка содержимого скачанного файла и не публичный релиз. При проверке публичный Releases API форка не показал релизов. Локальный `bash tools/build-ru.sh 54e7f4ae36a1cd5e479637b33e7084a2ba69cc6c ru-v0.5.9-r1` прошёл верификацию модулей, но сборка архива была прервана, чтобы не конкурировать за память. Архивов локально не проверяли.
- Собственная первая попытка сборки `go build -o "$OUT/joint-motty" ./cmd/motty` под конкурентной нагрузкой: `compile: signal: killed` на `internal/workbench`. Успешная отдельная компиляция штатного `workbench.test` на stable не означает успешную локальную сборку приложений на обеих ОС. Полные `go vet ./...`, dev-vet, `go test ./... -timeout 15m`, `make test-dev` и `go test -race ./... -timeout 25m` локально целиком **не подтверждены**; на облаке нет `mosh` и не открываются Unix-сокеты. Xvfb не смог создать локальный сокет. Из этого прогона нельзя заключить, что нативный UI, физический DPI, установщик или запуск из распакованных архивов работают.

**Дальше для OMP:** на Linux с поддержкой Unix-сокетов и `mosh` выполнить [полный перечень приёмки](https://github.com/Omnividente/motty/blob/54e7f4ae36a1cd5e479637b33e7084a2ba69cc6c/MAINTAINING_RU.md) при штатных пинах, проверить хеши реально полученных архивов, затем проверить запуск каждого на своей ОС с одноразовым профилем. Сравнить регрессии с соответствующим чистым SHA, не смешивать совместную и stable-ветки. Это пакет для передачи, а не утверждение об одобрении OMP.

Для публичной передачи оставлены агрегированные результаты, диагностические сообщения общего характера и проверяемые контрольные SHA. Исполняемые файлы, необработанные полные журналы workbench, приватные абсолютные пути, архивы CI и кэши не включены. Хеши этих артефактов в отчёте — отпечатки исходной проверки, а не утверждение, что сами файлы опубликованы или скачаны. Шаблон временного каталога и переменные в приведённых командах не содержат фактически использованных личных путей.

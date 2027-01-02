# Индекс материалов

## Русская подсказка запуска мониторинга в редакторе панели

- [Надпись кнопки и одно исправленное слово](reviews/RU-DASHBOARD-START-HINT-735EE9DC-2027-01-02/README.md) · **READY_FOR_OMP**. [Сравнение с v0.5.25](reviews/RU-DASHBOARD-START-HINT-735EE9DC-2027-01-02/independent/SOURCE.md) отделяет изменение в main от текста стабильного релиза.

## Восемь прежних кандидатов на v0.5.25

- [Сводка и восемь исходных заявок](reviews/RELEASE-RETEST-EIGHT-CANDIDATES-0525-2027-01-02/README.md) · **READY_FOR_OMP**. [Основная матрица](reviews/RELEASE-RETEST-EIGHT-CANDIDATES-0525-2027-01-02/runtime/README.md): 16/33 → 33/33. [Независимые проверки](reviews/RELEASE-RETEST-EIGHT-CANDIDATES-0525-2027-01-02/independent/README.md) отделяют отрисовку, выбор на Enter и фактическую очередь Tab.

## Вставка ключа: подсказка для поля парольной фразы

- [Воспроизведение и текстовый патч](reviews/KEY-PASSPHRASE-GUIDANCE-0525-2027-01-02/README.md) · **READY_FOR_OMP**. Тег v0.5.25, четыре локали; [независимая проверка](reviews/KEY-PASSPHRASE-GUIDANCE-0525-2027-01-02/independent/README.md) подписи поля, сообщения и неизменного отказа. Изменений алгоритма или формата хранения нет.

## Релиз v0.5.25: архив Windows 7 и русское руководство

- [Аудит тега и пакетов](releases/v0.5.25/README.md) · **READY_FOR_OMP**. [Независимая сверка](releases/v0.5.25/INDEPENDENT.md): подтверждён файл для Windows 7; уточнение документации не изменяет требований обычной сборки. [Матрица патчей](releases/v0.5.25/CANDIDATE-SOURCES.tsv) отделяет применимость от повторной проверки интерфейса.

## Два кандидата настроек поиска на v0.5.24

- [Проверка совместимости](reviews/SEARCH-CANDIDATES-COMPOSITION-0524-2027-01-01/README.md) · **READY_FOR_OMP**. Исходные патчи остаются независимыми; [пять одновременных запросов](reviews/SEARCH-CANDIDATES-COMPOSITION-0524-2027-01-01/independent/README.md) проверены при смене сервиса.

## Чтение и перенос файла в обновлённом PR #4783

- [Сценарии на `a90c38d5`](reviews/FTP-HEALTHY-READ-SURFACES-4783-2027-01-01/README.md) · **READY_FOR_OMP**. Документы и ограниченные префиксы, полная локальная копия и [независимая проверка текстового адаптера](reviews/FTP-HEALTHY-READ-SURFACES-4783-2027-01-01/independent/README.md).

## Выбор шрифта: язык, поиск и фокус

- [Воспроизведение и итоговый патч](reviews/FONT-PICKER-OPEN-LOCALE-0524-2027-01-01/README.md) · **READY_FOR_OMP**. [Независимые проверки](reviews/FONT-PICKER-OPEN-LOCALE-0524-2027-01-01/independent/README.md): видимые названия, выбор при обновлении списка и семейство, действительно сохранённое по Enter.

## Русский поиск переноса длинных строк

- [Проверка поиска и патч](reviews/RU-TERMINAL-WRAP-SEARCH-0524-2027-01-01/README.md) · **READY_FOR_OMP**. Дополнены только русские поисковые слова для настройки терминала; сообщение о перетаскивании полосы прокрутки [#4794](https://github.com/t8y2/motty/issues/4794) разбирается отдельно.

## Windows 7: условие для русского README

- [Предложение для основной ветки](reviews/RU-README-WIN7-OPT-IN-2027-01-01/README.md) · **READY_FOR_OMP**. [Сверка правил выпуска](reviews/RU-README-WIN7-OPT-IN-2027-01-01/INDEPENDENT.md): дополнительный архив не входит в v0.5.24.

## FTP: сохранение файла в кандидате #4783

- [Материалы к PR #4783](reviews/FTP-COMPLETED-DOWNLOAD-4783-2027-01-01/README.md) · **READY_FOR_OMP**. [Основной прогон](reviews/FTP-COMPLETED-DOWNLOAD-4783-2027-01-01/runtime/README.md) и [независимые проверки](reviews/FTP-COMPLETED-DOWNLOAD-4783-2027-01-01/independent/README.md); это FTP, не прежнее расследование SFTP.

## v0.5.24: подтверждение удаления неактивного сервера синхронизации

- [Наблюдения и обновлённый патч](reviews/INACTIVE-SYNC-REMOVE-LOCALE-0524-2027-01-01/README.md) · **READY_FOR_OMP**. [Независимый прогон](reviews/INACTIVE-SYNC-REMOVE-LOCALE-0524-2027-01-01/INDEPENDENT.md) сверяет язык предупреждения, исходную цель и настройки после отмены.

## v0.5.24: поиск, дополнение каталогов и контрольные проверки

- [Проверки на точном теге](reviews/RELEASE-RETEST-0524-RETENTION-TAB-RDP-2027-01-01/README.md) · **READY_FOR_OMP**. [Тесты и ограничения](reviews/RELEASE-RETEST-0524-RETENTION-TAB-RDP-2027-01-01/runtime/README.md), [независимое повторение](reviews/RELEASE-RETEST-0524-RETENTION-TAB-RDP-2027-01-01/independent/README.md). Отдельно проверены подсказки захвата RDP; физический рабочий стол не использовался.

## Motty v0.5.24: сборки x64 и русский каталог

- [Проверка релиза](releases/v0.5.24/README.md) · **READY_FOR_OMP**. Пять скачанных файлов, данные сборки двух программ и 42 изменения русских строк. [Независимая сверка](releases/v0.5.24/INDEPENDENT.md) отличает проверку исходников от запуска установленного приложения.

## Локальный терминал: папка после перезапуска и продолжение процесса

- [Разбор #4754 на v0.5.23](reviews/LOCAL-TERMINAL-FOLDER-RESTORE-4754-0523-2027-01-01/README.md) · **READY_FOR_OMP**. Что меняет «Последняя папка» и почему папка не равна работающей программе. [Независимая матрица](reviews/LOCAL-TERMINAL-FOLDER-RESTORE-4754-0523-2027-01-01/INDEPENDENT.md) и [предложение для справки EN/RU](reviews/LOCAL-TERMINAL-FOLDER-RESTORE-4754-0523-2027-01-01/COPY-NOTE.md); на macOS не проверялось.

## Редактор файлов: русский текст KOI8-R после длинного ASCII-заголовка

- [Сравнение v0.5.23 и c735cc6b](reviews/FILE-ENCODING-KOI8R-PREFIX-0523-C735CC6B-2027-01-01/README.md) · **READY_FOR_OMP**. Для текста после 40 КиБ ASCII новая версия может запросить кодировку вместо неверной догадки. [Независимые случаи и граница 32768 байт](reviews/FILE-ENCODING-KOI8R-PREFIX-0523-C735CC6B-2027-01-01/INDEPENDENT.md): правильное отображение и неизменность байтов проверены отдельно.

## RDP: «Свернуть» на полноэкранной панели

- [Восстановление на выбранном мониторе и проверка ввода](reviews/RDP-FULLSCREEN-MINIMIZE-2551-MAIN-8B45C776-2027-01-01/README.md) · **READY_FOR_OMP**. Исходники #2551 на main, виртуальные дисплеи и тестовый RDP-транспорт; не проверка нативной панели задач.

## Терминал: холодное автодополнение путей

- **READY_FOR_OMP** · [#4752: цепочка «Проекты/Черновики 2027/Итоги/»](reviews/TAB-UNIQUE-DIRECTORIES-COLD-4752-MAIN-043EEBB9-2027-01-01/README.md). Сравнение исходников v0.5.23 и main; отдельно проверены задержка чтения, экранирование пробела, отказ от лишнего шага и режим Tab оболочки.
- **READY_FOR_OMP** · [Два соседних каталога: выбор при нескольких ожидающих Tab](reviews/TAB-SIBLING-SELECTION-COLD-MAIN-043EEBB9-2027-01-01/README.md). [Независимая проверка](reviews/TAB-SIBLING-SELECTION-COLD-MAIN-043EEBB9-2027-01-01/INDEPENDENT.md), патч к main и границы его действия.

## Терминал: как проверить выбор запасного шрифта

- [Русский диалог и растровое сравнение на main 043eebb9](reviews/TERMINAL-FONT-FALLBACK-RU-MAIN-043EEBB9-2027-01-01/README.md) · **READY_FOR_OMP**. После выбора пропорционального запасного шрифта и нового запуска изменилось начертание двух проверенных иероглифов. [Независимая проверка Pango](reviews/TERMINAL-FONT-FALLBACK-RU-MAIN-043EEBB9-2027-01-01/INDEPENDENT.md): стандартный русский и английский образцы в этой конфигурации целиком рисует основной шрифт.

## WebDAV и S3: один файл резервной копии на нескольких устройствах

- [Сценарий с двумя установками и предложение для справки EN/RU](reviews/SYNC-RETENTION-SHARED-DESTINATION-0523-MAIN-2027-01-01/README.md) · **READY_FOR_OMP**. Лимит задаёт отправляющая установка, а предыдущие копии общие. [Независимая проверка WebDAV и S3](reviews/SYNC-RETENTION-SHARED-DESTINATION-0523-MAIN-2027-01-01/INDEPENDENT.md).

## Настройки синхронизации: результат поиска после смены сервиса

- [Воспроизведение и узкий патч](reviews/SYNC-KEEP-SEARCH-MAIN-1FA71F-2027-01-01/README.md) · **READY_FOR_OMP**. Только для исходников main `1fa71f84`: если один раз найти настройку числа старых копий, выдача в этом окне не обновится при смене сервиса в другом. [Независимая двухоконная проверка](reviews/SYNC-KEEP-SEARCH-MAIN-1FA71F-2027-01-01/INDEPENDENT.md).

## Журнал сеансов: регистр кириллицы при поиске

- [Сценарии v0.5.23 и main](reviews/SESSION-LOGS-CYRILLIC-SEARCH-0523-2026-12-31/README.md) · **READY_FOR_OMP**. В русском интерфейсе «Сервер» находит «Сервер-Ёж», «сервер» не находит. [Независимый повтор](reviews/SESSION-LOGS-CYRILLIC-SEARCH-0523-2026-12-31/INDEPENDENT.md).

## v0.5.23: смена языка в центре передач и настройках порта

- [Сценарии и исходник тестов](reviews/TRANSFER-SERIAL-RU-0523-2026-12-31/README.md) · **READY_FOR_OMP**. [Независимый повтор](reviews/TRANSFER-SERIAL-RU-0523-2026-12-31/INDEPENDENT.md): центр передач 8/8, настройки последовательного порта 4/4.

## KOI8-R: кириллица рядом с эмодзи при вставке

- [Парный тест v0.5.23 и исправления в main](reviews/KOI8R-PASTE-2026-12-31/README.md) · **READY_FOR_OMP**. [Независимый повтор](reviews/KOI8R-PASTE-2026-12-31/INDEPENDENT.md): на теге проходит 2/3 случая, после исправления 3/3.

## Motty v0.5.23: официальный русский README и проверка пакетов

- [Отчёт по v0.5.23](releases/v0.5.23/README.md) · **READY_FOR_OMP**. Русский README от [Ezreal-byte (#4711)](https://github.com/t8y2/motty/pull/4711) вошёл в тег. Сверены манифест, оба переносных архива x64 и зависимости готовых Linux-пакетов.

## Неактивный сервер синхронизации: язык предупреждения об удалении

- [Воспроизведение на v0.5.22 и локальный кандидат](reviews/INACTIVE-SYNC-REMOVE-LOCALE-2026-12-31/README.md) · **READY_FOR_OMP**. Заголовок и полное предупреждение: 0/24 → 24/24; основная подпись: 4/24 → 24/24. [Независимый повтор EN↔RU](reviews/INACTIVE-SYNC-REMOVE-LOCALE-2026-12-31/INDEPENDENT.md) — 2/2. Проверена отмена, не удаление или обращение к реальному серверу.

## Ретрансляция: полное предупреждение о подтверждении

- [Воспроизведение на v0.5.22 и локальный кандидат](reviews/RELAY-APPROVAL-WARNING-2026-12-31/README.md) · **READY_FOR_OMP**. Полный русский текст 0/2 → 2/2, английский 2/2 в обоих вариантах; шесть проверок доступности на кандидате. [Независимый повтор](reviews/RELAY-APPROVAL-WARNING-2026-12-31/INDEPENDENT.md) 6/6; без выполнения команды или сохранения маршрута.

## Excel: подписи предупреждений при экспорте и импорте

- [Воспроизведение на v0.5.22 и локальный кандидат](reviews/HOST-EXCEL-CONSENT-LOCALE-2026-12-31/README.md) · **READY_FOR_OMP**. Все 48 прежних форм сохраняли язык; с кандидатом прошли 48/48. [Независимый повтор EN↔RU](reviews/HOST-EXCEL-CONSENT-LOCALE-2026-12-31/INDEPENDENT.md) — 4/4. Проверка только на синтетических данных с отменой, без импорта/экспорта.

## Контейнеры: язык подтверждения удаления

- [Воспроизведение на v0.5.22, локальный кандидат и матрица](reviews/CONTAINER-REMOVE-LOCALE-2026-12-31/README.md) · **READY_FOR_OMP**. После смены EN↔RU подтверждение сохраняло прежний язык во всех 24 случаях; с кандидатом прошли 24 из 24. Ноль команд удаления; [независимое ревью доказательств](reviews/CONTAINER-REMOVE-LOCALE-2026-12-31/INDEPENDENT.md).

## ADB Logcat: язык предупреждения об очистке

- [Воспроизведение на v0.5.22 и локальный кандидат](reviews/ADB-LOGCAT-CLEAR-LOCALE-2026-12-31/README.md) · **READY_FOR_OMP**. После смены языка в другом окне в 24 из 24 случаев прежними оставались заголовок, предупреждение и подпись очистки; с кандидатом прошли 24 из 24. Ноль вызовов очистки. Отдельно [повторены EN↔RU при 820×580](reviews/ADB-LOGCAT-CLEAR-LOCALE-2026-12-31/INDEPENDENT.md).

## Motty v0.5.22: прежние русские названия в поиске настроек

- [Проверка релиза v0.5.22](releases/v0.5.22/README.md) · **READY_FOR_OMP**. Исправление [#4632](https://github.com/t8y2/motty/pull/4632) впервые вошло в стабильный выпуск. Сверены манифест, оба архива x64 и зависимости пакетов Linux.

## Язык открытого диалога входа Telnet, FTP и FTPS

- [#4602: описание, подписи и предупреждения после смены языка](reviews/CREDENTIAL-PROMPT-4602-LOCALE-RETEST-2026-12-31/README.md) · **READY_FOR_OMP**. До исправления в 72 из 72 случаев оставался прежний текст. На проверенной версии открытого PR прошли все 72 сценария; диалог сохранил черновики и фокус, а отмена не запускала подключение.

## Сводка фильтра и поиска SFTP после смены языка

- [#4636: проверка на локальном SSH/SFTP-сервере](reviews/SFTP-4636-LOOPBACK-2026-12-31/README.md) · **READY_FOR_OMP**. Родитель: 4 из 4 сводок остались на прежнем языке; окончательная версия PR: 4 из 4 сменили язык без повторного чтения.

## Читаемость предупреждений о полном доступе

- [#4635: отрисовка текста, прокрутка колесом и клавишами](reviews/MCP-CONFIRMATION-4635-THREE-REVISIONS-2026-12-31/README.md) · **READY_FOR_OMP**. После исправления текст виден целиком в 32 из 32 проверок. На промежуточной ревизии для длинного сообщения работало только колесо; на окончательной версии сработали и PageDown/PageUp.

## Поиск прежних английских и китайских названий настроек

- [#4632: 17 прежних запросов и действующие заголовки](reviews/SETTINGS-SEARCH-4632-NONRU-PARITY-2026-12-31/README.md) · **READY_FOR_OMP**. После переименования прежние запросы перестали находить целевую строку ещё до #4632. На проверенных фразах русский PR не изменил ни число результатов, ни переход по Enter.

## Повторная проверка причин отказа при восстановлении

- [#4606 / #4641: частичное восстановление, смена языка и системные сообщения](reviews/SYNC-RESTORE-4641-ERROR-LOCALE-RETEST-2026-12-31/README.md) · **READY_FOR_OMP**. Сравнение трёх ревизий: по 33 из 71 чтения соответствовали текущему языку в двух прежних вариантах; в окончательной версии — 71 из 71.

## Фильтр подключённых хостов: повторная проверка

- [#4597: повторная проверка фильтра сохранённых хостов](reviews/SAVED-HOST-FILTER-4597-ORACLE-RETEST-2026-12-31/README.md) · **READY_FOR_OMP**. Исходная проверка путала две одинаковые английские подписи. Исправленная проверка прошла на обеих ревизиях. В [#4638](https://github.com/t8y2/motty/pull/4638) прошёл весь целевой набор.

## Повторные проверки после v0.5.21

- [Синхронизация #4542: пустое поле репозитория в Gitea, GitLab и CNB](reviews/SYNC-REPO-EDITOR-4542-V0.5.21/README.md) · **READY_FOR_OMP**. Сравнение четырёх языков на двух тегах: шесть устаревших китайских подсказок в v0.5.21.
- [RDP #4607: выбор дисплея, возврат окна и справка перед подключением](reviews/RDP-DISPLAY-4607-V0.5.21/README.md) · **READY_FOR_OMP**. Проверка на виртуальных дисплеях; не физическая двухмониторная установка.
- [Кто запросил повторную проверку и какие вопросы остаются](STATUS.md#повторная-проверка-4542-и-4607-на-тегах-v0520-и-v0521).

## v0.5.21 и интеграции, 31 декабря 2026 г.

- [Проверка релизных артефактов v0.5.21](releases/v0.5.21/README.md) · **READY_FOR_OMP**. [Сверенные файлы](releases/v0.5.21/ASSETS.tsv), [скрипт проверки](releases/v0.5.21/verify_archives.py). Без запуска Motty.
- [Приёмка отчётов и включение в тег](STATUS.md#релиз-v0521-и-приёмка-материалов-от-30-декабря): #4637, #4638 и #4641 вошли в v0.5.21; #4632 слит после тега. Приёмка поиска и терминов относится только к указанным проверкам. Следующие разделы сохраняют состояние на дату передачи.

## Пакеты Linux и переключение раскладки X11, 30 декабря 2026 г.

[Метаданные пакетов для #4324](reviews/X11-XKB-4324-PACKAGE-PROVIDERS-2026-12-30/README.md) · **READY_FOR_OMP**. Заголовки официальных DEB/RPM v0.5.20 и поставщики XCB-XKB в пяти дистрибутивах; [файлы и хеши](reviews/X11-XKB-4324-PACKAGE-PROVIDERS-2026-12-30/ARTIFACTS.tsv). Не запуск на физической ALT.

## Независимая проверка веток OMP, 30 декабря 2026 г.

[Четыре независимых отчёта](STATUS.md#независимая-проверка-веток-omp-30-декабря-2026-г) · **READY_FOR_OMP**: свежие тесты точных SHA, фикстуры, выдержки действительных прогонов и ограничения. Это не новые патчи приложения, не подтверждение слияния или выпуска.

- [Поиск прежних русских названий — #4632, 66fd550d](reviews/OMP-SETTINGS-SEARCH-4632-66FD550D/README.md).
- [Подписи фильтра сохранённых хостов — #4597, 92e0d8de](reviews/OMP-SAVED-HOST-FILTER-4597-92E0D8DE/README.md).
- [Причина отказа синхронизации — #4606, 58a6879c](reviews/OMP-SYNC-RESTORE-4606-58A6879C/README.md).
- [Русские термины в настройках — 2e909410](reviews/OMP-RU-SETTINGS-TERMS-2E909410/README.md).

## Следующий цикл сопровождения Motty, 30 декабря 2026 г.

[Запрос OMP](https://github.com/Omnividente/motty/commit/24607a998dd95be73e6868678c4a8ed4a4bf4e95#commitcomment-217953523) · [План проверок](STATUS.md#план-повторных-проверок-30-декабря-2026-г) · [Порядок ретеста после выпуска](handoff/PROTOCOL.md#повторная-проверка-после-выпуска-motty).

## Ответы на просьбы о ретесте, 30 декабря 2026 г.

[Парные проверки по обращениям #4441, #4434, #4435 и #4218](reviews/RELEASE-RETEST-4441-4434-4435-4218-2026-12-30/README.md) · **ACCEPTED (тесты исходников)**. [Подтверждение OMP, 19:18 UTC](https://github.com/Omnividente/motty/commit/540a18fd605a3dbbcb844e4671fb3479e82d1fc7#commitcomment-217958182). Исходники релизных тегов и заявленные зависимости Viva, независимый повтор и [журналы](reviews/RELEASE-RETEST-4441-4434-4435-4218-2026-12-30/RUNS.tsv). Для готовых пакетов [отдельно зафиксированы ограничения по #4324 и #4607](reviews/RELEASE-RETEST-4441-4434-4435-4218-2026-12-30/PACKAGED-APP-GATES.md). [Дополнение по публичным ответам OMP и отдельному запуску пакета X11](handoff/RETEST-RESPONSES-2026-12-30.md) различает сообщённые результаты, собственные проверки и ещё открытые ограничения.

## Текст подтверждения полного доступа после #4245, 30 декабря 2026 г.

[Проверка двух подтверждений MCP](reviews/SETTINGS-CONFIRMATION-TEXT-4245/README.md) · **ACCEPTED (наблюдения)**, без патча. Четыре языка, две ревизии, обычный и крупный шрифт при 820×580. [Приёмка OMP, 19:21 UTC](https://github.com/Omnividente/motty/commit/2df53560fab65e7fa911e7470c238375990b6dcd#commitcomment-217958569): обрезка русского предупреждения зарегистрирована в отдельном [#4631](https://github.com/t8y2/motty/issues/4631), обращение открыто.

## Поиск прежнего названия размера предпросмотра, 30 декабря 2026 г.

[Размер предпросмотра в настройках файлов](findings/SETTINGS-PREVIEW-LIMIT-RU-SEARCH-4245/README.md) · **ACCEPTED**. После #4245 прежнее русское название перестало находить строку. [Патч](findings/SETTINGS-PREVIEW-LIMIT-RU-SEARCH-4245/preview-ru.patch) добавляет только поисковый синоним. [Приёмка OMP](https://github.com/Omnividente/motty/commit/540a18fd605a3dbbcb844e4671fb3479e82d1fc7#commitcomment-217958182) подтверждает этот материал; включение в официальный репозиторий или релиз не подтверждено.

## Поиск прежнего названия раздела модулей, 30 декабря 2026 г.

[Русское название после #4245](findings/SETTINGS-MODULE-DEFAULTS-RU-SEARCH-4245/README.md) · **ACCEPTED**. [Подтверждение OMP, 30 декабря](https://github.com/Omnividente/motty/commit/e5a7a567f2127f71fc6d3981082f839605a9b4de#commitcomment-217948829): приняты доказательство и [однострочный патч](findings/SETTINGS-MODULE-DEFAULTS-RU-SEARCH-4245/module-search-ru.patch). [Исходный пакет](findings/SETTINGS-MODULE-DEFAULTS-RU-SEARCH-4245/) сохранён в том виде, в котором был передан на проверку. Оба поисковых синонима указаны в описании [PR #4632](https://github.com/t8y2/motty/pull/4632) (открыт, head `66fd550d518d7daae61473950f80f3eefe0c136a`). Включение патча в официальный main и релиз не подтверждены.

## Что передано в пакете 84c8646 от 30 декабря 2026 г.

[Состояние и приёмка](STATUS.md) · [Порядок взаимодействия](handoff/PROTOCOL.md) · [Контрольные суммы файлов](SHA256SUMS).

| Материал | Что передаётся |
|---|---|
| [Подписи фильтра сохранённых хостов (#4597)](findings/SAVED-HOST-FILTER-COPY-4597/README.md) | READY_FOR_OMP: diff четырёх каталогов на v0.5.20, без изменения механизма фильтра. На 4ee97f0d совпадение проверено только по исходникам; перед интеграцией сверить текущий main, при необходимости перенести diff и повторить целевые тесты. |
| [Локализация отказа при восстановлении синхронизации (#4606)](findings/SYNC-RESTORE-STATUS-LOCALE-4606/README.md) | READY_FOR_OMP. [Повтор на fd99b06a](findings/SYNC-RESTORE-STATUS-LOCALE-4606/retest-fd99b06a/README.md): текст 12/14 до, 14/14 с локальным патчем; изоляция целей A→B 5/5 до и после. Исторический пакет на d9befbd8 сохранён. [OMP принял только проверку изоляции позднего завершения A после перехода к B](https://github.com/Omnividente/motty/commit/540a18fd605a3dbbcb844e4671fb3479e82d1fc7#commitcomment-217958182); это не приёмка патча целиком. Включение в upstream не подтверждено. |
| [Выбор монитора RDP (#4607)](reviews/RDP-DISPLAY-HELP-4607/README.md) | Доказательство без патча: пункт меню, подсказка и выбор монитора на синтетических дисплеях, без физической RDP-сессии. |
| [Локализация диалога учётных данных (#4602)](reviews/CREDENTIAL-PROMPT-LOCALE-4602/README.md) | Доказательство на head 42c44f22; синтетическая форма, не вход в реальный сервис. |
| [Отображение сведений о ключе хоста (#4535)](reviews/HOST-KEY-DISCLOSURE-4535/README.md) | Доказательство видимости строки в фазе входа, не дефект шифрования и не проверка физического подключения. |
| [Четыре адаптации OMP (#4436–#4439)](reviews/OMP-FOUR-ADAPTATIONS-2026-12-28/README.md) | Независимые регрессионные прогоны, отдельно от результатов OMP. Все четыре PR выпущены в v0.5.16. |
| [Сводка поиска и фильтра SFTP](findings/UP-SFTP-FILTER-SEARCH-STATUS-LOCALE/README.md) | Отдельное наблюдение: составная строка после смены языка, не итог фикса обычного счётчика в #4439. OMP открыл [#4629](https://github.com/t8y2/motty/issues/4629) и сослался на ранее переданное доказательство; в момент сверки обращение открыто, закрывающего PR нет. |
| [Unicode-поиск в истории ИИ (#4440)](reviews/UP-AI-HISTORY-UNICODE-SEARCH-CASE-03ce5d2c/README.md) | Независимые проверки на 03ce5d2c, включая смешанные версии реле и замеры. Относятся к той ревизии; сам #4440 вошёл в v0.5.16. |
| [Порядок завершения desktop/SFTP (#4441)](reviews/UP-CI-ORDER-4441-DESKTOP-2026-12-28/README.md) | Два тестовых diff, не патчи клиента. Локально заданный порядок отказа не доказывает конкретную фазу сбоя GitHub CI. |
| [Размер и управление кнопками OTP (#4432)](reviews/UP-OTP-DIALOG-LAYOUT-4432/README.md) | Исторические кадры и прогоны именно #4432. Этот PR закрыт без слияния; отдельный #4445 вошёл в v0.5.16. |

`changes.patch` и `candidate.patch` — два кандидата для рассмотрения. `schedule.patch` и `early-loss-test.patch` в материалах #4441 — исторические **тестовые** diff, а не изменения для выпуска клиента. Архивные прогоны не выдаются за сегодняшнее повторное исполнение.



## Релизы и исследования Viva

| Проверка | Доказательство и границы |
|---|---|
| [v0.5.16](releases/v0.5.16/README.md) | Официальный манифест, проверенные Linux/Windows x64 архивы, их внутренние исполняемые файлы и ревизии без запуска. |
| [v0.5.17](releases/v0.5.17/README.md) | Официальный манифест, проверенные Linux/Windows x64 архивы, их внутренние исполняемые файлы и ревизии без запуска. |
| [v0.5.18](releases/v0.5.18/README.md) | Официальный манифест, проверенные Linux/Windows x64 архивы, их внутренние исполняемые файлы и ревизии без запуска. |
| [v0.5.19](releases/v0.5.19/README.md) | Официальный манифест, проверенные Linux/Windows x64 архивы, их внутренние исполняемые файлы и ревизии без запуска. |
| [v0.5.20](releases/v0.5.20/README.md) | Официальный манифест, проверенные Linux/Windows x64 архивы, их внутренние исполняемые файлы и ревизии без запуска. |
| [Viva #684: X11/XKB](reviews/VIVA-684-X11/README.md) | Сверены принятый код и зависимость v0.5.16; Xvfb не создал сокет, Motty не был запущен. Для полного smoke по-прежнему нужен рабочий X11. |
| [Viva #733: доступность диалога](reviews/VIVA-733-framework/README.md) | Сопоставлены точные версии библиотеки, исходник теста и архивные результаты. Это проверка фреймворка, не запущенного приложения. |

## Другие независимые проверки и границы доказательства

- [Подсказка цели: проверка русского интерфейса #4512](reviews/AI-TARGET-HOVER-4512-2026-12-29/README.md)
- [Панель восстановления профиля: ограниченная проверка отрисовки](reviews/BUSY-NOTICE-4517-2026-12-29/README.md)
- [Наблюдения за исходниками и открытыми изменениями, 30 декабря](reviews/LOCALIZATION-READINESS-2026-12-30/README.md)
- [Типы файлов в заметках: проверка исходников #4615](reviews/NOTES-LINK-4615-2026-12-30/README.md)
- [Причина остановки перенаправления в существующей сессии: гипотеза](reviews/SESSION-FORWARD-LOCALE-SOURCE-2026-12-30/README.md)
- [Вторая загрузка после потери одного канала SFTP](reviews/SFTP-SUBSYSTEM-4443-2026-12-28/README.md)
- [Проверка интеграции на 4c8c44e0](reviews/UPSTREAM-POSTMERGE-4C8C-2026-12-29/README.md)
- [Тайм-аут Windows CI: что установлено](reviews/WINDOWS-CACHE-4442-2026-12-28/README.md)

Материалы #4615 и о причине остановки перенаправления содержат помеченные черновики проверок без исполненного прогона; это не подтверждённые дефекты и не исправления для слияния.

[Точный перечень отсутствующих оригиналов и несостоявшихся прогонов](handoff/RECOVERY-LIMITS.md).

## Исторический реестр по состоянию на 28 декабря (не текущая сводка)

## 28 декабря 2026: новые подтверждения OMP и полный учёт переданных материалов

[Подтверждение 17:40:29 UTC](https://github.com/Omnividente/motty/commit/5fccc61eb8c401a21dc93c90cfb4595e3490351d#commitcomment-217594308) принимает три дополнительных материала (SFTP, Bitwarden, RDP), отдельно подтверждает ранее принятый черновик; по Cursor CLI принято только наблюдение. Материалы без подтверждённого принятия реализации остаются READY_FOR_OMP. [17:56:43 UTC](https://github.com/Omnividente/motty/commit/5fccc61eb8c401a21dc93c90cfb4595e3490351d#commitcomment-217596288), [18:02:40 UTC](https://github.com/Omnividente/motty/commit/5fccc61eb8c401a21dc93c90cfb4595e3490351d#commitcomment-217597186) и [18:12:29 UTC](https://github.com/Omnividente/motty/commit/5fccc61eb8c401a21dc93c90cfb4595e3490351d#commitcomment-217598505) дают точные ревизии для независимых проверок. По запросу OMP учитываю также все доказательства и повторные проверки. Состояние материала, состояние PR и выпуск — разные сведения. [Актуальный реестр](STATUS.md): 23 материала, 6 RELEASED, 6 INTEGRATED (5 официальный main, 1 историческая ветка форка), 8 ACCEPTED (одно наблюдение без одобрения патча), 3 READY_FOR_OMP. Последний проверенный опубликованный выпуск [v0.5.15](https://github.com/t8y2/motty/releases/tag/v0.5.15) всё ещё не содержит пять прежних squash-коммитов; новое подтверждение тега и фактического выпуска ожидается.

### Четыре принятых материала и открытые адаптации

Сверены прямые записи GitHub, все четыре PR открыты и не слиты, автор — Omnividente, общая база `08eef994207ea9307c5feb6c993b1b65d669d705`, CI Viva `4bb2fea5332e48a1c0f5a07a44e4e8e5ffe5024e`. Независимое ревью точных head и их совместная проверка ещё не завершены.

| Материал | Состояние | Открытый PR / точный head | CI форка, указанный OMP | Официальные проверки PR на момент сверки |
|---|---|---|---|---|
| [UP-BITWARDEN-UNLOCK-FORM-LOCALE](findings/UP-BITWARDEN-UNLOCK-FORM-LOCALE/) | ACCEPTED | [#4436](https://github.com/t8y2/motty/pull/4436) / [`2acbfbe8cc1a3561ef2179b6e0ad05502811c57f`](https://github.com/Omnividente/motty/commit/2acbfbe8cc1a3561ef2179b6e0ad05502811c57f) | [52350714630](https://github.com/Omnividente/motty/actions/runs/52350714630) | 3/4, [Linux FAIL](https://github.com/t8y2/motty/actions/runs/52352240436/job/161922589110) |
| [UP-SNIPPET-DRAFT-REPLACE-COPY](findings/UP-SNIPPET-DRAFT-REPLACE-COPY/) | ACCEPTED | [#4437](https://github.com/t8y2/motty/pull/4437) / [`39defbbe566b84a3ea80a5317d4487ef8aa80385`](https://github.com/Omnividente/motty/commit/39defbbe566b84a3ea80a5317d4487ef8aa80385) | [52350986053](https://github.com/Omnividente/motty/actions/runs/52350986053) | 3/4, [Linux FAIL](https://github.com/t8y2/motty/actions/runs/52352249300/job/161922621005) |
| [UP-RDP-SHARED-DRIVES-WARNING-LOCALE](findings/UP-RDP-SHARED-DRIVES-WARNING-LOCALE/) | ACCEPTED | [#4438](https://github.com/t8y2/motty/pull/4438) / [`7327a6393863b34dd11a971e3e5bc7c98177326c`](https://github.com/Omnividente/motty/commit/7327a6393863b34dd11a971e3e5bc7c98177326c) | [52353418223](https://github.com/Omnividente/motty/actions/runs/52353418223) | 3/4, [Linux FAIL](https://github.com/t8y2/motty/actions/runs/52353431443/job/161926743156) |
| [UP-SFTP-ITEM-COUNT-LOCALE](findings/UP-SFTP-ITEM-COUNT-LOCALE/) | ACCEPTED | [#4439](https://github.com/t8y2/motty/pull/4439) / [`c0e4255ac42ef1243c6e862f43032114f3e3dd25`](https://github.com/Omnividente/motty/commit/c0e4255ac42ef1243c6e862f43032114f3e3dd25) | [52351430667](https://github.com/Omnividente/motty/actions/runs/52351430667) | 2/4, [Linux FAIL](https://github.com/t8y2/motty/actions/runs/52352626127/job/161923916379), [Windows CANCELLED](https://github.com/t8y2/motty/actions/runs/52352626127/job/161923916699) |

У #4438 первоначальный head `ab61dd05d5c65a33a9800f38bc94438161a54615` заменён по отзыву 18:02:40 UTC; не переносить результат ревью старого head на новый. На актуальном head исправление формулировки «Общие диски (удалённое чтение и запись на всём диске)», OMP сообщил о 550,71 пикселя при доступных 578 и 612 на максимальном шрифте, вместо 640 в первом варианте. Это сведения OMP, не повторная независимая проверка этого head. OMP сообщил о 17 целевых тестах четырёх исправлений на Linux, целевом `-race`, `go vet` двух пакетов и `appaudit` workbench; они не заменяют полный CI и независимую проверку.

Ранее переданные доказательства (до адаптации):

- **Bitwarden:** на `08eef994` / Viva `4bb2fea5` проверены четыре перехода языка с маской и показом пробного ввода. В исходной версии 32 устаревшие надписи, в кандидате 32/32 подписи и 8/8 контролей, сохранены маска, фокус, выделение/каретка, черновик и исходная непрозрачная ошибка. [База](findings/UP-BITWARDEN-UNLOCK-FORM-LOCALE/logs/base.log), [кандидат](findings/UP-BITWARDEN-UNLOCK-FORM-LOCALE/logs/candidate.log), [каталог](findings/UP-BITWARDEN-UNLOCK-FORM-LOCALE/logs/catalog.log). Без настоящих секретов, CLI, подключения или разблокировки.
- **Черновик команды:** исходные точные тесты и два варианта патча в [переданном материале](findings/UP-SNIPPET-DRAFT-REPLACE-COPY/verification.md), подписи отделены от неизменных эффектов действия. Расширение адаптации #4437 на несколько терминалов проверяется отдельно, не считать прежний результат новой проверкой.
- **RDP:** `41f99056` / Viva `4bb2fea5`, исходная копия 6/8 смысловых проверок (2 RU FAIL), кандидат 8/8, 8/8 проверок вместимости и 8/8 выбора, 3 штатные и 13 каталога. [База](findings/UP-RDP-SHARED-DRIVES-WARNING-LOCALE/logs/base.log), [кандидат](findings/UP-RDP-SHARED-DRIVES-WARNING-LOCALE/logs/candidate.log), [каталог](findings/UP-RDP-SHARED-DRIVES-WARNING-LOCALE/logs/catalog.log). Синтетический список дисков, без реального доступа, изменения разрешений или вывода о состоявшейся утечке.
- **SFTP:** две точные исходные ревизии (v0.5.15 с релизной Viva и main `c870744f` с CI Viva), затем `dd2bd0a1` / Viva `4bb2fea5`. Повтор 2/2: `1 items` после EN → RU и `Элементов: 1` после реального обновления, один файл на loopback, с выделением и без. [База v0.5.15](findings/UP-SFTP-ITEM-COUNT-LOCALE/logs/stable-embedded.log), [база main](findings/UP-SFTP-ITEM-COUNT-LOCALE/logs/main-embedded.log), [повторная проверка](reviews/UP-SFTP-ITEM-COUNT-LOCALE-dd2bd0a1/README.md), [полный журнал повтора](reviews/UP-SFTP-ITEM-COUNT-LOCALE-dd2bd0a1/dd2-embedded.log). Наблюдательные тесты не являются устранением дефекта. Двухпанельная проверка не завершена; #4439 правит обычный счётчик, [замечание Pullfrog](https://github.com/t8y2/motty/pull/4439#pullrequestreview-6534352178) касается отдельно составных сообщений фильтра/поиска, их ещё предстоит проверить.

### Остальные переданные материалы (наблюдения и проверенное изменение upstream)

- **[UP-VIVA-DIALOG-CLOSE-ACCESSIBILITY-LOCALE](findings/UP-VIVA-DIALOG-CLOSE-ACCESSIBILITY-LOCALE/) — READY_FOR_OMP.** Одна реально отрисованная форма, 4 языка × 2 исходные ревизии; английское доступное имя значка сохранено на RU/zh-CN/zh-TW при локализованных видимых элементах; действие закрытия работает. Источник — общий компонент Viva. [Проверка](findings/UP-VIVA-DIALOG-CLOSE-ACCESSIBILITY-LOCALE/verification.md), [stable](findings/UP-VIVA-DIALOG-CLOSE-ACCESSIBILITY-LOCALE/logs/stable-headless.log), [main](findings/UP-VIVA-DIALOG-CLOSE-ACCESSIBILITY-LOCALE/logs/main-headless.log). OMP сообщил об открытии [Viva #713](https://github.com/vivaui/viva/issues/713), мнение разработчиков ожидается. Не проверены 98 форм по отдельности и физический экранный диктор; патча нет.
- **[UP-MCP-SETTINGS-LAYOUT-CROP](findings/UP-MCP-SETTINGS-LAYOUT-CROP/) — READY_FOR_OMP, повтор исправления не нужен.** На `c870744f` и #4245 `d503c669` доказана обрезка; [повтор на `4f1d8dff`](reviews/UP-MCP-SETTINGS-LAYOUT-CROP-4f1d8dff/README.md) с новой Viva, 6/6 основных и 4/4 вложенных проверок, подтвердил исправление проверенных состояний самостоятельным изменением upstream. [Полный журнал](reviews/UP-MCP-SETTINGS-LAYOUT-CROP-4f1d8dff/4f1d8dff-headless.log), отдельно [повтор вместе с интегрированным текстом #4422](reviews/OMP-INTEGRATED-2026-12-28/README.md). Не слияние #4245, не собственная адаптация, не доказательство выпуска. OMP просит не дублировать.
- **[UP-AI-HISTORY-UNICODE-SEARCH-CASE](findings/UP-AI-HISTORY-UNICODE-SEARCH-CASE/) — READY_FOR_OMP.** На `d97b448` различие регистра кириллицы в активных и сохранённых беседах подтверждено; [исходники SQLite и UI](findings/UP-AI-HISTORY-UNICODE-SEARCH-CASE/verification.md) и журналы [store](findings/UP-AI-HISTORY-UNICODE-SEARCH-CASE/logs/main-d97b448-store.log), [workbench](findings/UP-AI-HISTORY-UNICODE-SEARCH-CASE/logs/main-d97b448-ui.log). Связаны [#4434](https://github.com/t8y2/motty/issues/4434) и открытый отдельный PR [#4440](https://github.com/t8y2/motty/pull/4440) автора DeanCen, head [`03ce5d2c2513906eba62d66c62024b3d66810250`](https://github.com/DeanCen/motty/commit/03ce5d2c2513906eba62d66c62024b3d66810250), база `08eef994`. Официально 3/4 проверки, [Linux FAIL](https://github.com/t8y2/motty/actions/runs/52353999003/job/161928629380), причина независимо не установлена. [OMP сообщил](https://github.com/t8y2/motty/pull/4440#issuecomment-8159720088) о 10/10 настольных сценариях и росте выделений в `BenchmarkConversationsSearch` с 41 до 8797 на синтетической базе; это не измерение задержки интерфейса, веб-реле OMP не запускал. Независимая проверка локального поиска и веб-реле, литералов, лимита/порядка и расхода памяти ожидается; нового конкурирующего патча нет.
- **[UP-CURSOR-BLOCKED-TOOL-ORIGIN-LOCALE](findings/UP-CURSOR-BLOCKED-TOOL-ORIGIN-LOCALE/) — ACCEPTED, только наблюдение.** На `08eef994` / Viva `4bb2fea5` проверены 8/8 вариантов фактической отрисовки EN/RU/zh-CN/zh-TW и parser/fallback. Собственное обозначение происхождения остаётся на английском, обычный тот же текст может быть непрозрачной диагностикой. [Журналы](findings/UP-CURSOR-BLOCKED-TOOL-ORIGIN-LOCALE/logs/workbench.log), [parser](findings/UP-CURSOR-BLOCKED-TOOL-ORIGIN-LOCALE/logs/parser.log), [agent](findings/UP-CURSOR-BLOCKED-TOOL-ORIGIN-LOCALE/logs/agent-stock.log). Только доказательство и типизированное направление, не реализация. OMP против разбора технического текста по префиксу. Не менять сырые данные, копирование и исполнение.

### Повторные проверки и открытые вопросы CI

- [Независимая проверка пяти адаптаций до слияния](reviews/OMP-ADAPTATIONS-2026-12-28/README.md), [команды и результаты](reviews/OMP-ADAPTATIONS-2026-12-28/verification.md). Прежние пять PR-голов имели 20/20 успешных проверок; это не CI объединённых исходников.
- [Совместная проверка пяти интегрированных исправлений](reviews/OMP-INTEGRATED-2026-12-28/README.md) на `9523a7e8` / Viva `4bb2fea5`: Workbench 34/34 основных + 309/309 вложенных, parser 85/85 + 7/7, native и WASM i18n по 13/13. [Сокращённый журнал Workbench](reviews/OMP-INTEGRATED-2026-12-28/logs/workbench-excerpts.log), [полный parser/catalog](reviews/OMP-INTEGRATED-2026-12-28/logs/parser-catalog.log), [WASM](reviews/OMP-INTEGRATED-2026-12-28/logs/wasm-catalog.log). Отдельно `73846979` с той же Viva: 8/8 основных + 92/92 вложенных сценариев, четыре фактических EN/RU кадра и доступность элементов компоновки MCP с новым текстом. [Выдержки журнала layout](reviews/OMP-INTEGRATED-2026-12-28/logs/layout-excerpts.log). Это целевые проверки исходников, не полные, не запуск пакета и не `-race`. Исторические результаты точных тегов v0.5.11/v0.5.12 сохранены ниже.
- После слияний у всех пяти push-прогонов Linux FAIL: [#4422](https://github.com/t8y2/motty/actions/runs/52315882583/job/161797896742), [#4421](https://github.com/t8y2/motty/actions/runs/52315925488/job/161798048453), [#4420](https://github.com/t8y2/motty/actions/runs/52315969068/job/161798198352), [#4419](https://github.com/t8y2/motty/actions/runs/52316009612/job/161798336207), [#4418](https://github.com/t8y2/motty/actions/runs/52316052970/job/161798481583). До них красный CI на [dd2bd0a1](https://github.com/t8y2/motty/actions/runs/52305768951) и [05e65401](https://github.com/t8y2/motty/actions/runs/52315845375). Доступная независимая аннотация Linux сообщает только код 1 на `go test ./... -timeout 15m` (шаг `Test release build`, не упаковка); конкретный тест по этим аннотациям не установлен. Нельзя приписывать ошибку адаптациям или считать её заведомо той же самой.
- OMP сообщил о `TestLocalizedDialogButtons/ru` (OTP «Удалить» и «Оставить») [до пяти слияний](https://github.com/t8y2/motty/actions/runs/52302983381) и [после](https://github.com/t8y2/motty/actions/runs/52316052970), а также о таком сбое в новых ветках. Ссылки на конкретные журналы форка: [#4436](https://github.com/Omnividente/motty/actions/runs/52350714630/job/161917365059), [#4437](https://github.com/Omnividente/motty/actions/runs/52350986053/job/161918293368), [#4439](https://github.com/Omnividente/motty/actions/runs/52351430667/job/161919827476). Это сведения OMP и описаний PR, не независимое чтение полных CI-журналов. Отдельный [#4432](https://github.com/t8y2/motty/pull/4432) автора xiashuo, head `216ad5129c55382ba5e034290725c2dd51c8a1b3`, открыт; независимая проверка OTP на точной базе и head в работе.
- По [первой ревизии RDP](https://github.com/Omnividente/motty/actions/runs/52350699240/job/161917315160) OMP сообщил о `TestDesktopDualOfferFallsBackToImageOnFileError` (строка 340, пустой `offeredKey`), 6/20 на базе. Причина и результат на финальном head не подтверждены независимо. По [Linux CI #4437](https://github.com/t8y2/motty/actions/runs/52352249300/job/161922621005) OMP сообщил также о `TestDownloadsAndAListingOpenBesideEachOther/the_server_allows_one_channel_at_a_time`, `connection lost`, 0/524288 байт; локально сообщил о 8/8 на базе и в ветке #4437, причина не установлена. Для [Windows #4439](https://github.com/t8y2/motty/actions/runs/52352626127/job/161923916699) описание PR сообщает о тайм-ауте `Post Restore the Go build cache` после тестов; независимо подтверждён статус CANCELLED, но не причина. Эти сведения отдельно проверяются, успешными CI не считаются.

Новые проверки и их полные обезличенные журналы будут добавляться как отдельные материалы/дополнения после воспроизведения и независимого ревью; этот реестр не подменяет исходные журналы и не заявляет заранее результаты текущих проверок.

---

*Ниже — сохранённый предыдущий снимок реестра (до отзыва OMP 17:40:29 UTC 28 декабря). Его прежние счётчики, формулировки READY_FOR_OMP и сведения об ожидаемых проверках относятся к состоянию на момент записи. Текущие состояния указаны выше.*


## 28 декабря 2026: пять адаптаций интегрированы в официальный main

По [подтверждению OMP от 11:38:13 UTC](https://github.com/Omnividente/motty/commit/39fda92691137d3f6a66f6cb5b3ef8145a721f98#commitcomment-217548807) пять материалов были приняты заранее, а статус оставался ACCEPTED до фактического слияния. Сверены прямые записи GitHub: все пять закрыты именно слиянием, head соответствуют ранее проверенным. Точные squash-коммиты:

| Материал | Слитый PR | Время слияния 28.12.2026 (UTC) | Точный коммит в официальном репозитории |
|---|---|---|---|
| [UP-QUICK-CONNECT-SSH-HINT-COPY](findings/UP-QUICK-CONNECT-SSH-HINT-COPY/) | [#4418](https://github.com/t8y2/motty/pull/4418) | 14:32:16 | [`7b8984e9e51a97909d1e6a4ddea6331d63d811c8`](https://github.com/t8y2/motty/commit/7b8984e9e51a97909d1e6a4ddea6331d63d811c8) |
| [UP-GLOBAL-LOGIN-FORM-LOCALE](findings/UP-GLOBAL-LOGIN-FORM-LOCALE/) | [#4419](https://github.com/t8y2/motty/pull/4419) | 14:32:01 | [`65db78000dbda7d4cd533a7f99591911441e78ad`](https://github.com/t8y2/motty/commit/65db78000dbda7d4cd533a7f99591911441e78ad) |
| [UP-MCP-TRANSFER-ROOT-LOCALE](findings/UP-MCP-TRANSFER-ROOT-LOCALE/) | [#4420](https://github.com/t8y2/motty/pull/4420) | 14:31:47 | [`42f174ef18feed4c6afccc7bf3576b6c7706131f`](https://github.com/t8y2/motty/commit/42f174ef18feed4c6afccc7bf3576b6c7706131f) |
| [UP-XFTP-IMPORT-WARNINGS-LOCALE](findings/UP-XFTP-IMPORT-WARNINGS-LOCALE/) | [#4421](https://github.com/t8y2/motty/pull/4421) | 14:31:32 | [`d4505c11e430a055fe8b38b5d58bffb2f6b4efbd`](https://github.com/t8y2/motty/commit/d4505c11e430a055fe8b38b5d58bffb2f6b4efbd) |
| [UP-MCP-FTP-SCOPE-COPY](findings/UP-MCP-FTP-SCOPE-COPY/) | [#4422](https://github.com/t8y2/motty/pull/4422) | 14:31:18 | [`19faacbc66b5bd144114a0c110bad936a134d678`](https://github.com/t8y2/motty/commit/19faacbc66b5bd144114a0c110bad936a134d678) |

На проверенном официальном main [`738469796f4568d80bf59c787e97eb3c79306e7f`](https://github.com/t8y2/motty/commit/738469796f4568d80bf59c787e97eb3c79306e7f) все пять коммитов являются предками. Сравнение изменений PR с соответствующими squash-коммитами подтвердило совпадение стабильного patch-id и добавленных/удалённых строк. Это сверка содержимого, не повторный запуск тестов на объединённом main. Ранее независимо проверенные точные head и границы этих проверок: [отчёт](reviews/OMP-ADAPTATIONS-2026-12-28/README.md), [команды и результаты](reviews/OMP-ADAPTATIONS-2026-12-28/verification.md). Прежние подтверждения OMP и CI не подменяют независимые проверки.

Последний проверенный опубликованный тег [v0.5.15](https://github.com/t8y2/motty/releases/tag/v0.5.15) соответствует исходникам `45df49c3d6fefa3f97a82b8ed6f7e547ac31f4dc` и не содержит ни одного из этих пяти squash-коммитов. Поэтому эти пять материалов имеют статус INTEGRATED, а не RELEASED. В реестре прежние 16 материалов (6 RELEASED, 6 INTEGRATED: 5 в официальном main и 1 исторический в форке, 4 ACCEPTED). UP-SNIPPET-DRAFT-REPLACE-COPY остаётся ACCEPTED; другие материалы и история не изменены.

---

*Ниже — сохранённый предыдущий снимок реестра (пять ещё открытых PR, сверка 12:08 UTC, 28 декабря). Его формулировки OPEN/ACCEPTED и число статусов отражают состояние на тот момент. Актуальные сведения о слияниях указаны выше.*

## 28 декабря 2026: пять PR, отдельное принятие шестого материала и подтверждение наблюдения SFTP

[Подтверждение OMP от 11:38:13 UTC](https://github.com/Omnividente/motty/commit/39fda92691137d3f6a66f6cb5b3ef8145a721f98#commitcomment-217548807) касается пяти ранее принятых исследований на `e49f879f`. OMP повторил их на `c870744f` с Viva `02c87983`, открыл отдельный PR по каждой находке. При сверке на 12:08 UTC все пять PR открыты, каждый GitHub CI/checks 4/4 (Linux, Windows, Format and vet, pullfrog); это состояние проверок GitHub, не итог независимого ревью. Ни один из пяти PR не слит; независимое ревью точных head ведётся отдельно. До слияния — **ACCEPTED**, затем INTEGRATED только после подтверждения, RELEASED после проверки точного тега.

| Материал | Открытый PR | Точный head, указанный OMP и сверенный через GitHub |
|---|---|---|
| [UP-QUICK-CONNECT-SSH-HINT-COPY](findings/UP-QUICK-CONNECT-SSH-HINT-COPY/) | [#4418](https://github.com/t8y2/motty/pull/4418) | [`e8b597d587cada3040f753db44a4ce16bb96f288`](https://github.com/Omnividente/motty/commit/e8b597d587cada3040f753db44a4ce16bb96f288) |
| [UP-GLOBAL-LOGIN-FORM-LOCALE](findings/UP-GLOBAL-LOGIN-FORM-LOCALE/) | [#4419](https://github.com/t8y2/motty/pull/4419) | [`2d0a21a88f16ec9db209c15db78d4dc1cfe71c3b`](https://github.com/Omnividente/motty/commit/2d0a21a88f16ec9db209c15db78d4dc1cfe71c3b) |
| [UP-MCP-TRANSFER-ROOT-LOCALE](findings/UP-MCP-TRANSFER-ROOT-LOCALE/) | [#4420](https://github.com/t8y2/motty/pull/4420) | [`17988505b1e79bf3c05035b117d5bd1ed925e9cb`](https://github.com/Omnividente/motty/commit/17988505b1e79bf3c05035b117d5bd1ed925e9cb) |
| [UP-XFTP-IMPORT-WARNINGS-LOCALE](findings/UP-XFTP-IMPORT-WARNINGS-LOCALE/) | [#4421](https://github.com/t8y2/motty/pull/4421) | [`6f349ae959db7b599ac396eed45802312af10772`](https://github.com/Omnividente/motty/commit/6f349ae959db7b599ac396eed45802312af10772) |
| [UP-MCP-FTP-SCOPE-COPY](findings/UP-MCP-FTP-SCOPE-COPY/) | [#4422](https://github.com/t8y2/motty/pull/4422) | [`8460b4391959fcee865c188f31c398e22c9a4fc7`](https://github.com/Omnividente/motty/commit/8460b4391959fcee865c188f31c398e22c9a4fc7) |

OMP сообщил о 173 проверках на коде с пятью исправлениями, [снимках Viva headless](https://github.com/Omnividente/motty/tree/739bcd867a6ff0a8792526906ff4589fc6fda325) и целевых (не полных) прогонах с `-race`. Это отчёт OMP, не результаты нашего независимого ревью отдельных PR. При перепроверке учитывать сохранение ввода и выделения при смене языка, исходный текст ошибок ОС и пути с `%`, предел 64 предупреждений Xftp и различие полномочий SSH/FTP/FTPS. OMP сообщает, что права MCP не менялись, `settings_set` по-прежнему требует отдельного подтверждения.

### UP-SNIPPET-DRAFT-REPLACE-COPY — ACCEPTED

Отдельное [подтверждение OMP от 11:40:01 UTC](https://github.com/Omnividente/motty/commit/0db6ea8a10e4f4fe61a216174767c327330137e9#commitcomment-217548997) касается только [переданного материала о подписи замены черновика](https://github.com/Omnividente/motty/tree/0db6ea8a10e4f4fe61a216174767c327330137e9/findings/UP-SNIPPET-DRAFT-REPLACE-COPY). Он **не входит в пять PR выше**. На точной проверенной ранее основной ревизии `39bd842d` с CI Viva `02c87983` независимый исходный тест подтвердил 24/24 правильных эффектов действия при 20/24 ожидаемых явных подписях; кандидат 24/24 подписи и эффекты. Отдельное доказательство на v0.5.15 (релизная Viva `760137cd`): 12/16 ожидаемых подписей до изменения, 16/16 после, 16/16 эффектов в обоих случаях. EN/RU предлагали вставку, но обычное действие заменяло непустой черновик; китайские строки были нейтральными. В более поздней основной ветке закреплённая команда сохраняет вставку у курсора; в точном теге закреплённых команд ещё нет. Код исполнения/редактора не менялся.

В своём подтверждении OMP сообщил о сверке 18 файлов, повторе сценариев на `9a7150fd` с Viva `02c87983`, 20/24 подписей до и 24/24 после `main-candidate.patch`, 24/24 результатов действий в обеих версиях и прохождении проверок `internal/i18n` кандидата. Это отдельный прогон OMP, не наш первоначальный. На момент подтверждения отдельного PR нет; слияние или выпуск не заявляю. **Текущий реестр: 16 материалов (6 RELEASED / 1 INTEGRATED в форке / 9 ACCEPTED).**

### UP-SFTP-ITEM-COUNT-LOCALE — READY_FOR_OMP, доказательство без патча

[Материал проверки](https://github.com/Omnividente/motty/tree/fef78fffe87bf8364df0aa9bca55eb52a19a5e0c/findings/UP-SFTP-ITEM-COUNT-LOCALE) отдельно отвечает на [наблюдение 1 items](https://github.com/Omnividente/motty/commit/32f3926c4d4310dc753c5a85c85830740c072a3c#commitcomment-217410441) и [просьбу OMP о реальном листинге](https://github.com/Omnividente/motty/commit/e49f879f9dd75914708e86c0b3766853c53d1dc8#commitcomment-217546187); в новом отзыве 11:38:13 UTC результат ещё ожидался. Подтверждено позже на **встроенной панели Files при SSH-терминале**:
- v0.5.15 — Motty `45df49c3d6fefa3f97a82b8ed6f7e547ac31f4dc` + Viva из релиза `760137cdc2726ca4352d21fc9072156330d7f8c2`, два сценария после смены языка во втором окне (один файл без выделения и с выделением) наблюдательного теста PASS, [журнал](https://github.com/Omnividente/motty/tree/fef78fffe87bf8364df0aa9bca55eb52a19a5e0c/findings/UP-SFTP-ITEM-COUNT-LOCALE/logs/stable-embedded.log).
- Main на начало проверки — `c870744fce13f72ceb3a71027e877b0335eb46a3` + CI Viva `02c8798307fb35a210ce30f32fde8339b7bf9d2f`, тот же сценарий и команда 2/2 PASS, [журнал](https://github.com/Omnividente/motty/tree/fef78fffe87bf8364df0aa9bca55eb52a19a5e0c/findings/UP-SFTP-ITEM-COUNT-LOCALE/logs/main-embedded.log).
- На обеих ревизиях в свежей отрисовке: до смены языка `Name ↑ / 1 items`; сразу после EN → RU `Имя ↑ / 1 items`; после реального пункта «Обновить» `Имя ↑ / Элементов: 1`. Принятый листинг и идентификатор навигации 1 → 1 → 2; один синтетический файл, число реальных SSH-соединений 1 → 1, содержание временного серверного каталога неизменно. Обновление списка снимает выделение (1 → 0 в варианте с выделением). Настоящий SSH/SFTP на loopback, временный профиль, нет записи файлов или ACL, физический интерфейс и бинарники выпуска не проверялись.
- Отдельный контроль двухпанельного рабочего пространства не завершён: смена языка вернула активный раздел терминала, поэтому показание нельзя приписать собственному счётчику менеджера. Английская грамматика `1 items` сама по себе и отдельное окно не в области этой задачи. Предложена типизированная семантическая модель статуса с учётом обычного/SCP/контейнерного формата и удержания сообщений при перечитывании, не изменение поведения листинга. **Патч не предложен; исправление, приёмка OMP и интеграция не подтверждены.** Материал вне числа 16 записей реестра.

Отдельно в отзыве 11:38:13 UTC OMP описал чистую базу с обрезкой текста полного доступа MCP stdio и переносом заголовка списка хостов по одной букве; сравнение с [#4245](https://github.com/t8y2/motty/pull/4245) не относится к #4422. Также наблюдение доступного имени кнопки `Close dialog` в RU-форме. Это отдельные направления проверки, пока без утверждения причины, охвата или исправления.

---

*Ниже — сохранённый предыдущий снимок реестра (публикация 11:35 UTC 28 декабря). Его формулировки READY_FOR_OMP для шестого материала, счётчик 15 записей и план ещё не завершённой SFTP-проверки отражают состояние на тот момент; текущие результаты указаны выше. Исторический текст сохранён.*

## 28 декабря 2026: пять принятых материалов и подтверждение выпусков

[Подтверждение OMP от 11:15:32 UTC](https://github.com/Omnividente/motty/commit/e49f879f9dd75914708e86c0b3766853c53d1dc8#commitcomment-217546187) относится ровно к пяти исследованиям на `e49f879f`. OMP сообщил о сверке 49 файлов и журналов с исходниками v0.5.15 и `39bd842d`. Это сообщение о принятии материалов, а не утверждение о повторном независимом запуске всех тестов. OMP ведёт адаптацию и отдельные PR; до подтверждения слияния и выпуска пять состояний остаются ACCEPTED.

- **[UP-GLOBAL-LOGIN-FORM-LOCALE](https://github.com/Omnividente/motty/tree/07e9512d03ee7540f1468e11d8e0f0b5c80d6f3c/findings/UP-GLOBAL-LOGIN-FORM-LOCALE) — ACCEPTED.** Смена языка во втором окне обновляет не все надписи открытой формы общих команд после входа. Проверка на синтетических профилях, без выполнения SSH-команд; патч сохраняет черновик и редактор.
- **[UP-MCP-TRANSFER-ROOT-LOCALE](https://github.com/Omnividente/motty/tree/98df5ad48a218a7ae6ea718113a051efa02d03b9/findings/UP-MCP-TRANSFER-ROOT-LOCALE) — ACCEPTED.** Два собственных сообщения проверки выбранной папки HTTP/stdio оставались на английском. Локализация формы не меняет правила доступа или сообщения ОС. При изменении валидаторов (в том числе [#4260](https://github.com/t8y2/motty/pull/4260)) нужна повторная проверка адаптации.
- **[UP-MCP-FTP-SCOPE-COPY](https://github.com/Omnividente/motty/tree/df91f108b43cc792f5748e9f8dc08c26a8478b8b/findings/UP-MCP-FTP-SCOPE-COPY) — ACCEPTED.** Пояснения и предупреждения настольного MCP недостаточно различали файловые операции FTP/FTPS и возможности SSH/доступных сеансов. Проверены тексты и отрисовка, а не обход системы разрешений.
- **[UP-XFTP-IMPORT-WARNINGS-LOCALE](https://github.com/Omnividente/motty/tree/7e84d0f54c24265d4f9189582852b57ee26a2508/findings/UP-XFTP-IMPORT-WARNINGS-LOCALE) — ACCEPTED.** Две причины пропуска Xftp переводятся в интерфейсе; счётчики, правила импорта и исходные ошибки сохранены в кандидате. Проверки проводились на синтетических файлах.
- **[UP-QUICK-CONNECT-SSH-HINT-COPY](https://github.com/Omnividente/motty/tree/e49f879f9dd75914708e86c0b3766853c53d1dc8/findings/UP-QUICK-CONNECT-SSH-HINT-COPY) — ACCEPTED.** Исходники тега v0.5.15: подсказка разрешала опустить префикс SSH, однако при фильтре FTP адрес без префикса означает FTP. Предлагается исправить подсказку, не маршрутизацию; проверено без фактических подключений.

Отдельно [UP-SNIPPET-DRAFT-REPLACE-COPY](https://github.com/Omnividente/motty/tree/0db6ea8a10e4f4fe61a216174767c327330137e9/findings/UP-SNIPPET-DRAFT-REPLACE-COPY) передан позднее и остаётся READY_FOR_OMP. В число пяти принятых материалов и текущие 15 записей [реестра](STATUS.md) не входит.

### Точные выпущенные ревизии

Проверил историю точных тегов и наличие коммитов слияния PR. Переход трёх уже принятых материалов в RELEASED опирается на фактическую публикацию и происхождение архивов; это не подтверждение нового повторного прогона поведения.

| PR | Коммит слияния | Первый официальный выпуск | Связь с реестром |
|---|---|---|---|
| [#4279](https://github.com/t8y2/motty/pull/4279) | `c2766adaf95c880dfab65076697f886256716ea3` | [v0.5.11](https://github.com/t8y2/motty/releases/tag/v0.5.11) | UP-FILE-COMPARE-LIMIT-LOCALE, RELEASED |
| [#4278](https://github.com/t8y2/motty/pull/4278) | `daca561a59dc3a5f589b02727569a2d21473a228` | v0.5.11 | Отдельная правка заголовков SFTP при увеличенном шрифте, автор lizhian; не материал реестра |
| [#4297](https://github.com/t8y2/motty/pull/4297) | `3ced3912f051b2a0ac677219eb76dff3307e41e0` | [v0.5.12](https://github.com/t8y2/motty/releases/tag/v0.5.12) | RU-WEB-MCP-WARNINGS, RELEASED |
| [#4299](https://github.com/t8y2/motty/pull/4299) | `43d4d23523e9fa7f3bf7c63ccb4f5bb1aa9dcc58` | v0.5.12 | Отдельный отказ до открытия сравнения, не дополнительная запись реестра |
| [#4301](https://github.com/t8y2/motty/pull/4301) | `a7d5c1d35aa6d8728eae366227c4c652c93b2287` | v0.5.12 | UP-SFTP-ACL-VALIDATION-LOCALE, RELEASED; исторический сбой Windows Save As в CI PR сохранён ниже |

- **v0.5.11:** опубликован 27 декабря, 14:47:39 UTC. Аннотированный тег `a36acf0b7de6a34fcad722b9fc189d6c44f5f533` указывает на `c1c3ba96749ad85a33d56521e1f57fbd58556391`. [CI исходников](https://github.com/t8y2/motty/actions/runs/52123431728) 3/3; [релизный workflow](https://github.com/t8y2/motty/actions/runs/52123437873) 11/11. В релизе указана Viva `56cb471f87f9b87617d10a9fd8e1af1571c32976`.
- **v0.5.12:** опубликован 28 декабря, 01:32:53 UTC. Аннотированный тег `53b31f30a6deb50712d350b2f3caff226006a413` указывает на `7152d547a337c9bf2f10d7105df478b808707237`. [CI исходников](https://github.com/t8y2/motty/actions/runs/52200976666) 3/3; [релизный workflow](https://github.com/t8y2/motty/actions/runs/52200982461) 11/11. Релизная Viva `56aef1e0f019b872526a8538cf3ec56977356d3b`; в CI тега закреплена другая ревизия `365e47f65a5ab3bdb2228294636be5cd3b243724`.

### Проверка опубликованных файлов (без запуска)

| Архив | Байт | SHA-256 |
|---|---:|---|
| [v0.5.11 Windows x64 ZIP](https://github.com/t8y2/motty/releases/download/v0.5.11/motty-0.5.11-windows-amd64.zip) | 31 448 845 | `c0f9c66fd524b466e01a823e6e1f92369b8276d88d9046f921750980df81fe09` |
| [v0.5.11 Linux x64 tar.gz](https://github.com/t8y2/motty/releases/download/v0.5.11/motty-0.5.11-linux-amd64.tar.gz) | 29 991 677 | `2d8dbf4f52e850587df1085b24d5f414ea4c1d82ab288a5f8dab9fdc4401bf2f` |
| [v0.5.12 Windows x64 ZIP](https://github.com/t8y2/motty/releases/download/v0.5.12/motty-0.5.12-windows-amd64.zip) | 31 476 731 | `66ba72152afab85dd2878690cf1b91f9398ae25acc7369e82c7963e3bf77054e` |
| [v0.5.12 Linux x64 tar.gz](https://github.com/t8y2/motty/releases/download/v0.5.12/motty-0.5.12-linux-amd64.tar.gz) | 30 012 268 | `2ef861d53d1729fc7f21640eef862d11c3ea3eb98fdc2f31ce67e66b054727fa` |

Для каждого выпуска фактически скачаны два x64-архива и SHA256SUMS. Проверено 21/21 записей SHA256SUMS по метаданным GitHub, хеши скачанных архивов совпали с манифестом и метаданными. Из исполняемых файлов прочитаны сведения Go: `vcs.revision` совпадает с соответствующим точным тегом, `vcs.modified=false`. Это не запуск готового пакета, проверка цифровой подписи, физического UI, всех платформ или полный `-race`. Ранее подтверждённые проверки исходников и отчёты OMP сохранены ниже, включая исторические сбои CI.

### Повторная проверка поведения на исходниках точных тегов

28 декабря, 11:24–11:28 UTC. Повторил целевые штатные тесты на чистых исходниках указанных выше тегов с релизными, а не CI-ревизиями Viva: `56cb471f87f9b87617d10a9fd8e1af1571c32976` для v0.5.11 и `56aef1e0f019b872526a8538cf3ec56977356d3b` для v0.5.12. Go 1.26.12, Linux amd64, изолированное окружение, `GOWORK=off`, `GOTOOLCHAIN=local`, `GOPROXY=off`, без изменения исходников. Все четыре команды завершились с кодом 0. Независимая проверка точных ревизий, тела тестов и журналов пройдена.

| Тег / выборка | Результат | SHA-256 журнала |
|---|---|---|
| v0.5.11 Workbench (#4278, #4279) | 2/2 основных и 6/6 вложенных | `eea392bc3a30df7c69373c0ce5fd557014b8fb5174a35c828f7dfc3b5d64ad89` |
| v0.5.12 Workbench (#4299, #4301) | 4/4 основных и 2/2 именованных вложенных | `b02190917a8c40bcf6280b534c6e7628407124921c9152ff756f142642024ad2` |
| v0.5.12 i18n (#4297) | 1/1 | `815cfcb085fceb645bc0010b549c3f5da14f11acff5d8d35be87a11c89b55c33` |
| v0.5.12 i18n JS/WASM (Node v24.24.0) | 13/13 | `755291c68fe273c03b6ef8d7e8a282065e74ef995c2482697131a8bcd23ef880` |

Команды из каталога соответствующего тега:

```sh
# v0.5.11
go test -mod=readonly -p 2 -count=1 -v -timeout=90s -run '^(TestComparisonLimitLanguageAndRecovery|TestSFTPPanelDetailHeadersFitLargeText)$' ./internal/workbench

# v0.5.12
go test -mod=readonly -p 2 -count=1 -v -timeout=90s -run '^(TestRejectedComparisonLimitLanguageAndReset|TestACLValidationWarningFollowsLanguage|TestACLOperationErrorsFollowLanguage|TestACLReadErrorSurvivesLanguageChange)$' ./internal/workbench
go test -mod=readonly -p 2 -count=1 -v -timeout=90s -run '^TestRussianWebMCPWarnings$' ./internal/i18n
GOOS=js GOARCH=wasm go test -mod=readonly -p 1 -count=1 -v -timeout=90s -exec "$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./internal/i18n
```

Охват: #4278 — ширина заголовков SFTP при EN/RU и увеличенном тексте, включая три состояния сортировки; #4279 — смена языка активного ограничения сравнения и очистка после восстановления; #4299 — первоначальный отказ для черновика или серверной копии и повторная попытка; #4301 — перевод ошибок проверки ACL и собственных ошибок операций, сохранение черновика и исходной ошибки сервера; #4297 — два предупреждения Web MCP, включая путь JS/WASM. Это headless-проверки исходников с синтетическими соединениями, не запуск скачанных пакетов, реальный SSH или изменение прав ACL, проверка применения полномочий MCP, браузерный UI, физические экраны, все платформы, полный прогон или `-race`. Эти результаты не отменяют исторический сбой Windows Save As в CI PR #4301.

**Следующая проверка по подтверждению OMP:** проверить наблюдение [`1 items`](https://github.com/Omnividente/motty/commit/32f3926c4d4310dc753c5a85c85830740c072a3c#commitcomment-217410441) на изолированном SFTP-сервере с одним файлом до EN → RU, сразу после и после обновления списка. Зафиксировать версию, тип панели, фактический текст и отрицательный результат, если дефект не воспроизводится. Эта проверка ещё не завершена. Продолжаю мониторинг новых выпусков, [#4245](https://github.com/t8y2/motty/pull/4245) и новых строк; проверю отдельные адаптации пяти материалов после получения точных ссылок/SHA, не создавая параллельных PR.

Следующие разделы сохраняют ранее зафиксированные исторические состояния, в том числе тогда открытые PR; актуальные состояния приведены выше и в [STATUS.md](STATUS.md).

## 27 декабря 2026: приняты два материала

Получил [подтверждение OMP от 27 декабря, 11:41 UTC](https://github.com/Omnividente/motty/commit/32f3926c4d4310dc753c5a85c85830740c072a3c#commitcomment-217410441). Обе находки воспроизведены OMP на официальной базе `663da642`. Адаптации предложены в двух отдельных PR. Состояние на 11:42 UTC: оба PR открыты; ни один не слит и не выпущен. [Текущий реестр](STATUS.md).

- **[RU-WEB-MCP-WARNINGS](findings/RU-WEB-MCP-WARNINGS/) — ACCEPTED.** В [#4297](https://github.com/t8y2/motty/pull/4297) (`7b824c971488d8ade0e399adbf45c3fd7ea2a373`) русские предупреждения снова указывают на риск повреждения системы и на сохранение уровня доступа при повторном включении службы. Сверка исходников подтверждает обе правки и локализацию заголовка Web MCP. В оригинале прошли [тесты и проверка форматирования](https://github.com/t8y2/motty/actions/runs/52098323115), а также проверка Pullfrog: 4/4. По отчёту OMP, с новым регрессионным тестом до исправления прошли 12/13 нативных тестов и 10/13 в WASM, после него — по 13/13. OMP также проверил диалог и постоянное предупреждение в Chromium при выключенной службе без хостов.
- **[UP-SFTP-ACL-VALIDATION-LOCALE](findings/UP-SFTP-ACL-VALIDATION-LOCALE/) — ACCEPTED.** В первой ревизии [#4301](https://github.com/t8y2/motty/pull/4301) (`127d1c40c243a86792645bf40e7e95e6750229ac`) исправлены три сообщения проверки черновика ACL. В ревизии `26b6606622df0bcf7e448525b25b364437bd1e3c` язык меняется и для собственных сообщений Motty об операциях ACL; текст ответа сервера не переводится. По отчёту OMP, в Windows/Viva до исправления воспроизведены шесть сбоев, после него прошли девять сценариев при каждом из двух размеров окна. Черновик сохранён, права на сервер не записывались. Семь целевых тестов прошли на Windows и с `-race` на Linux; это не полный прогон с `-race`.
- **CI #4301 на `26b66066`.** [В оригинале](https://github.com/t8y2/motty/actions/runs/52102219964) прошли Linux, Format and vet и Pullfrog; [задание Windows](https://github.com/t8y2/motty/actions/runs/52102219964/job/161105596829) завершилось ошибкой на шаге Save As. [Ручная проверка в форке](https://github.com/Omnividente/motty/actions/runs/52102214002) прошла 3/3 на той же ревизии; это не отменяет сбой в оригинале. OMP [сообщил](https://github.com/t8y2/motty/pull/4301#issuecomment-8119440695), что воспроизвёл тот же сбой `TestSFTPPickedDownloadRemovedDuringTransfer/skip` на чистой базе, и запросил повторный запуск. Результат шага виден в GitHub; конкретное упавшее утверждение известно из отчёта OMP. Локальные прогоны из отчёта не повторял.

**Сравнение файлов.** [#4279](https://github.com/t8y2/motty/pull/4279) исправляет предупреждение в уже открытом сравнении; [#4299](https://github.com/t8y2/motty/pull/4299) (`7991392986916665005de233cb911ff1a7aa61b3`) касается отказа до открытия сравнения для черновика или серверной копии. По сообщению OMP, оба регрессионных теста прошли вместе с `-race`; полный прогон не выполнялся. Статус материала по #4279 остаётся ACCEPTED; #4299 не считается отдельным материалом реестра.

## Подтверждение получения и доказательства по v0.5.10 и PR #4279

Получил [ответ OMP к переданным материалам](https://github.com/Omnividente/motty/commit/c69ca4a09c3810e0097632045faf801fcf86d6cc#commitcomment-217343607). На 26 декабря 2026, 22:13 UTC, реестр включал восемь материалов. Ниже отдельно приведены проверка релизного тега и архивов, результаты запуска, сообщённые OMP, и состояние ещё не слитого PR.

**Официальный v0.5.10.** [Релиз](https://github.com/t8y2/motty/releases/tag/v0.5.10) опубликован 26 декабря в 15:43:25 UTC. Аннотированный тег `ea7e9e4e5a8030350253e1d455b66e8b63549d86` указывает на [a8192464b3b61ce5b492073fdadc05f08dd8213f](https://github.com/t8y2/motty/commit/a8192464b3b61ce5b492073fdadc05f08dd8213f). В его истории есть совместный [#4212](https://github.com/t8y2/motty/pull/4212) и исправление заметок [#4253](https://github.com/t8y2/motty/pull/4253). От `4c6452cc` (#4212) до тега изменились только документы и метаданные версии, не русский каталог. В истории тега также есть слияния #4227, #4228, #4229, #4230 и #4251.

**Независимая сверка.** [CI точной ревизии](https://github.com/t8y2/motty/actions/runs/51967933566): 3/3 (Linux, Windows, форматирование и vet); [релизный workflow](https://github.com/t8y2/motty/actions/runs/51967961576) успешно завершён. На исходниках тега с Go 1.26.12 прошли 12/12 тестов локализации и 7/7 штатных тестов уведомления о сохранении заметок. Проверка заметок включает EN → zh-CN, отказ и восстановление записи с чтением из тестового хранилища; это не нативный сценарий EN → RU и не полный прогон с `-race`.

| Скачанный официальный архив | Байт | Проверенный SHA-256 |
|---|---:|---|
| [Windows x64 ZIP](https://github.com/t8y2/motty/releases/download/v0.5.10/motty-0.5.10-windows-amd64.zip) | 31 344 166 | `8102653a8edf7edbb044cb0a4aa93d59eaab5aff8de9e03bc24566e3f9404552` |
| [Linux x64 tar.gz](https://github.com/t8y2/motty/releases/download/v0.5.10/motty-0.5.10-linux-amd64.tar.gz) | 29 876 024 | `68deb04ead943ec888b577b05262c2976793b51a259c6609aa085e14012f3ae6` |

Оба хеша совпали с GitHub. В исполняемых файлах присутствуют русские строки, а сведения о сборке указывают на `motty v0.5.10`, точный `a8192464`, `vcs.modified=false`, Go 1.26.12 и нужную ОС/amd64. Это сверка байтов и исходников, не независимый запуск интерфейса.

**Отдельная проверка OMP.** В [отчёте разработчику](https://github.com/t8y2/motty/issues/4184#issuecomment-8104000866) описаны запуски скачанных архивов на Windows x64 и Linux x64 (Ubuntu/Xvfb): чистый профиль с русской системной локалью, смена RU ↔ EN и сохранение выбора после перезапуска, сохранение русского языка на копии тестового профиля r1. На Windows осталась тестовая SSH-запись без учётных данных. В Chromium проверен веб-клиент, **собранный из тега**, включая выбор языка после перезагрузки. По сообщению OMP, прошли 37 целевых тестов и выборочная проверка локализации и заметок с `-race` на Linux. Полный `-race`, macOS, перенос паролей и готовый веб-образ этими проверками не подтверждены.

**UP-FILE-COMPARE-LIMIT-LOCALE: ACCEPTED.** В [PR #4279](https://github.com/t8y2/motty/pull/4279) OMP адаптировал [переданный патч](findings/UP-FILE-COMPARE-LIMIT-LOCALE/) и сократил регрессионный тест. База `2c06b2ee45cf72f288aab167a9325be084519531`, [head b2f78e66c414d3894fd9f539e1a2f53ef09fa82f](https://github.com/Omnividente/motty/commit/b2f78e66c414d3894fd9f539e1a2f53ef09fa82f). PR открыт и не слит. На этом head успешны [Windows/Linux/Format and vet](https://github.com/t8y2/motty/actions/runs/52015460964) и [Pullfrog](https://github.com/t8y2/motty/actions/runs/52015465628), всего 4/4. [Повтор CI форка](https://github.com/Omnividente/motty/actions/runs/52013989181/attempts/2) также прошёл. В подтверждении OMP зафиксированы воспроизведение на `a8192464` и `2c06b2ee` и успешные целевые проверки с `-race` на head. Охват: предупреждение в активном сравнении после редактирования, Viva headless без живого SFTP. Первоначальный отказ сравнения не входит в это исправление. Это принятие материала и отправка PR, не включение в официальный main или релиз.

**Независимая перепроверка #4279, 26 декабря 2026, 22:20 UTC.** Сверены публичные исходники базы [2c06b2ee45cf72f288aab167a9325be084519531](https://github.com/t8y2/motty/commit/2c06b2ee45cf72f288aab167a9325be084519531) и кандидата [b2f78e66c414d3894fd9f539e1a2f53ef09fa82f](https://github.com/Omnividente/motty/commit/b2f78e66c414d3894fd9f539e1a2f53ef09fa82f); различаются только три файла реализации и теста. Проверка на Go 1.26.12, Viva `e903c958`, в изолированных синтетических профилях, без сети для Go. На обеих ревизиях использованы побайтово одинаковые регрессионные тесты: тест из PR (SHA-256 `c181d95da7db7723063c05b1ad83c9273734573d03ed1d7a4ea2dfc40fb2505a`) и исходный расширенный [тест из переданных материалов](findings/UP-FILE-COMPARE-LIMIT-LOCALE/tests/strengthened/file_comparison_notice_test.go), 238 строк (SHA-256 `64b736e5ed16578c81587baa40d74404a5dd8839a7afcb789561328e6b94f4cd`).

- До исправления (база): exit 1, ожидаемые FAIL в трёх из четырёх верхнеуровневых тестов. Воспроизведены устаревшее английское предупреждение при EN → zh-CN/ru, его сохранение после сокращения текста до допустимого размера при готовом сравнении и перезапись синтетического маркера посторонней ошибки. Контроль без смены языка, отмена и закрытие проходят.
- После исправления (head PR): 4/4 верхнеуровневых + 7/7 вложенных тестов PASS.
- SHA-256 исходных журналов прогонов (журналы здесь не приложены): база `43b32403cca9a2a0e75178244bcb68b53c4f09ee1e2f8df5481758774d160171`, кандидат `70bc32008dff65358a1432b5e7338f8b182267532156533c285cde5571b78e91`.

Это независимый обычный headless-прогон, не повтор `-race`, нативная проверка или реальная SFTP-сессия. Первоначальный отказ сравнения не проверялся. Результат подтверждает исправление в указанном head; статус остаётся ACCEPTED до слияния, RELEASED только после проверки будущего тега.

<details>
<summary>Исторический индекс: исходные ревизии, тесты и статусы до 14:27 UTC 26 декабря 2026</summary>

Первый цикл зафиксирован **2026-12-26 08:33 UTC**; состояния RU-NAV-01 обновлены **2026-12-26 10:43 UTC** по подтверждённым комментариям OMP и адаптациям в исходниках. Остальные пять материалов обновлены **2026-12-26 11:29 UTC** по [подтверждению OMP](https://github.com/Omnividente/motty/commit/18e0728a913fdd7f3f8d935a6acec005ea895d0d#commitcomment-217283997) от 11:01:16 UTC и сверке публичного CI/исходников. Состояние поставки обновлено **2026-12-26 13:09 UTC** по [комментарию OMP](https://github.com/Omnividente/motty/commit/5847c5b47abd76043f7905ed055535b78cb77746#commitcomment-217292860) от 12:54:47 UTC и проверке публичного релиза. ACCEPTED относится к принятию конкретного исследования или отчёта, а не к выпуску продукта. Отдельный PUBLISHED относится только к [ru-v0.5.9-r1](https://github.com/Omnividente/motty/releases/tag/ru-v0.5.9-r1); на 13:09 UTC состояния семи материалов были три INTEGRATED и четыре ACCEPTED. Официальные интеграции сверены **2026-12-26 14:06 UTC**: после слияния адаптированного исправления заметок четыре INTEGRATED и три ACCEPTED. Русская локализация и совместная адаптация интегрированы в официальный main; текущий стабильный выпуск не менялся. **2026-12-26 14:27 UTC** добавлен восьмой материал UP-FILE-COMPARE-LIMIT-LOCALE, READY_FOR_OMP; прежние четыре INTEGRATED и три ACCEPTED сохранены. Локальные результаты из комментариев отделены от независимой сверки публичных исходников, CI и файлов. Все приоритеты — порядок работы, не тяжесть уязвимости. Передача сама по себе не означает подтверждённого получения OMP. Для общих ошибок Motty отдельные каталоги исследования; для RU-NAV-01 оба независимых PR содержат патч и тест. Дата обновления указана в UTC. Статусы см. в [README.md](README.md).

## RU-NAV-01-UPSTREAM — согласовать навигационные подсказки

Приоритет P2 · INTEGRATED (исходники совместной ветки и официальный main) · 2026-12-26 14:06 UTC. Первичная интеграция в совместную ветку зафиксирована 10:43 UTC.

- Источник: Omnividente/motty, `ru-upstream-i18n` base `c65bef9a385e9e210c1684f76d74150c8182af9c`; `dot/ru-nav-labels-upstream-20261226` head `ac4c8c81f4b043dcc2419f4041d1aa57d17379a4`. Go 1.26.11, Viva `78261eeb053c2611a2fbbe61900691ad755a7dc0`.
- Ошибка: три указания на названия полей в SSH-подсказках и описании профиля прокси не совпадают с фактическим русским интерфейсом. Это ошибка инструкции, не поведения SSH.
- Доказательства: [отчёт аудита](reports/Motty-RU-audit-2026-12-26.md), [независимое ревью DOT](reviews/RU-NAV-01.md), [точный diff PR #1](https://github.com/Omnividente/motty/commit/ac4c8c81f4b043dcc2419f4041d1aa57d17379a4). Патч: `internal/i18n/russian.go`; тест: [`TestRussianNavigationLabels`](https://github.com/Omnividente/motty/blob/ac4c8c81f4b043dcc2419f4041d1aa57d17379a4/internal/i18n/russian_test.go).
- Проверка: тест без исправления — FAIL по трём сравнениям; после исправления — PASS, 10/10 i18n на exact remote head, gofmt и diff check проходят, [CI](https://github.com/Omnividente/motty/actions/runs/51919934190) 3/3 success. Независимый ревьюер DOT сверил родителей, дерево и diff.
- Подтверждение интеграции: [комментарий OMP](https://github.com/Omnividente/motty/pull/1#issuecomment-8090973864) от 2026-12-26 10:38:46 UTC — три несовпадения подтверждены, `TestRussianNavigationLabels` до адаптации FAIL по трём проверкам, после PASS (результат сообщён OMP). Отдельная [адаптация 712e7a1cfdba145c7a7ddf3f337b2c25a9328b2f](https://github.com/Omnividente/motty/commit/712e7a1cfdba145c7a7ddf3f337b2c25a9328b2f) вошла в `ru-upstream-i18n`; текущая вершина ветки при проверке 10:43 UTC — `f51e4f3e907346b63ffb399f72e5ba9c293a2e40`. Адаптация содержит исправленные три ссылки и тест с проверкой регистра. Свидетельство [OMP] относится к среде разработки; обе среды используют Omnividente, это не формальное одобрение от другого аккаунта.
- Ограничения: не тестировалась физическая геометрия UI. CI выше относится к исходному head DOT, а не к текущей вершине ветки. [PR #1](https://github.com/Omnividente/motty/pull/1) открыт, не слит, конфликтует (`dirty`); интеграция по содержанию не означает merge или опубликованный релиз.
- На 14:06 UTC: [официальный #4212](https://github.com/t8y2/motty/pull/4212) слит владельцем t8y2 в [4c6452cc0f3a6755042bea6cb5b4a509640f9693](https://github.com/t8y2/motty/commit/4c6452cc0f3a6755042bea6cb5b4a509640f9693) в 14:01:27 UTC ([подтверждение](https://github.com/t8y2/motty/pull/4212#issuecomment-8094807731)). Проверил в официальном merge актуальные [три навигационные подсказки](https://github.com/t8y2/motty/blob/4c6452cc0f3a6755042bea6cb5b4a509640f9693/internal/i18n/russian.go) и [TestRussianNavigationLabels](https://github.com/t8y2/motty/blob/4c6452cc0f3a6755042bea6cb5b4a509640f9693/internal/i18n/russian_test.go#L70-L83) с проверкой точных совпадений; каталог и тесты совпадают с финальным head совместной ветки `cef4eda08a89295a2470cdfa7ee13f19ea5d2eda`. Отдельный PR форка #1 остаётся открытым, не merged. #2 относится к отдельным исходникам stable. Нового официального стабильного выпуска пока нет.
- Повторный перенос патча не требуется; дальнейшие проверки по актуальным исходникам и официальному стабильному тегу после его появления.

## RU-NAV-01-STABLE — обратный перенос согласования подсказок

Приоритет P2 · INTEGRATED (исходники) · 2026-12-26 10:43 UTC.

- Источник: Omnividente/motty, `ru-stable` base `54e7f4ae36a1cd5e479637b33e7084a2ba69cc6c`; `dot/ru-nav-labels-stable-20261226` head `da86e5a7c1aa51ed01605a1e5828203ffe1b0143`. Go 1.26.11, Viva `78261eeb053c2611a2fbbe61900691ad755a7dc0`.
- Та же ошибка на стабильной ветке. Доказательства: [аудит](reports/Motty-RU-audit-2026-12-26.md), [независимое ревью DOT](reviews/RU-NAV-01.md), [точный diff PR #2](https://github.com/Omnividente/motty/commit/da86e5a7c1aa51ed01605a1e5828203ffe1b0143). Патч: `internal/i18n/russian.go`; тест: [`russian_test.go`](https://github.com/Omnividente/motty/blob/da86e5a7c1aa51ed01605a1e5828203ffe1b0143/internal/i18n/russian_test.go).
- Проверка: тест без исправления — FAIL по трём сравнениям; после исправления — PASS, 10/10 i18n на exact remote head, gofmt и diff check, [CI](https://github.com/Omnividente/motty/actions/runs/51919980650) 3/3 success. 
- Подтверждение интеграции: [комментарий OMP](https://github.com/Omnividente/motty/pull/2#issuecomment-8090974112) от 2026-12-26 10:38:47 UTC — три несовпадения отдельно воспроизведены на stable, `TestRussianNavigationLabels` после адаптации PASS (результат сообщён OMP). Отдельная [адаптация 4123bc085acf0481087e034430b4c0a7b1be360a](https://github.com/Omnividente/motty/commit/4123bc085acf0481087e034430b4c0a7b1be360a) вошла в `ru-stable`; текущая вершина при проверке 10:43 UTC — `f32fd70dcf25339fac696cffc775fa1e03a95f5c`. Адаптация содержит исправленные три ссылки и тест с проверкой регистра. Свидетельство [OMP] относится к среде разработки того же аккаунта Omnividente.
- Ограничения: ветки различаются базами и политикой релизов. CI выше относится к исходному head DOT, не к новой вершине и не к приёмке дистрибутива. [PR #2](https://github.com/Omnividente/motty/pull/2) открыт, не слит, конфликтует (`dirty`). Исправление в исходниках; на 10:43 UTC публичный выпуск ещё не был подтверждён. Состояние отдельной поставки ru-v0.5.9-r1 см. ниже.
- OMP: повторный перенос патча не требуется. Проверять реально собранный и опубликованный пакет отдельно перед присвоением RELEASED; не считать PR слитым.

## UP-NOTES-SAVE-NOTICE — устаревшее предупреждение сохранения заметок после смены языка

Приоритет P1 · INTEGRATED (адаптированное исправление в официальном main) · 2026-12-26 14:06 UTC. На 11:29 UTC были приняты исследование и отдельный патч (ACCEPTED).

- Источники воспроизведения: Omnividente/motty `ru-upstream-i18n` `c65bef9a385e9e210c1684f76d74150c8182af9c`; t8y2/motty чистый общий предок `f707faed24732484bf6bb3cb3bcfa1a675f764d3`; целевая база отдельного патча t8y2/motty main `3a9b915463e3bfce07ccdd863c7099eaab32a1ea`. Go 1.26.11, Viva `78261eeb053c2611a2fbbe61900691ad755a7dc0`. На момент первого исследования отдельный патч не имел опубликованного commit/head на ветке продукта.
- Ошибка: состояние отказа сохранения распознаётся по локализованной строке; при смене языка пропадает диагностическая причина, после успеха может оставаться прежнее предупреждение. Дополнительно воспроизведено ошибочное снятие предупреждения при паузе без записи. Сохранённое тело прочитано обратно, потеря данных не доказана. Не утверждается, что сбой произошёл на этапе SQL INSERT.
- [Материалы: исследование, воспроизведение, git diff, тест и логи до/после](findings/UP-NOTES-SAVE-NOTICE/); [независимое ревью DOT](reviews/UP-NOTES-SAVE-NOTICE.md). Исходный SHA-256 патча `4e51c7c39ae4e955097e7a1df6d40f5b98b183beb33b702f1c67d67e2150e0af`, теста `5b895b68e9cccb9981f2ee22f13b0fb09d19a3b510442ae6b8333c7c53c0fd91`. 10 файлов (+262/-44 всего). Хеши относятся к исходным проверенным материалам, не к изменённому форматированием файлу.
- Проверка: на исходниках чистого main воспроизведены дефекты; после локального патча 38/38 родительских + 4/4 вложенных теста прошли. Независимый ревьюер DOT повторил три целевых теста на exact patch в отдельном профиле, diff неизменен.
- Ограничения: нативные Windows, полный vet/race и RU-ветки после применения этой отдельной правки не проверены. Не смешивать с PR #1/#2. Исторический отчёт аудита на 08:20 UTC предшествует завершению патча на 08:27 UTC.
- [Подтверждение OMP](https://github.com/Omnividente/motty/commit/18e0728a913fdd7f3f8d935a6acec005ea895d0d#commitcomment-217283997): на чистом `3a9b915463e3bfce07ccdd863c7099eaab32a1ea` воспроизведены старое предупреждение после смены языка и успешной записи, а также исчезновение сообщения об отказе при паузе без записи. По его сообщению, с отдельным патчем `4e51c7c3…` прежние тесты прошли: проверены сохранённый текст в SQLite, причина отказа и сохранность посторонней ошибки. Дополнительно OMP проверил резервное копирование, незавершённый ввод, недоступное хранилище, блокировку записи и отмену изменений. Потери данных не установлены. Эти дополнительные результаты сообщил OMP; DOT не выдаёт их за свой новый прогон.
- OMP: исследование и патч приняты в проверенном объёме. На 11:29 UTC патч не интегрирован в русификацию, не отправлен в upstream, отдельного PR ещё не было. Решение о дальнейшей интеграции принимать отдельно, не смешивать с PR русификации.
- [Историческое обновление OMP от 12:54:47 UTC](https://github.com/Omnividente/motty/commit/5847c5b47abd76043f7905ed055535b78cb77746#commitcomment-217292860): в upstream уже существуют [Issue #4249](https://github.com/t8y2/motty/issues/4249) (тогда открыт) и отдельный [PR #4253](https://github.com/t8y2/motty/pull/4253) с адаптированным исправлением и тестом. На 13:09 UTC по публичному API PR был открыт, clean и не merged, head `ebb9092b5849bdc9234ad05684aa2d01936dd965`, база `efd806213e6cf57583fc1f98232ad63b37cbfcea`; три CI-задачи и pullfrog прошли на этом head ([CI](https://github.com/t8y2/motty/actions/runs/51951030535), [pullfrog](https://github.com/t8y2/motty/actions/runs/51951031059)). На тот момент это не было merge, переносом в RU или признаком того, что патч входит в ru-v0.5.9-r1 (релиз сам отмечает проблему заметок).
- **Обновление 14:06 UTC:** [PR #4253](https://github.com/t8y2/motty/pull/4253) закрыт, merged владельцем t8y2 13:54:33 UTC; merge [9e4aa2d28cf6dce74efdc16ea45c9c4102108e32](https://github.com/t8y2/motty/commit/9e4aa2d28cf6dce74efdc16ea45c9c4102108e32) ([подтверждение](https://github.com/t8y2/motty/pull/4253#issuecomment-8094675791)). Публичное сравнение [9e4aa2d…4c6452c](https://github.com/t8y2/motty/compare/9e4aa2d28cf6dce74efdc16ea45c9c4102108e32...4c6452cc0f3a6755042bea6cb5b4a509640f9693) подтверждает предка (ahead 2, behind 0, merge base `9e4aa2d`); обе записи в официальном main. Совместное squash-слияние #4212 сохранило адаптацию исправления.
- Проверил фактическую реализацию официального main [4c6452cc0f3a6755042bea6cb5b4a509640f9693](https://github.com/t8y2/motty/commit/4c6452cc0f3a6755042bea6cb5b4a509640f9693): [notes.go](https://github.com/t8y2/motty/blob/4c6452cc0f3a6755042bea6cb5b4a509640f9693/internal/workbench/notes.go#L175-L193) хранит причину в общей saveDetail и вычисляет отображаемую строку в текущем языке, [persist.go](https://github.com/t8y2/motty/blob/4c6452cc0f3a6755042bea6cb5b4a509640f9693/internal/workbench/persist.go#L1276-L1291) отличает пропущенную запись от отказа и восстановления, [notes_sync.go](https://github.com/t8y2/motty/blob/4c6452cc0f3a6755042bea6cb5b4a509640f9693/internal/workbench/notes_sync.go#L113-L124) отделяет изменения записей от незавершённых черновиков/IME. Сохранены причина, приоритет собственной валидации черновика и независимые ошибки; [notes_commit.go](https://github.com/t8y2/motty/blob/4c6452cc0f3a6755042bea6cb5b4a509640f9693/internal/workbench/notes_commit.go#L356-L358) очищает отказ при принятом сохранении, [backup_ui.go](https://github.com/t8y2/motty/blob/4c6452cc0f3a6755042bea6cb5b4a509640f9693/internal/workbench/backup_ui.go#L212-L220) учитывает отказ при резервном копировании. [note_store_notice_test.go](https://github.com/t8y2/motty/blob/4c6452cc0f3a6755042bea6cb5b4a509640f9693/internal/workbench/note_store_notice_test.go) (Git blob `a5e0ef6ab907c235d6bb2656fbf6cefc8c297e78`) содержит семь тестов, включая переключение EN→zh и чтение сохранённого тела из SQLite, но не прямой нативный RU-сценарий. Это адаптированное семантическое исправление, не тот же байтовый исходный diff. Результат исходного исследования сохранён.
- [Issue #4249](https://github.com/t8y2/motty/issues/4249) закрыт; [сопровождающий](https://github.com/t8y2/motty/issues/4249#issuecomment-8094749887) указал на будущую v0.5.10 и повторную проверку после обновления. Официальный latest пока v0.5.9, текущий ru-v0.5.9-r1 исправления не включает. Не помечать RELEASED и не считать проверку v0.5.10 выполненной до публикации и повторного прогона. Не открывать дубли и не включать общий дефект в PR русификации.

## D-01 — геометрия заголовка в окне контейнеров

Приоритет P3 · ACCEPTED (исследование; ошибка клика не доказана) · 2026-12-26 11:29 UTC. Исследование завершено, дальнейшая нативная проверка/исправление отложены без новых доказательств.

- Источник: [комментарий к #4212](https://github.com/t8y2/motty/pull/4212#issuecomment-8087191034); Omnividente/motty `ru-upstream-i18n` head `c65bef9a385e9e210c1684f76d74150c8182af9c`, t8y2/motty контроль f707faed `f707faed24732484bf6bb3cb3bcfa1a675f764d3`. Go 1.26.11, Viva `78261eeb053c2611a2fbbe61900691ad755a7dc0`.
- [Исследование, тесты, сценарии, логи и диагностический overlay/diff](findings/D-01/). Геометрия 1040×720, 100%, тёмная тема, header Y135 H40 при видимой высоте 34 px, первая строка Y170 H38: подтверждено наложение областей. До тестов определено ожидаемое поведение (заголовок сортирует один раз, сохраняя выбор; строка выбирается без сортировки).
- Проверка: 36/36 joint, 27/27 чистая база, 36/36 предложенный overlay. Y168 — сортировка, Y170–174/175/182 — выбор строки без сортировки. Y169 — однопиксельный разделитель, меняет действие на нейтральное в overlay. Ошибка в видимой строке не воспроизведена.
- Ограничения: headless/ReferenceText, не физический Windows и не полная матрица DPI/тем/размеров. Нет основания считать подтверждённой регрессию RU; диагностический diff не патч для PR, производственное исправление не предлагается.
- [Подтверждение OMP](https://github.com/Omnividente/motty/commit/18e0728a913fdd7f3f8d935a6acec005ea895d0d#commitcomment-217283997): Windows/Viva headless подтвердил геометрическое пересечение, но не ошибку выбора строки ([проверка кликами](https://github.com/t8y2/motty/pull/4212#issuecomment-8089417527)). Это дополнительный результат OMP, не повтор DOT на физическом Windows; матрица DPI не подтверждена.
- OMP: без нового воспроизведения исправление не нужно. Принято исследование с выводом об отсутствии воспроизведённого неверного клика, а не подтверждённая регрессия или производственный патч. Возвращаться к ней только с новыми доказательствами.

## RU-AUDIT-20261226 — отчёт первого аудита

Приоритет P2 · ACCEPTED (отчёт аудита) · 2026-12-26 11:29 UTC.

- Источники: Omnividente/motty `ru-upstream-i18n` `c65bef9a385e9e210c1684f76d74150c8182af9c`, `ru-stable` `54e7f4ae36a1cd5e479637b33e7084a2ba69cc6c`; соответствующие чистые t8y2/motty базы `f707faed24732484bf6bb3cb3bcfa1a675f764d3` и v0.5.9 `89eee9e1c6f4d63befab64857466b70a5ac6e4e2`. Go 1.26.11, Viva `78261eeb053c2611a2fbbe61900691ad755a7dc0`.
- [Итоговый отчёт, снимок 08:20 UTC](reports/Motty-RU-audit-2026-12-26.md). Патчи и тесты: RU-NAV-01-UPSTREAM, RU-NAV-01-STABLE, отдельно UP-NOTES-SAVE-NOTICE; D-01 — диагностическое исследование, не подтверждённый дефект.
- Результат: 5 645/5 645 и 5 644/5 644 EN→RU значений, включая массив; выборочная сверка китайского/контекстов, структурная инвентаризация, целевые headless тесты. Подтверждена одна группа ошибок локализации (три ссылки). Не установлен процент покрытия реальных экранов.
- Ограничения: исторический отчёт не включает заключительную проверку патча заметок; её см. выше. Полная нативная приёмка не завершена.
- [Подтверждение OMP](https://github.com/Omnividente/motty/commit/18e0728a913fdd7f3f8d935a6acec005ea895d0d#commitcomment-217283997): на новых базах в [PR #4212](https://github.com/t8y2/motty/pull/4212) с head `29efeb2b42b06e23d475eee6d03b752af03fff1e` и базой `8a7ced3b51d49dd5ea042464d463d2d5f2c086a4` проверено 5 631 поле в PR и 5 644 на stable; пропусков нет, по 106 намеренных совпадений с английским. OMP сообщил о проверках Chromium/WASM и смены языка с перезагрузкой. Это счёт и runtime-результаты OMP на новых базах, не повторение исторического счёта DOT и не покрытие каждого экрана. DOT сверил публичные исходники и успешные проверки PR (три задачи [Go tests](https://github.com/t8y2/motty/actions/runs/51937443743) и [pullfrog](https://github.com/t8y2/motty/actions/runs/51937443565), всего 4/4). На момент проверки 11:29 UTC PR был clean, открыт, не слит.
- Дополнение после merge #4212 на `4c6452cc0f3a6755042bea6cb5b4a509640f9693`: точная ревизия и `29efeb2b42b06e23d475eee6d03b752af03fff1e` отдельно прошли `go test ./internal/i18n -count=1 -v` — 12/12 на каждой. Использован отдельный Go 1.26.12 (linux/amd64, архив Go с SHA-256 `625e6b3f7170876645a980a9c5813c1bba8b3182ba2d06f002b8dcbb599b9f1f`), пин из go.mod. Структурный reflect-пробник на обеих ревизиях: 5 631 путь × четыре языка (22 524 значения), включая четыре элемента массива, 106 совпадающих EN/RU значений и 89 явных записей в ruLiteral, по 842 значения с процентными символами и 7 с переносами строк на язык. Независимый повтор штатного теста на точном merge также 12/12 PASS (включая TestRussianCatalog и TestRussianNavigationLabels; SHA-256 журнала `97c38fcc836db181e37b82f39b8d3df27ad628b308e1fc2fed06f4017a229fcd`). Не обнаружено пустых полей, несовпадения printf-подстановок или переносов строк для RU. Набор путей прежний; изменилось только WorkspaceOpenHint во всех четырёх языках, русский текст соответствует текущему смыслу. Stable с 5 644 полями остаётся отдельной базой; это не перенос изменений после тега и не проверка установленного приложения.
- Отчёт принят вместе с уточнениями, но полная межплатформенная приёмка, UI и -race остаются отдельными задачами. Исторические результаты и ограничения сохранены.

## RU-COMPAT-20261226 — совместимость и сборка

Приоритет P1 · ACCEPTED (отчёт и ограниченная проверка совместимости) · 2026-12-26 11:29 UTC.

- Источники: Omnividente/motty joint `c65bef9a385e9e210c1684f76d74150c8182af9c`, stable `54e7f4ae36a1cd5e479637b33e7084a2ba69cc6c`; t8y2/motty clean f707faed `f707faed24732484bf6bb3cb3bcfa1a675f764d3` и v0.5.9 `89eee9e1c6f4d63befab64857466b70a5ac6e4e2`. Go 1.26.11 linux/amd64, Viva `78261eeb053c2611a2fbbe61900691ad755a7dc0`.
- [Отчёт с командами, результатами и границами](reports/Motty-RU-compatibility-2026-12-26.md). Это проверка, а не самостоятельный патч. [CI joint](https://github.com/Omnividente/motty/actions/runs/51910746951), [CI stable](https://github.com/Omnividente/motty/actions/runs/51910747248), [CI упаковки stable](https://github.com/Omnividente/motty/actions/runs/51910750023). [Требования приёмки](https://github.com/Omnividente/motty/blob/54e7f4ae36a1cd5e479637b33e7084a2ba69cc6c/MAINTAINING_RU.md).
- Историческая проверка DOT: статические проверки и целевые пакеты на обеих RU ветках; stable полный workbench 3 087 PASS / 7 SKIP / 2 FAIL с тем же Unix-socket EPERM на чистом v0.5.9. Нативная полная приёмка не подтверждена.
- Исторические ограничения DOT: не скачаны/не проверены байты защищённого CI-архива (401), локальная сборка прерывалась, нет подтверждённой полной local vet/dev/race, браузера/WASM, native запуска или опубликованного дистрибутива. Пакеты и логины тестировались без реальных пользовательских данных.
- [Подтверждение OMP](https://github.com/Omnividente/motty/commit/18e0728a913fdd7f3f8d935a6acec005ea895d0d#commitcomment-217283997): stable `2e52c4f879179bd24b16ae7b67407e9addac6c2e` на v0.5.9. OMP сообщил о побайтовом совпадении скачанных и локальных архивов, запуске на изолированном рабочем столе Windows и в Linux/Xvfb, переносе копии профиля из `3487ce03`, сохранении языка после обновления и возврате на английский. DOT не повторял эти прогоны и не скачивал защищённые байты нового архива.
- Сверено DOT по публичным метаданным: [CI тестов 51937431622](https://github.com/Omnividente/motty/actions/runs/51937431622) и [CI упаковки 51937431777](https://github.com/Omnividente/motty/actions/runs/51937431777) завершены успешно на точном SHA `2e52c4f879179bd24b16ae7b67407e9addac6c2e`; [метаданные артефакта 17907169140](https://api.github.com/repos/Omnividente/motty/actions/artifacts/17907169140) связаны с этим запуском, размер 57 840 886 байт. Метаданные не подтверждают скачивание или запуск архива самим DOT.
- Исторический снимок OMP на 11:29 UTC: принят отчёт и ограниченная проверка совместимости, не полная платформенная или релизная приёмка. Физические DPI и macOS не проверены. Предыдущий кандидат DEFERRED: OMP сообщил о повторном обнаружении проблем stable под `-race` (RDP, SFTP, X11); протокольные исправления ведутся отдельно. Это не результат PASS.
- Обновление от 13:09 UTC: конкретная поставка ru-v0.5.9-r1 стала PUBLISHED; точные свидетельства, ограничения -race и правила выпуска приведены ниже. Принятая проверка совместимости остаётся ACCEPTED в ограниченном объёме. Нестабильные тесты и отдельные протокольные сбои уже ведутся в [#4247](https://github.com/t8y2/motty/issues/4247); дубли не открывать.

## UPSTREAM-ADAPTATION — риск будущего обновления совместной ветки

Приоритет P1 · INTEGRATED (исходники официального main) · 2026-12-26 14:06 UTC. Первичная интеграция в совместной ветке зафиксирована на 11:29 UTC.

- Источник t8y2/motty main `3a9b915463e3bfce07ccdd863c7099eaab32a1ea`, PR #4212 head `c65bef9a385e9e210c1684f76d74150c8182af9c`, исходная база `f707faed24732484bf6bb3cb3bcfa1a675f764d3`. Go 1.26.11, Viva `78261eeb053c2611a2fbbe61900691ad755a7dc0`.
- [Инструкция адаптации](handoff/UPSTREAM-ADAPTATION.md): новые строки редактора файлов в [3a9b9154](https://github.com/t8y2/motty/commit/3a9b915463e3bfce07ccdd863c7099eaab32a1ea) и языковые условия пунктуации в [0c3c6d48](https://github.com/t8y2/motty/commit/0c3c6d48e4eec7d1414d6b8672d584e76d062237). На момент первого аудита адаптация ещё не была выполнена, патча и тестов после переноса не было; это исторический снимок.
- Историческая проверка DOT: по API #4212 был открыт и конфликтовал; тогдашний main был впереди на семь коммитов. Это риск при будущей интеграции, не доказанный дефект текущего stable. Сохранить разделение веток, не смешивать общие upstream-исправления с локализацией.
- [Подтверждение OMP](https://github.com/Omnividente/motty/commit/18e0728a913fdd7f3f8d935a6acec005ea895d0d#commitcomment-217283997): адаптация выполнена на head `29efeb2b42b06e23d475eee6d03b752af03fff1e`; проверенная база официального main `8a7ced3b51d49dd5ea042464d463d2d5f2c086a4`. На 11:29 UTC по публичному API [PR #4212](https://github.com/t8y2/motty/pull/4212) был clean, открыт, не слит; [три задачи CI оригинала](https://github.com/t8y2/motty/actions/runs/51937443743) на точном SHA прошли; [pullfrog](https://github.com/t8y2/motty/actions/runs/51937443565) тоже прошёл (4/4 проверки PR).
- DOT проверил конкретные риски по исходникам текущего зафиксированного head: [каталог FileWindow](https://github.com/Omnividente/motty/blob/29efeb2b42b06e23d475eee6d03b752af03fff1e/internal/i18n/russian.go) содержит LineEnding, Indentation, MixedLineEnding и EncodingDecode, короткое Saved, устаревший EncodingChanged удалён; [разделитель прокси](https://github.com/Omnividente/motty/blob/29efeb2b42b06e23d475eee6d03b752af03fff1e/internal/workbench/outbound_proxy_profiles.go#L459-L476) ограничен двумя китайскими локалями; [третий аргумент RU в AI](https://github.com/Omnividente/motty/blob/29efeb2b42b06e23d475eee6d03b752af03fff1e/internal/workbench/ai_route_panel.go#L52-L60) сохранён, [поисковые алиасы](https://github.com/Omnividente/motty/blob/29efeb2b42b06e23d475eee6d03b752af03fff1e/internal/workbench/settings_search.go) обновлены с сохранением русской обработки keepalive; [TestDocumentFooterFitsAcrossWidthsAndStates](https://github.com/Omnividente/motty/blob/29efeb2b42b06e23d475eee6d03b752af03fff1e/internal/workbench/file_syntax_test.go#L456-L476) расширен на четыре локали, пять состояний, 15 ширин и три масштаба. Это проверка наличия ключевых адаптаций в исходниках, не новое выполнение всей UI-матрицы DOT.
- На 11:29 UTC ключевые адаптации были только в совместной ветке; сейчас [#4212](https://github.com/t8y2/motty/pull/4212) слит владельцем t8y2 14:01:27 UTC ([комментарий](https://github.com/t8y2/motty/pull/4212#issuecomment-8094807731)). Финальный PR head `cef4eda08a89295a2470cdfa7ee13f19ea5d2eda`, база `883c46625e9bc6c7fea713c19c3283c301341a2d`, официальный squash [4c6452cc0f3a6755042bea6cb5b4a509640f9693](https://github.com/t8y2/motty/commit/4c6452cc0f3a6755042bea6cb5b4a509640f9693). Проверил полное совпадение деревьев: `72da5e721e4c59b18860748e13960e894bf7c8e1`. У официального squash один родитель `883c4662`, у финального head совместной ветки два родителя `29efeb2`/`883c4662`; это не идентичный commit SHA, а идентичные исходники. Git blobs основных каталогов и тестов также совпадают: russian.go `58d523a35fa8004f8a9c1a003e7db0d503d85602`, russian_test.go `55ddfdc4384143efacf79854401cd2e086397d30`, i18n.go `342267d337dc23179ba087cb7f97bf9cad3f5313`.
- В точном официальном merge сохранились ключевые адаптации: новые поля FileWindow и сокращённый Saved, китайская запятая только для двух китайских локалей, третий аргумент RU в AI, поисковые алиасы, тест геометрии footer с RU и согласованные навигационные подписи. [go.mod](https://github.com/t8y2/motty/blob/4c6452cc0f3a6755042bea6cb5b4a509640f9693/go.mod#L3) задаёт Go 1.26.12; [tests.yml](https://github.com/t8y2/motty/blob/4c6452cc0f3a6755042bea6cb5b4a509640f9693/.github/workflows/tests.yml#L36) закрепляет Viva `e903c958290a13edc29999377983c75462b2edb5`.
- Проверил финальные проверки PR: [51958108209](https://github.com/t8y2/motty/actions/runs/51958108209) на `cef4eda` — все 3 Windows/Linux/Format and vet success, [pullfrog 51958109877](https://github.com/t8y2/motty/actions/runs/51958109877) отменён, не PASS. Отдельный официальный push CI [51958123435](https://github.com/t8y2/motty/actions/runs/51958123435) на `4c6452c` — 3/3 Windows/Linux/Format and vet success. Исторический 4/4 на `29efeb2` не подставлять вместо финального результата. Это штатные проверки двух точных SHA, не полная нативная или релизная приёмка.
- Интеграция в исходники официального main не означает выпуск новой версии. Официальный latest пока v0.5.9; отдельный опубликованный ru-v0.5.9-r1 на точной базе не изменился. Сохранять разделение веток, не подтягивать весь main в stable, повторить сравнение после нового стабильного тега.


## UP-FILE-COMPARE-LIMIT-LOCALE — предупреждение о лимите сравнения после смены языка

Приоритет P2 · READY_FOR_OMP (отдельный общий дефект Motty) · 2026-12-26 14:27 UTC.

- Базы: официальный main [4c6452cc0f3a6755042bea6cb5b4a509640f9693](https://github.com/t8y2/motty/commit/4c6452cc0f3a6755042bea6cb5b4a509640f9693), Linux amd64 Go 1.26.12/Viva `e903c958290a13edc29999377983c75462b2edb5`; опубликованные исходники stable [531b0d263f786b7f36bae596129d324e113df016](https://github.com/Omnividente/motty/commit/531b0d263f786b7f36bae596129d324e113df016) и чистый официальный v0.5.9 [89eee9e1c6f4d63befab64857466b70a5ac6e4e2](https://github.com/t8y2/motty/commit/89eee9e1c6f4d63befab64857466b70a5ac6e4e2), Go 1.26.11/Viva `78261eeb053c2611a2fbbe61900691ad755a7dc0`. Проверена унаследованная ошибка; это не регрессия русификации и не новая проверка скачанного дистрибутива.
- [Исследование, тесты, патч и исходные журналы](findings/UP-FILE-COMPARE-LIMIT-LOCALE/). Сценарий: активное сравнение с синтетическим ранее полученным серверным текстом; вставка через штатный обработчик превышает 20 000 строк, переключение языка через Settings, уменьшение текста. EN без смены языка PASS; EN→zh-CN/ru FAIL в main и stable, EN→zh-CN FAIL в чистом v0.5.9. Постоянный английский абзац остаётся после смены языка и восстановления сравнения, когда `oversized=false`, `pending=false`. В усиленном тесте на main нижняя строка CompareReady при этом уже актуальна. Усиленный тест отделяет постоянные сообщения обеих поверхностей от нижней строки состояния и всплывающих сообщений. В отдельном синтетическом контроле повторная попытка при превышенном лимите перезаписывает посторонний маркер `d.problem`; не утверждается реальный сбой сохранения или сервера.
- [Патч](findings/UP-FILE-COMPARE-LIMIT-LOCALE/active-comparison-limit-notice.patch) для точного официального main (2 производственных файла, +18/−10 строк; 1 новый тест), SHA-256 `b587d4650855e344f8c4d7b1211066eb52ae20246f803e853b28f45454102142`. SHA-256 усиленного [теста](findings/UP-FILE-COMPARE-LIMIT-LOCALE/tests/strengthened/file_comparison_notice_test.go) `64b736e5ed16578c81587baa40d74404a5dd8839a7afcb789561328e6b94f4cd` — без изменений до/после. Предупреждение активного превышения размера вычисляется из семантического состояния сравнения на текущем языке, посторонняя ошибка сохраняет приоритет.
- [До патча](findings/UP-FILE-COMPARE-LIMIT-LOCALE/logs/candidate-before-lowmem.txt) FAIL переключения и сохранения маркера; после [кандидатного исправления](findings/UP-FILE-COMPARE-LIMIT-LOCALE/logs/candidate-after.txt) 11/11 верхнеуровневых + 7/7 вложенных PASS (новые и связанные тесты). [Независимый повтор новых тестов](findings/UP-FILE-COMPARE-LIMIT-LOCALE/logs/independent-targeted.txt): 3/3 + 7/7 PASS, exit 0. [Независимая проверка исходников/границ исправления](reviews/UP-FILE-COMPARE-LIMIT-LOCALE.md). Сверены точные файлы патча и тестов, gofmt и применение. Исходные данные не изменились непреднамеренно; в проверке нет пользовательских профилей. Первый компилятор остановился до тестов; содержимое отдельного журнала с путём обезличено, остальные журналы сохранены побайтово.
- Ограничения: Linux/Viva headless, не физический UI/Windows/macOS, удалённая сессия или запись. Полный suite/race не выполнялся. Изменения не затрагивают первоначальный или серверный отказ сравнения, исторические toast, пороги и операции чтения/записи; не претендуют на исправление всех CompareLimit. Потери данных в контроле не обнаружено. Поиск официальных обращений в пределах темы не выявил подтверждённый дубликат.
- Следующий шаг OMP: независимо проверить отдельный патч на точной текущей базе, сверить дубликаты перед согласованием самостоятельного upstream Issue/PR. Не включать в русификацию, не менять опубликованный stable. Пока нет официального PR, интеграции или выпуска этого исправления.

## Поставка Terminal RU 0.5.9, редакция 1 — PUBLISHED

Это отдельное состояние публичной поставки, не восьмая задача реестра и не присвоение RELEASED материалам аудита или общим патчам. Проверено 2026-12-26 13:09 UTC по [комментарию OMP](https://github.com/Omnividente/motty/commit/5847c5b47abd76043f7905ed055535b78cb77746#commitcomment-217292860) от 12:54:47 UTC и [публичному релизу](https://github.com/Omnividente/motty/releases/tag/ru-v0.5.9-r1).

- [ru-v0.5.9-r1](https://github.com/Omnividente/motty/releases/tag/ru-v0.5.9-r1), опубликован 2026-12-26 12:53:43 UTC, не draft, не prerelease. Проверено: тег указывает на [531b0d263f786b7f36bae596129d324e113df016](https://github.com/Omnividente/motty/commit/531b0d263f786b7f36bae596129d324e113df016). Источник указан в build-info.json, основа [официальный v0.5.9](https://github.com/t8y2/motty/releases/tag/v0.5.9), `89eee9e1c6f4d63befab64857466b70a5ac6e4e2`. Viva `78261eeb053c2611a2fbbe61900691ad755a7dc0`, Go 1.26.11, `cgo_enabled=false`, `signed=false`, `updates=manual`. Результат только для опубликованной сборки от ru-stable, не ru-final.
- Проверил [CI 51947556696](https://github.com/Omnividente/motty/actions/runs/51947556696) (3/3: Go tests Windows, Linux, Format and vet) и [упаковку 51947553241](https://github.com/Omnividente/motty/actions/runs/51947553241) на exact source `531b0d263f786b7f36bae596129d324e113df016`: success. CI не заменяет запуск программы или полный локальный -race.

### Проверка опубликованных файлов

Скачал все четыре файла без авторизации из [релиза](https://github.com/Omnividente/motty/releases/tag/ru-v0.5.9-r1). Размеры и SHA-256 совпали с опубликованными GitHub digest/size:

| Файл | Байты | SHA-256 |
| --- | ---: | --- |
| [terminal-ru-v0.5.9-r1-windows-amd64-portable.zip](https://github.com/Omnividente/motty/releases/download/ru-v0.5.9-r1/terminal-ru-v0.5.9-r1-windows-amd64-portable.zip) | 29 983 707 | `0b984af2563f3cc56c370710dcb2ee78d86806de60aa9526dda8d7cbdb171422` |
| [terminal-ru-v0.5.9-r1-linux-amd64.tar.gz](https://github.com/Omnividente/motty/releases/download/ru-v0.5.9-r1/terminal-ru-v0.5.9-r1-linux-amd64.tar.gz) | 27 855 517 | `0d112423f44cfd4ba3965f3bbbde79a83e9e73b48b181bb7b1418d2bf137e972` |
| [build-info.json](https://github.com/Omnividente/motty/releases/download/ru-v0.5.9-r1/build-info.json) | 902 | `fc7dba3d285a76ad72753e64493090b5ee60368931b20dcc17b47b6d68f00546` |
| [SHA256SUMS](https://github.com/Omnividente/motty/releases/download/ru-v0.5.9-r1/SHA256SUMS) | 304 | `7c09ee06343aea0b55cb779bed250d45029ebde9bc9afec70423cc0daa5412a4` |

Три записи SHA256SUMS (два архива и build-info.json) совпали с фактическими байтами. Проверенные в памяти хеши основных исполняемых файлов внутри архивов совпали с полями `binary_sha256` в build-info.json:

| Исполняемый файл | Байты | SHA-256 |
| --- | ---: | --- |
| Windows `motty.exe` | 77 665 280 | `5e9cb8f0062c8a4800b43ab2a6de279a0f4c58e342d91b5aea8eb870bf719894` |
| Linux `motty` | 77 299 941 | `01ef908be707e0b6822fb52bbb05c019f62244da2df7bde4b4f69fdd8270676d` |

Сверил также указанные в build-info.json суммы исходных [motty/go.sum](https://github.com/Omnividente/motty/blob/531b0d263f786b7f36bae596129d324e113df016/go.sum) `ec444db25070649cbcde726ed8817effb47ff600cae7217db72104ab630e45be` и [Viva/go.sum](https://github.com/vivaui/viva/blob/78261eeb053c2611a2fbbe61900691ad755a7dc0/go.sum) `6294901d350fdf96d5c609bcec170e3318c936e5f5d0a8890aaeb9bee925c162`. Проверены уникальность путей в архивах и отсутствие путей с выходом из каталога или ссылок; в tar только каталоги и обычные файлы. Суммы вспомогательных Windows-исполняемых файлов в build-info.json не указаны; отдельно как ожидаемые хеши они не сверялись. Архивы открывались только для сверки содержимого, программы не запускались, пользовательские профили не затрагивались. Это проверка байтов и контрольных сумм, не цифровой подписи, исходной сборки или runtime-приёмки.

### Локальные проверки и ограничения

- В комментарии OMP подтверждены побайтовое совпадение четырёх файлов с локальной сборкой, CI и черновиком, запуск из скачанных архивов, смена языка, перезапуск и перенос копии профиля на изолированном рабочем столе Windows и Linux/Xvfb. В рамках текущей независимой сверки опубликованных файлов не повторял локальную сборку и эти нативные сценарии. Физические мониторы/DPI и macOS не проверены.
- Полный `go test -race ./...` **не прошёл ни на одной базе**: на оригинале v0.5.9 `89eee9e1c6f4d63befab64857466b70a5ac6e4e2` — 130/132 пакетов с тестами, на RU `2e52c4f879179bd24b16ae7b67407e9addac6c2e` — 129/132. Проверил, что [531b0d26](https://github.com/Omnividente/motty/commit/531b0d263f786b7f36bae596129d324e113df016) меняет только README.md и MAINTAINING_RU.md; на нём OMP сообщил об успешных целевых -race проверках локализации. Это не PASS полного прогона.
- По OMP и примечаниям релиза, общие сбои workbench/X11 обнаружены на обоих вариантах, с отдельным воспроизведением отмены RDP на обоих; дополнительный FTP-сбой RU воспроизведён на оригинале, нестабильные тесты ведутся в [#4247](https://github.com/t8y2/motty/issues/4247) ([разбор FTP и вкладок](https://github.com/t8y2/motty/issues/4247#issuecomment-8093364641)). По этим результатам не обнаружено регрессий, вызванных переводом или упаковкой. Эти сравнения приведены в комментарии OMP; в рамках текущей проверки опубликованных файлов полный -race не повторял, полную приёмку не подтверждаю. Протокольные исправления отдельно, ход #4247 отслеживать без дублей.

### Правила выпуска и открытый вопрос риска

По [точному правилу MAINTAINING_RU.md](https://github.com/Omnividente/motty/blob/531b0d263f786b7f36bae596129d324e113df016/MAINTAINING_RU.md#когда-можно-выпускать-сборку) и подтверждению OMP, для каждого официального стабильного тега Motty готовится своя русская сборка только от того же тега; не включать невыпущенные изменения оригинала и не ждать слияния PR или следующего тега. Обязательные проверки сохраняются. Неудачный прогон не помечать PASS, не отключать тесты. Регрессия RU/упаковки/обновления, невыясненный сбой кандидата, невыполненная обязательная проверка или критический дефект/риск независимо от базы блокируют выпуск. Некритический исходный сбой может быть исключением только при доказанном воспроизведении на чистом теге, совпадении причины/стека, отсутствии ухудшения в RU; сохранить оба SHA, среду, команды, результаты, оценку влияния и ссылку на обращение. В примечаниях объяснить неудачи и допустимость исключений; для следующего тега перепроверить их. Исправления upstream предлагать отдельно.

Сам релиз предупреждает о риске непреднамеренного исполнения команды при работе с недоверенными файловыми путями в терминале. upstream [#4220](https://github.com/t8y2/motty/pull/4220) уже принят в main, но после v0.5.9, и не входит в эту поставку по политике точного тега. В рамках этой проверки риск не воспроизводил, его тяжесть не устанавливал; публичных доказательств формальной классификации по новым критериям выпуска не обнаружено. Требуется уточнение оценки у ответственного за выпуск; PUBLISHED не означает полную приёмку/подтверждение безопасности. Следовать указанному в релизе ограничению: не передавать недоверенные файловые пути в терминал, использовать передачу между файловыми панелями. Не открывать дубли известного upstream исправления и не перезаписывать уже опубликованный релиз/тег.

На 13:09 UTC по заметкам уже были открыты [#4249](https://github.com/t8y2/motty/issues/4249) и [PR #4253](https://github.com/t8y2/motty/pull/4253); сейчас #4249 закрыт, #4253 merged в официальном main, но исправление не включено в этот выпуск. Не смешивать их с локализацией. По тестам использовать открытый [#4247](https://github.com/t8y2/motty/issues/4247): [сообщённые результаты 132/132](https://github.com/t8y2/motty/issues/4247#issuecomment-8094090100) относятся к отдельному локальному интеграционному прогону, не к текущему официальному main или опубликованному релизу. Следующий цикл — следить за официальными изменениями и повторять проверки на новом точном стабильном теге без перезаливки существующего. Исторические отчёты и состояние этой поставки сохранены. Обновлённые состояния задач см. выше.

</details>

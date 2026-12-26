# Terminal RU

[![Проверки Windows и Linux](https://github.com/Omnividente/motty/actions/workflows/tests.yml/badge.svg?branch=ru-stable)](https://github.com/Omnividente/motty/actions/workflows/tests.yml) [![Сборка архивов](https://github.com/Omnividente/motty/actions/workflows/ru-packages.yml/badge.svg?branch=ru-stable)](https://github.com/Omnividente/motty/actions/workflows/ru-packages.yml)

Неофициальная сборка [Motty](https://github.com/t8y2/motty) с русским интерфейсом для Windows и Linux. В одном окне можно открыть терминал, подключиться по SSH, передать файлы по SFTP, настроить проброс портов и работать с удалённым рабочим столом по RDP или VNC.

[Выпуски и загрузка](https://github.com/Omnividente/motty/releases) · [Сообщить об ошибке перевода](https://github.com/Omnividente/motty/issues/new?template=translation.md) · [PR № 4212 в Motty](https://github.com/t8y2/motty/pull/4212) · [Original README](https://github.com/t8y2/motty/blob/v0.5.9/README.md)

![Хосты по группам, фильтры и быстрые действия](docs/ru/hosts.png)

## Как запустить

Ветка `ru-stable` основана на [Motty v0.5.9](https://github.com/t8y2/motty/releases/tag/v0.5.9). Архивы появляются на странице выпусков только после проверки. Пока полная проверка `go test -race ./...` выявляет гонки данных, в том числе на исходной версии Motty, архивы остаются в закрытом черновике. Кнопки **Source code** на GitHub скачивают исходники, а не готовую программу.

| Платформа | Архив | Запуск |
| --- | --- | --- |
| Windows 10/11 x64 | `terminal-ru-v0.5.9-r1-windows-amd64-portable.zip` | Распакуйте весь ZIP в отдельную папку и откройте `motty.exe`. |
| Linux x86-64 | `terminal-ru-v0.5.9-r1-linux-amd64.tar.gz` | Распакуйте архив командой `tar -xzf terminal-ru-v0.5.9-r1-linux-amd64.tar.gz`, перейдите в созданную папку и запустите `./motty`. Нужен X11 или Wayland с GTK 3. |

Сборки не подписаны. Перед запуском сравните SHA-256 архива со строкой в `SHA256SUMS` из того же выпуска. В PowerShell используйте `Get-FileHash .\terminal-ru-v0.5.9-r1-windows-amd64-portable.zip -Algorithm SHA256`, в Linux — `sha256sum terminal-ru-v0.5.9-r1-linux-amd64.tar.gz`. Если значения расходятся, не запускайте программу. Контрольная сумма помогает обнаружить повреждение файла, но не заменяет подпись издателя. В `build-info.json` указаны коммиты исходников и версии инструментов.

## Как выбрать язык

При первом запуске Motty учитывает порядок языков системы. Чтобы выбрать язык вручную, откройте **Settings → General → Language → Русский**. В русском интерфейсе это **Настройки → Общие → Язык**. Язык изменится во всех окнах и сохранится после перезапуска. Вернуться к английскому можно там же, выбрав **English**.

Команды, имена хостов, сообщения удалённых программ и ответы моделей остаются на исходном языке.

| Настройки языка | Цвета терминала |
| --- | --- |
| [![Выбран русский язык](docs/ru/settings.png)](docs/ru/settings.png) | [![Светлая тема и цветовые схемы терминала](docs/ru/terminal.png)](docs/ru/terminal.png) |

<details>
<summary>Настройка проброса портов через SSH</summary>

![Выбор SSH-хоста, типа проброса и портов](docs/ru/forward.png)

</details>

Снимки сделаны в режиме `vivahead` на демонстрационных данных. Шрифты и оформление окна зависят от системы.

## Ограничения

Пакеты рассчитаны на x86-64. Сборок для macOS и ARM здесь нет. В узких окнах длинные названия разделов сокращаются с многоточием. Чтобы увидеть их целиком, разверните окно. Для поиска параметра можно воспользоваться полем **Поиск** в настройках.

## Профиль, обновление и откат

Оставьте `motty-data` рядом с программой в папке, куда вы можете записывать файлы. Если папки нет или она недоступна для записи, программа может открыть обычный системный профиль Motty. Переменная `MOTTY_DATA_DIR` имеет приоритет. Не открывайте один профиль одновременно в двух сборках.

**Не отправляйте папку `motty-data` другим людям.** В ней может находиться `vault.key`, с которым можно прочитать сохранённые пароли. Храните резервные копии в защищённом месте.

1. Откройте **Настройки → Обновления → Открыть выпуски**. Terminal RU не устанавливает официальные обновления поверх русской сборки.
2. Закройте все окна, скопируйте `motty-data` в надёжное место и оставьте предыдущую версию программы отдельно.
3. Распакуйте новую версию в другую папку. До первого запуска замените её `motty-data` копией прежнего профиля. Проверьте язык и список хостов.
4. Для отката закройте новую версию и запустите старую с резервной копией профиля, сделанной **до** обновления. Изменений, внесённых позже, в этой копии нет.

## Перевод и исходный проект

- [`ru-upstream-i18n`](https://github.com/Omnividente/motty/tree/ru-upstream-i18n) — перевод и тесты для основной ветки Motty, без оформления и механизма выпуска форка. Предлагайте правки к переводу в [PR № 4212](https://github.com/t8y2/motty/pull/4212).
- [`ru-stable`](https://github.com/Omnividente/motty/tree/ru-stable) — перевод для стабильной версии, собственные значки и ручное обновление. [Как собрать и проверить](MAINTAINING_RU.md).
- [`main`](https://github.com/Omnividente/motty/tree/main) — исходный код без изменений форка. [Документация Motty](https://github.com/t8y2/motty/tree/v0.5.9/docs).

Русский каталог подготовлен по английским и китайским текстам Motty. [@vsnetkov проверил перевод и предложил 18 правок](https://github.com/t8y2/motty/issues/4184#issuecomment-8085851368). Они вошли в обе ветки после редактуры. Он также [предложил исправить вёрстку панели контейнеров](https://github.com/t8y2/motty/pull/4212#issuecomment-8086093461) и сократить подписи двух кнопок. Для своего прототипа @vsnetkov использовал перевод из [PR № 90 от @Ezreal-byte](https://github.com/t8y2/motty/pull/90) ([версия каталога](https://github.com/t8y2/motty/tree/b3362fd5b1635da17e2401310d015400649a581c)).

Авторы исходной программы — [разработчики Motty](https://github.com/t8y2/motty/graphs/contributors). Код распространяется по [Apache License 2.0](LICENSE). Название и логотип Motty не входят в лицензию на код. Terminal RU не является официальным выпуском проекта. См. [NOTICE](NOTICE), [лицензии сторонних компонентов](THIRD_PARTY_NOTICES.md) и [лицензию Viva](https://github.com/vivaui/viva/blob/78261eeb053c2611a2fbbe61900691ad755a7dc0/LICENSE).

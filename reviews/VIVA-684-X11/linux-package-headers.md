# Linux-пакеты v0.5.16: зависимости X11

Это отдельная проверка от сверки двух переносимых архивов Linux/Windows. При подготовке передачи 30 декабря 2026 г. дополнительно скачаны **два** установочных пакета из [официального релиза](https://github.com/t8y2/motty/releases/tag/v0.5.16). SHA-256 обоих совпал с [опубликованным манифестом](../../releases/v0.5.16/upstream-SHA256SUMS). Заголовки разобраны в памяти; пакеты не устанавливались, исполняемые файлы не запускались.

| Пакет | Байт | SHA-256 |
| --- | ---: | --- |
| [motty_0.5.16_amd64.deb](https://github.com/t8y2/motty/releases/download/v0.5.16/motty_0.5.16_amd64.deb) | 30391706 | `1687c7518cb7b4d0eddd066d23e9670052e44b4c9323f8b1096e9809bfb502e7` |
| [motty-0.5.16-1.x86_64.rpm](https://github.com/t8y2/motty/releases/download/v0.5.16/motty-0.5.16-1.x86_64.rpm) | 30393299 | `db1996a0fe2d9ee6939a1be71ec38ae2fa81e597d773286b9cbc61ad593ccdde` |

**Debian control.** Package `motty`, Version `0.5.16`, Architecture `amd64`. Поле `Depends`: `libxcb1, libcairo2, libfontconfig1, libpango-1.0-0, libpangocairo-1.0-0, libglib2.0-0, libgtk-3-0t64 | libgtk-3-0`. Поле `Recommends`: `libxcb-cursor0, libvulkan1`.

**Основной заголовок RPM.** Name `motty`, Version `0.5.16`, Release `1`, Arch `x86_64`. REQUIRENAME (тег 1049): `libxcb.so.1()(64bit)`, `libcairo.so.2()(64bit)`, `libgtk-3.so.0()(64bit)`, `libfontconfig.so.1()(64bit)`, `libpango-1.0.so.0()(64bit)`, `libpangocairo-1.0.so.0()(64bit)`, `libgobject-2.0.so.0()(64bit)`. RECOMMENDNAME (тег 5046): `libxcb-cursor.so.0()(64bit)`, `libvulkan.so.1()(64bit)`.

Оба пакета требуют базовую XCB, но в этих полях нет прямой обязательной зависимости от XCB-XKB. Это наблюдение о метаданных, не доказательство отсутствия библиотеки на конкретной системе или сбоя переключения раскладки. Результат попытки запуска описан [отдельно](README.md).

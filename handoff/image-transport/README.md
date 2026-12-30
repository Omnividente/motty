# Снимки интерфейса: проверяемая передача
Эта промежуточная ревизия хранит семь настоящих проверенных PNG в стандартном текстовом формате `git diff --binary`. Это не новые кадры и не повторный запуск тестов. [Патч](public-images.patch) создаёт ровно семь PNG; [отдельный текстовый diff](restore-final-documents.patch) восстанавливает постоянную редакцию двух реестров и двух README без переходной пометки. Никаких иных файлов в этих двух diff нет.
 
| Целевой путь | SHA-256 исходных байтов |
|---|---|
| `reviews/RDP-DISPLAY-HELP-4607/images/dual-popup.png` | `a94627beb67c3c17b8bb87e3213b1f8a18c18345f783da7c02235ad5433ec484` |
| `reviews/RDP-DISPLAY-HELP-4607/images/single-hover.png` | `c543047db55d94f48ea148b1f8dd5cace6657bfbb34009ef00890d9ca07b4d72` |
| `reviews/RDP-DISPLAY-HELP-4607/images/unplugged-popup.png` | `17b9ebb9341c55d3a767486f98e16e3174ff73fd79ead0a05cb512f9864e5cef` |
| `reviews/UP-OTP-DIALOG-LAYOUT-4432/screens/base-keep-ru-max-1000-crop.png` | `e8690d5bed3989f448756fc85d56b53172632edac3702c0a6a48a4e0ec53555c` |
| `reviews/UP-OTP-DIALOG-LAYOUT-4432/screens/base-remove-ru-max-1000-crop.png` | `fcdc7469ef5348c86ec7439cba2d860c0da424770e664a00be2393521ca617a4` |
| `reviews/UP-OTP-DIALOG-LAYOUT-4432/screens/head-keep-ru-max-1000-crop.png` | `d2385c296c5b7cbbb7d8588d1e9196b9b3be976ce0095807e8f115c97568e541` |
| `reviews/UP-OTP-DIALOG-LAYOUT-4432/screens/head-remove-ru-max-1000-crop.png` | `b8f5e4156ae83cfc1d97be89e9c9441619fd24627826b371806954a90829906e` |

В чистой копии этой промежуточной ревизии можно проверить и восстановить PNG командой `git apply --check handoff/image-transport/public-images.patch`, затем `git apply handoff/image-transport/public-images.patch`. Сверить семь файлов с таблицей выше. Для завершающего коммита дополнительно применяют `restore-final-documents.patch`, удаляют три переходных файла в `handoff/image-transport/`, обновляют оба локальных манифеста каталогов снимков и корневой `SHA256SUMS`. Состав и контрольные суммы остальных материалов не меняются. Ожидаемое полное дерево: `0e3a69d906b76083843212dc67ef242c0adc2db3`.

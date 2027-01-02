# Какие исходники сравнивались

| Версия Motty | Русский каталог (git blob) | Подпись кнопки | Цитата в подсказке |
|---|---|---|---|
| [v0.5.25, f9cbeb26](https://github.com/t8y2/motty/blob/f9cbeb2668f10871d34e7237a098fb63d26ee16a/internal/i18n/russian.go#L427-L468) | `8da7c6987ac1309ea69b33361992ef01be1d07a8` | Запустить мониторинг | Запустить мониторинг |
| [main, 735ee9dc](https://github.com/t8y2/motty/blob/735ee9dcd8070e6fbef45e2bbb46d7c62bf811f6/internal/i18n/russian.go#L427-L468) | `4c42d7edb3d18ef34b5138b10a363285a2bc3467` | Запустить мониторинг | Начать мониторинг |

При [добавлении локального компьютера в список целей](https://github.com/t8y2/motty/commit/6213dc917edd51905a8d91b370d36a12edfca244) изменилась вся инструкция. Предлагаемая правка сохраняет новый смысл инструкции и меняет только цитируемую надпись кнопки. Поддержка локального мониторинга и название цели «Этот компьютер» не меняются.

- [В редакторе панели](https://github.com/t8y2/motty/blob/735ee9dcd8070e6fbef45e2bbb46d7c62bf811f6/internal/workbench/monitor_dashboard_page.go#L683-L691) без сообщения об ошибке отображается `PickerHint`. При ошибке вместо него отображается ошибка.
- [На остановленной панели](https://github.com/t8y2/motty/blob/735ee9dcd8070e6fbef45e2bbb46d7c62bf811f6/internal/workbench/monitor_dashboard_page.go#L119-L125) заголовок берёт `Dashboard.Start`; [кнопка](https://github.com/t8y2/motty/blob/735ee9dcd8070e6fbef45e2bbb46d7c62bf811f6/internal/workbench/monitor_dashboard_page.go#L179-L187) использует этот же текст для доступного имени, в том числе в компактном режиме со значком.
- Исходные данные независимого теста: 4 516 отслеживаемых файлов Motty и 4 241 файл Viva сверены с соответствующими Git-объектами, включая режимы. [Ревизия Viva для CI](https://github.com/t8y2/motty/blob/735ee9dcd8070e6fbef45e2bbb46d7c62bf811f6/.github/workflows/tests.yml#L36): `6db0e0fe750d7e4006015565744eee84a626dc0b`. Это тест исходников ветки, а не зависимостей будущего релиза.

Для v0.5.25 сравнивались строки исходного каталога. Повторный запуск установленной версии не проводился.

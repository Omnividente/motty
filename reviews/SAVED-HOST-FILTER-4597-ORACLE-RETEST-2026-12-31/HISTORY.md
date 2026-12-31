# Исходный сбой дополнительной проверки

[Прежний пакет и исходный тест](https://github.com/Omnividente/motty/tree/c6e8583c8a9f84600e35ab63627afd9ffd5589b5/reviews/OMP-SAVED-HOST-FILTER-4597-92E0D8DE) сохранены без изменений. В исходной проверке на `92e0d8de` англоязычный сценарий для текстового фильтра увидел единственную правильную подпись, но посчитал её запрещённой. После этого английский сценарий протокольного фильтра не выполнялся. Точная [опубликованная строка](https://github.com/Omnividente/motty/blob/c6e8583c8a9f84600e35ab63627afd9ffd5589b5/reviews/OMP-SAVED-HOST-FILTER-4597-92E0D8DE/logs/candidate.workbench.log#L139):

```text
    zz_review_saved_host_filter_scope_test.go:74: typed-search-no-match empty="No matching hosts" found=1 false-no-connected=1
```

Исходный процесс workbench завершился с кодом 1. SHA-256 исходной фикстуры: `6ac6ee8b0dab6ece2fec16b3083ed268533891183ad5906f5f5dbdcd3f5dad1c`. Ранее сохранённая выдержка имеет SHA-256 `a8fcd5b1407de1de9148b362722fde8576d7ffe38ff9a08d5907c56cc430d68e`; её заголовок фиксирует SHA-256 полного первоначального журнала `44e17055c2dbcc1ac9e4dc7f68463c21083148f14fd668c869d53025bb787500`. При подготовке повторной проверки доступна именно опубликованная выдержка с первоначальным кодом возврата, а не полный первоначальный журнал. Из недостающих строк ничего не восстанавливалось.

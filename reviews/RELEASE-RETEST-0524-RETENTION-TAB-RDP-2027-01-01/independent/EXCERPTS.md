# Выборочные строки отдельных повторов

Только упорядоченная часть фактического вывода каждого запуска. Пути каталогов в командах ниже относятся к одноразовому тестовому дереву.

## base-RetentionSearchIndependentS3 (exit 1)

```text
    retain_public_independent_test.go:97: stage=clicked-stop expected=false menu=true row=false
    retain_public_independent_test.go:110: stage=fresh-gist-control expected=false menu=false row=false
    retain_public_independent_test.go:117: stage=configured-gist-to-S3 expected=true menu=false row=true
```

## keep-RetentionSearchIndependentS3 (exit 0)

```text
    retain_public_independent_test.go:97: stage=clicked-stop expected=false menu=false row=false
    retain_public_independent_test.go:110: stage=fresh-gist-control expected=false menu=false row=false
    retain_public_independent_test.go:117: stage=configured-gist-to-S3 expected=true menu=true row=true
```

## base-IndependentTabColdDisk (exit 0)

```text
    independent_disk_test.go:219: REVIEW siblings_two_cold: two Tab key events after parent, inputs settled; shell line="cd /qa/Проекты/Архив/"; sibling index=0; residual=1; chain=false; raw Tab=0; raw Enter=0
    independent_disk_test.go:219: REVIEW siblings_two_ready: two Tab key events after parent, inputs settled; shell line="cd /qa/Проекты/Черновики\\ 2027/"; sibling index=1; residual=0; chain=false; raw Tab=0; raw Enter=0
```

## tab-IndependentTabColdDisk (exit 0)

```text
    independent_disk_test.go:219: REVIEW siblings_two_cold: two Tab key events after parent, inputs settled; shell line="cd /qa/Проекты/Черновики\\ 2027/"; sibling index=1; residual=0; chain=false; raw Tab=0; raw Enter=0
    independent_disk_test.go:219: REVIEW siblings_two_ready: two Tab key events after parent, inputs settled; shell line="cd /qa/Проекты/Черновики\\ 2027/"; sibling index=1; residual=0; chain=false; raw Tab=0; raw Enter=0
```

## base-Release24RussianRDPStrip (exit 0)

```text
    qa_release24_strip_test.go:47: windowed 1400x900 released=false full="Клавиатура на сервере · Ctrl+Alt+G — вернуть в Motty" oppositeCount=0
    qa_release24_strip_test.go:47: windowed 1400x900 released=true full="Клавиатура в Motty · Ctrl+Alt+G — передать серверу" oppositeCount=0
```

## base-IndependentRDPMinimizeNotification (exit 0)

```text
    independent_delay_test.go:156: REQUEST mode=capturing callback=1 minimized=false remote-key-events=2
    independent_delay_test.go:182: RESTORE mode=capturing original-session=true target=qa-left frame=-1536,+120 1536x864 fresh-shift-events=2 dials=1
    independent_delay_test.go:153: REFUSED request=1; not minimized; Ctrl down/up; original session and secondary frame; Russian error title
```

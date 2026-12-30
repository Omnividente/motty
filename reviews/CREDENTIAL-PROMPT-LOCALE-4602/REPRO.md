# Воспроизведение точного head PR #4602

Go 1.26.12 linux/amd64; отдельная чистая рабочая копия публичного PR Hyacehila/motty на 42c44f22a3fd39a134f15f2d928081c06b8eab52 и соседняя vivaui/viva на 04631c190a86e8053b38ee523741f29073ae2edc (replace в go.mod). Не используйте свой профиль или реальные данные. Фикстура создаёт собственный временный профиль, синтетические метаданные и не отправляет форму входа. Все пути подключения перехвачены счётчиками и заглушками.

Из каталога Motty; P указывает на распакованный пакет:

```sh
test "$(git rev-parse HEAD)" = 42c44f22a3fd39a134f15f2d928081c06b8eab52 || exit 1
test "$(git -C ../viva rev-parse HEAD)" = 04631c190a86e8053b38ee523741f29073ae2edc || exit 1
git diff --quiet HEAD -- || exit 1
git -C ../viva diff --quiet HEAD -- || exit 1
(cd "$P" && sha256sum -c SHA256SUMS) || exit 1
test ! -e internal/workbench/zz_review_prompt_credentials_language_test.go || exit 1
cp "$P/zz_review_prompt_credentials_language_test.go" internal/workbench/ || exit 1
cmp "$P/zz_review_prompt_credentials_language_test.go" internal/workbench/zz_review_prompt_credentials_language_test.go || exit 1
export GOTOOLCHAIN=local GOMAXPROCS=2 GOGC=35 GOMEMLIMIT=2GiB
go test -p=1 -count=1 -v -run '^TestReviewPromptCredentialsLanguage$' ./internal/workbench
rc=$?; test "$rc" = 1 || exit 1
```

Первая и единственная команда теста на исходном head намеренно завершится с exit 1. Не запускайте весь блок с set -e. Любой exit 1 сам по себе не доказательство: сравните с `corrected.log`, убедитесь в 6/6 правильных строках до смены языка, шести целевых парах старого и нового текста после смены, шести проверках устаревшей подписи пользователя, неизменных полях/маскировании/фокусе, шести фактических Cancel без Connect и нулевых счётчиках. FTPS не должен содержать предупреждений о cleartext ни до, ни после. Не используйте первый диагностический fixture для вывода о FTPS после смены языка.

При проверке будущей правки автора с другой реализацией кэша следуйте README: не требуйте изменения необязательно обновляемого внутреннего `st.passwordDescription`, но сохраняйте строгие требования к фактически нарисованному полному тексту и старым/новым видимым строкам. На изменившемся head нужна новая точная проверка; пакет содержит только результаты неизменённого 42c44f22.

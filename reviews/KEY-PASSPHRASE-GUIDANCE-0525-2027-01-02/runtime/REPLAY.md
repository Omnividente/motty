# Replay on source

Use a disposable clean Motty checkout at `f9cbeb2668f10871d34e7237a098fb63d26ee16a` with its adjacent `../viva` checkout at `90a2ea35b9b939cb523e87537b47ba0868df334b`. Use Go 1.26.12. This pair uses the release's Viva revision, not the CI checkout. No installed Motty, imported keys, network target or actual device is needed. The ordinary stock tests use in-process ephemeral test inputs; do not substitute your own keys. If your Go modules aren't cached, download ordinary build dependencies first.

From the disposable Motty checkout, with `packet` pointing to this packet's directory:

```sh
test "$(git rev-parse HEAD)" = f9cbeb2668f10871d34e7237a098fb63d26ee16a || exit 1
test "$(git -C ../viva rev-parse HEAD)" = 90a2ea35b9b939cb523e87537b47ba0868df334b || exit 1
cp "$packet/key_paste_copy_review_test.go" internal/workbench/
go test -p=1 -count=1 -v -run '^TestReviewKeyPasteCopy$' ./internal/workbench
# Expected diagnostic failure only in the four stock-encrypted-handle subtests.
go test -p=1 -count=1 -v -run '^TestPasteKey(PassphraseNotNeeded|OpenSSH)$' ./internal/workbench
git apply --check "$packet/catalog-copy.patch" && git apply "$packet/catalog-copy.patch"
go test -p=1 -count=1 -v -run '^Test(ReviewKeyPasteCopy|PasteKey(PassphraseNotNeeded|OpenSSH))$' ./internal/workbench
go test -p=1 -count=1 ./internal/i18n
```

The evidence test accepts the pre-existing or revised text for the unencrypted control, but rejects the old wording for the encrypted stock handle. It checks the complete catalog message in ordered, unclipped paint rows, plus the open form and empty synthetic vault/identity list immediately following the rejection. Exact approved text in all four candidate locales is checked in the ordered excerpt. No input, passphrase or serialized fixture is printed.

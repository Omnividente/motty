# Выдержки из независимых тестов

full-replay.log: 4 из 24 строк, в исходном порядке.

```text
    --- PASS: TestCandidateCompletionContract/complete (0.00s)
    --- PASS: TestCandidateCompletionContract/finalization_error (0.00s)
    --- PASS: TestCandidateLocalPublish/missing_staged_input (0.00s)
    --- PASS: TestCandidateLocalPublish/new_file_appeared (0.00s)
```

valid-worker-repeat.log: 3 из 19 строк, в исходном порядке.

```text
    zz_review_transfer_test.go:125: case=create input_bytes=11 destination_conflict=false source_closes=1 close_checkpoint="prior state observed" final_bytes_correct=true entries=1
    zz_review_transfer_test.go:125: case=replace input_bytes=123500 destination_conflict=false source_closes=1 close_checkpoint="prior state observed" final_bytes_correct=true entries=1
    zz_review_transfer_test.go:125: case=changed-since-picker input_bytes=3 destination_conflict=true source_closes=0 close_checkpoint="not called" final_bytes_correct=true entries=1
```

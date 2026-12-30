# Reproduce the final saved-host filter adaptation

Native Go headless source test, not an installed binary. The same four fixtures are run on two exact, separate checkouts:

- Base (official main): `fd99b06ad151f2ade082f9fb27ebffa6f68b18e1`, tree `1b6c2a386d618f50da80588fc02f7899fbfd3832`.
- Reviewed OMP final commit: `92e0d8de9a9da923f84151c91aa35b8ab51b42a4`, tree `fae37fc918b6e25b2a69c5f45753251198809558`; immediate parent `9c105194d02f59429b6f987b5795a17921b9d179`, which is not the final candidate.
- In both: Go 1.26.12 on Linux amd64, adjacent Viva checkout at the CI pin `cdacfcd19221c901b1e3ef12800f5f3042daf29d`. The two commits have the same Go module and CI pin; use the actual pinned dependency rather than a floating main.

Copy the four fixtures in `tests/` into `internal/workbench/` in each disposable checkout. Do not copy any test into a user's real profile or connect to a real endpoint. These fixtures use standard synthetic temporary profiles, the production UI path, and the stock in-memory connection implementation injected by `newWorld`. Every Dial in the observations is a count of this fake setup, not real SSH, and toggling/searching creates no extra Dial. The search-scope protocol state is directly injected in that additional control; text input/toggle uses real headless events.

Run in each checkout:

```sh
GOMAXPROCS=1 GOGC=20 GOMEMLIMIT=1800MiB go test -vet=off -p=1 -count=1 -v -run '^(TestReviewSavedHostFilterCopy|TestReviewSavedHostFilterEmptyGeometry|TestReviewSavedHostFilterEmptyScope|TestReviewSavedHostFilterPendingShell|TestHostsPanelConnectedOnly.*|TestRevealHostInHostsPanelClearsConnectedOnly)$' ./internal/workbench
GOMAXPROCS=1 GOGC=20 GOMEMLIMIT=1800MiB go test -p=1 -count=1 -v ./internal/i18n
```

Actual run used the locally installed Go 1.26.12, warm module/build cache, `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`, `CGO_ENABLED=1`, one package at a time, and temporary build files in a disposable workspace. No network service is needed. The standalone SFTP stock control also uses the existing fake test transport.

The copy fixture was originally published at [84c8646a](https://github.com/Omnividente/motty/tree/84c8646a59ece1b2635ccf2e982ffe14b30d4806/findings/SAVED-HOST-FILTER-COPY-4597). In this packet its three expected empty-state strings are updated to the final OMP wording; the original geometry fixture is unchanged. The separate scope check covers an already connected saved host excluded by a search or protocol filter. The pending-shell fixture checks the same saved-host session before connection, with transport PhaseConnected but awaiting the first shell output, and after the first synthetic prompt. The terminal does not execute a remote command or receive a real network packet.

The sanitized log excerpts record actual selected lines of the fresh run. Repetitive `=== RUN` lines of stock tests are omitted from publication excerpts; review case markers, test outcomes and original source SHA-256 and exit codes are unchanged. The SHA-256 printed in an excerpt header is the hash of the corresponding full original log kept privately; the packet's own `SHA256SUMS` verifies the actual excerpt bytes and included sources. `GEOMETRY` measures the rendered empty label with headless reference metrics at panel widths 180/240 and interface text 14/18; these are not physical Windows/Linux font tests, screenshots, screen reader acceptance, or package verification.

The full workbench run in the current packet returns 1 on both revisions for the documented distinct reasons: 24 expected old-copy assertions on the base, and only the auxiliary English scope oracle false positive on the candidate. The three required OMP checks and seven stock tests all pass on the candidate. To repeat only those required checks without the auxiliary scope case, omit `TestReviewSavedHostFilterEmptyScope|` from the expression; this is a suggested command, not a separately executed run in these logs.

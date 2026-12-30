# Reproduce the proof-only observation

Linux native headless; Go 1.26.12 linux/amd64. Use disposable isolated state directories and no real profile or dialer. The synthetic fixture uses upstream `newWorld`, not an SSH server. Do not execute real authentication or host-key operations.

Use the actual pinned source archives:
- https://codeload.github.com/t8y2/motty/tar.gz/d14124dae664b856973c4998735046a2112d280b (SHA256 `9ecd971264a8273fbf8c45f8b4210b7b83f3ae89bbaf2328ab978a629fe45c1d`)
- https://codeload.github.com/vivaui/viva/tar.gz/04631c190a86e8053b38ee523741f29073ae2edc (SHA256 `b924229ae1e90494a08497a5c3bc8d125613270077133eaa0e780ede773f7d9b`)
- Official Go 1.26.12 Linux amd64 toolchain archive SHA256 `625e6b3f7170876645a980a9c5813c1bba8b3182ba2d06f002b8dcbb599b9f1f`.

Extract the exact archives into sibling directories named motty and viva, preserving file modes and symlinks. The unmodified upstream Motty go.mod already contains `replace github.com/vivaui/viva => ../viva`. Before copying the fixture, run the included `source/checktree.py` against those directories and these trees:
```sh
python3 source/checktree.py motty d72ca9c4d8d1cbcf5b135b996e00767320284a3c viva bbd8e97d2f6844797991a2712615af4a8358041e
```

Preparation: fetch locked public dependencies into a disposable module cache, validating go.sum. The actual run reused a previously fetched, pinned dependency/module cache and an isolated copy of the build cache. Tests themselves used no dependency network access. Set GO / ROOT / PACKET to the absolute paths for the pinned Go executable, the isolated workspace containing the two source trees, and the extracted packet. In the actual invocation the paths referred only to a private disposable workspace; below they are parameterized to avoid machine-specific paths. Do not substitute any user profile. Copy the fixture into the Motty tree only after the stock-only run finishes.

```bash
export HOME="$ROOT/work/home" XDG_CONFIG_HOME="$ROOT/work/home/config"
export XDG_CACHE_HOME="$ROOT/work/home/cache" XDG_DATA_HOME="$ROOT/work/home/data"
export TMPDIR="$ROOT/work/tmp" GOTMPDIR="$ROOT/work/tmp" GOPATH="$ROOT/work/gopath"
export GOMODCACHE="$ROOT/work/module-cache" GOCACHE="$ROOT/work/cache"
export GOTOOLCHAIN=local GOTELEMETRY=off GOPROXY=off GOSUMDB=off
export GOMAXPROCS=1 GOGC=30 GOMEMLIMIT=800MiB
mkdir -p "$HOME" "$XDG_CONFIG_HOME" "$XDG_CACHE_HOME" "$XDG_DATA_HOME" "$TMPDIR" "$GOPATH" "$GOCACHE"
cd "$ROOT/motty"

# Stock tests, run before copying the observation fixture.
flock -w 1200 /tmp/motty-ui-review-build.lock "$GO" test -mod=readonly -p=1 -vet=off -count=1 -timeout=90s -v -run '^Test(AHostAlreadyInKnownHostsIsSaidToMatch|AnAutoTrustedHostKeyIsReportedAndLogged|AnAutoTrustedJumpHostKeyIsNamedInTheLog)$' ./internal/workbench

cp "$PACKET/fixture/hostkey_disclosure_paint_test.go" internal/workbench/observe_hostkey_disclosure_test.go
flock -w 1200 /tmp/motty-ui-review-build.lock "$GO" test -mod=readonly -p=1 -vet=off -count=1 -timeout=90s -v -run '^TestObserveHostKeyDisclosureInNaturalConnectionPaint$' ./internal/workbench
```

The exact regular expressions, Go flags, serialized module-offline settings, limits and fixture destination used for the raw run are preserved above. The archived run captured stdout/stderr without filtering; those full streams are not published. The two public .log files contain selected lines. The adjacent .rc files preserve the original process exit statuses. Expected observation: six child tests PASS; all six `actualDisplayStage=2` with `hostKeyDraws=[]`. The two actual painted text lists for each language/size pair have the same login row, while the backing `stageHostKey` text and `autoSavedFullDiagnosticCount` differ as recorded. The three stock controls PASS. Elapsed timings may vary; treat a failed assertion or setup as a failed reproduction, not evidence of the UI observation.

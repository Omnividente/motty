#!/bin/sh
set -eu
[ "$#" -eq 1 ] || { echo "Usage: GO=/path/to/go sh replay.sh /path/to/clean/motty" >&2; exit 2; }
src=$(cd "$1" && pwd)
proof=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
test "$(git -C "$src" rev-parse HEAD)" = 291a7263dba2f6a8f7a133f9b3473fc745351da1
test "$(git -C "$src/../viva" rev-parse HEAD)" = 72b651cce754c19fa4b7e62de4743ed5e58e10f0
git -C "$src" diff --quiet HEAD -- && git -C "$src/../viva" diff --quiet HEAD --
export GOPROXY=off GOSUMDB=off GOWORK=off GOTOOLCHAIN=local GOTELEMETRY=off
go=${GO:-go}
"$go" version | grep -q 'go1.26.12 '
tmp=$(mktemp -d)
trap 'rm -f -- "$tmp/overlay.json"; rmdir -- "$tmp"' EXIT
file=zz_review_local_commit_test.go
python3 - "$src/internal/sftpclient/$file" "$proof/$file" "$tmp/overlay.json" <<'PY'
import json,pathlib,sys
virtual,source,dest=map(pathlib.Path,sys.argv[1:])
if virtual.exists() and virtual.read_bytes()!=source.read_bytes():
    sys.exit("conflicting test filename; use a clean checkout")
dest.write_text(json.dumps({"Replace":{str(virtual):str(source)}}))
PY
cd "$src"
"$go" test -overlay="$tmp/overlay.json" -mod=readonly -p=1 -vet=off \
  -run '^(TestReviewCompleteLocalPublication|TestPickedDownloadResumeKeepsDestinationCheck|TestPickedDownloadSkipAfterRemoval|TestPickedDownloadRejectsDirectory|TestFTPBackendResumesADownload)$' \
  -count=1 -v ./internal/sftpclient

#!/usr/bin/env bash
# Run in a disposable copy. Arguments: exact Motty checkout, matching Viva
# checkout, [positive integer repeat count]. Source paths are not modified.
set -euo pipefail
umask 077
if [[ $# -lt 2 || $# -gt 3 ]]; then echo "usage: $0 MOTTY_SOURCE VIVA_SOURCE [COUNT]" >&2; exit 2; fi
src_m=$(realpath "$1"); src_v=$(realpath "$2"); count=${3:-1}
[[ "$count" =~ ^[1-9][0-9]*$ ]] || exit 2
here=$(cd "$(dirname "$0")" && pwd); stage=$(mktemp -d)
printf 'Temporary copy: %s\n' "$stage"
mkdir -p "$stage"/{motty,viva,home}
cp -R "$src_m"/. "$stage/motty"/; cp -R "$src_v"/. "$stage/viva"/
cp "$here/qa_cold_directory_test.go" "$stage/motty/internal/workbench/qa_cold_directory_test.go"
if [[ ! -f "$stage/motty/internal/workbench/completion_cycle_path_test.go" ]]; then
  # The old-line witness is version-specific. Supply only the two exact
  # revision pairs named in provenance.json.
  cp "$here/qa_v0523_parent_test.go" "$stage/motty/internal/workbench/qa_v0523_parent_test.go"
fi
export GOCACHE="${GOCACHE:-$(go env GOCACHE)}" GOMODCACHE="${GOMODCACHE:-$(go env GOMODCACHE)}"
export HOME="$stage/home" XDG_CONFIG_HOME="$stage/home/.config" XDG_CACHE_HOME="$stage/home/.cache" GOWORK=off GOTOOLCHAIN=local
cd "$stage/motty"
go version
go test -p=1 -count="$count" -v ./internal/workbench -run '^Test(QAColdCyrillicCompletion|QAV0523ParentSticks|TabCycleCompletesUniqueDirectoriesInSequence|TabCycleQueuesUniqueDirectoriesWhileEchoIsPending|TabReachesTheShellBesideItsSuggestion)$'

#!/usr/bin/env bash
# Usage: bash reproduce.sh MOTTY_043eebb9 VIVA_6a61d4d4 baseline|candidate [count]
set -euo pipefail
umask 077
if [[ $# -lt 3 || $# -gt 4 ]]; then exit 2; fi
src_m=$(realpath "$1");src_v=$(realpath "$2"); variant=$3;count=${4:-1}
[[ "$count" =~ ^[1-9][0-9]*$ ]] || exit 2
case "$variant" in baseline|candidate) ;; *) exit 2;; esac
here=$(cd "$(dirname "$0")" && pwd); stage=$(mktemp -d)
printf 'Temporary copy: %s\n' "$stage"
mkdir -p "$stage"/{motty,viva,home}
cp -R "$src_m"/. "$stage/motty"/;cp -R "$src_v"/. "$stage/viva"/
export GOCACHE="${GOCACHE:-$(go env GOCACHE)}" GOMODCACHE="${GOMODCACHE:-$(go env GOMODCACHE)}"
export HOME="$stage/home" XDG_CONFIG_HOME="$stage/home/.config" XDG_CACHE_HOME="$stage/home/.cache" GOWORK=off GOTOOLCHAIN=local
cd "$stage/motty"
[[ "$(git hash-object internal/workbench/completion.go)" == a641e8033a1087608c344150599a50b36044b5d4 ]]
[[ "$(git hash-object internal/workbench/completion_path.go)" == 83bf03f0bff585ad77f60a3f082d7ac39733f9e5 ]]
cp "$here/qa_cold_directory_test.go" "$here/qa_sibling_timing_test.go" internal/workbench/
pat='^TestQACyrillicSiblingTiming$'
if [[ "$variant" == candidate ]]; then
 git apply --check "$here/cold-directory-siblings.patch";git apply "$here/cold-directory-siblings.patch"
 cp "$here/qa_sibling_scope_test.go" "$here/qa_independent_guards_test.go" internal/workbench/
 pat='^Test(QACyrillicSiblingTiming|QACoalescingScope|QAColdCyrillicCompletion|IndependentTabColdGuards|IndependentTabColdWrap|TabCycleCompletesUniqueDirectoriesInSequence|TabCycleQueuesUniqueDirectoriesWhileEchoIsPending|TabReachesTheShellBesideItsSuggestion)$'
fi
go version
go test -p=1 -count="$count" -v ./internal/workbench -run "$pat"

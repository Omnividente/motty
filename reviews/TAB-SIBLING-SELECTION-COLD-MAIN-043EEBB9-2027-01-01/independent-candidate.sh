#!/usr/bin/env bash
# Apply only to a new temporary copy of the exact source pair. The original
# checkout stays unmodified. Requires the sibling #4752 evidence directory.
set -euo pipefail
umask 077
if [[ $# != 2 ]]; then echo "usage: $0 MOTTY_SOURCE VIVA_SOURCE" >&2; exit 2; fi
src_m=$(realpath "$1"); src_v=$(realpath "$2"); here=$(cd "$(dirname "$0")" && pwd)
unique="$here/../TAB-UNIQUE-DIRECTORIES-COLD-4752-MAIN-043EEBB9-2027-01-01"
d=$(mktemp -d)
mkdir -m 700 -p "$d"/{motty,viva,home}
cp -R "$src_m"/. "$d/motty/"; cp -R "$src_v"/. "$d/viva/"
cd "$d/motty"
[[ $(git hash-object internal/workbench/completion.go) == a641e8033a1087608c344150599a50b36044b5d4 ]]
[[ $(git hash-object internal/workbench/completion_path.go) == 83bf03f0bff585ad77f60a3f082d7ac39733f9e5 ]]
git apply --check "$here/runtime/cold-directory-siblings.patch"
git apply --whitespace=error-all "$here/runtime/cold-directory-siblings.patch"
[[ $(git hash-object internal/workbench/completion.go) == 2095241696faee77af0876088fcae03e0b39b22a ]]
[[ $(git hash-object internal/workbench/completion_path.go) == c8f137c8314a587482ffea2da61bd3af91b9f2a5 ]]
p=internal/workbench
cp "$here/independent_disk_test.go" "$p/qa_independent_disk_test.go"
cp "$here/independent_guards_test.go" "$p/qa_independent_guard_test.go"
cp "$here/independent-scope_test.go" "$p/qa_independent_scope_test.go"
cp "$unique/qa_cold_directory_test.go" "$p/qa_worker_cold_directory_test.go"
cp "$here/runtime/qa_sibling_timing_test.go" "$p/qa_sibling_timing_test.go"
export GOCACHE="${GOCACHE:-$(go env GOCACHE)}" GOMODCACHE="${GOMODCACHE:-$(go env GOMODCACHE)}"
export HOME="$d/home" XDG_CONFIG_HOME="$d/home/config" XDG_CACHE_HOME="$d/home/cache" GOWORK=off GOTOOLCHAIN=local
go test -p=1 -count=1 -v ./internal/workbench -run '^Test(IndependentTabColdDisk|IndependentTabColdGuards|IndependentTabColdWrap|IndependentTabSiblingEchoThenListing|IndependentSiblingBatchScope|QAColdCyrillicCompletion|QACyrillicSiblingTiming|TabCycleCompletesUniqueDirectoriesInSequence|TabCycleQueuesUniqueDirectoriesWhileEchoIsPending|TabReachesTheShellBesideItsSuggestion)$' | tee "$d/result.txt"
python3 "$here/independent-sibling-parity.py" "$d/result.txt"

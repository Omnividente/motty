#!/usr/bin/env bash
# Usage: bash replay-independent.sh /path/to/motty.git /path/to/viva.git /path/to/go
# Runs source tests using cached dependencies; accepts no real account or data.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
m=$(realpath "$1"); v=$(realpath "$2"); g=$(realpath "$3")
app=eb0f2c2e6646eaa3188e3a43a61d561ee0b74ef9
viva=72b651cce754c19fa4b7e62de4743ed5e58e10f0
work=$(mktemp -d); printf 'Isolated test directory: %s\n' "$work"
mkdir "$work"/{app,viva,home,temp}
git -C "$m" archive "$app" | tar -xf - -C "$work/app"
git -C "$v" archive "$viva" | tar -xf - -C "$work/viva"
go_cache=${GOCACHE:-$("$g" env GOCACHE)}; mod_cache=${GOMODCACHE:-$("$g" env GOMODCACHE)}
export HOME="$work/home" XDG_CONFIG_HOME="$work/home/config" TMPDIR="$work/temp" GOCACHE="$go_cache" GOMODCACHE="$mod_cache"
export GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOMAXPROCS=1
cd "$work/app"
cp "$here/independent_test.go" internal/workbench/zz_independent_remove_0524_test.go
for build in base candidate; do
  if [[ "$build" == candidate ]]; then git apply --whitespace=error-all "$here/candidate.patch"; fi
  set +e
  "$g" test -p=1 -vet=off -count=1 -v -run '^TestIndependentInactiveRemoveNonzeroTimeScope$' ./internal/workbench >"$work/$build.log" 2>&1
  rc=$?; set -e
  printf '%s exit %d\n' "$build" "$rc"
  [[ $(grep -c 'two actual Cancel clicks' "$work/$build.log") == 2 ]]
  [[ $(grep -c 'stage=switch' "$work/$build.log") == 2 ]]
  if [[ "$build" == base ]]; then
    [[ "$rc" == 1 && $(grep -c 'switch unexpected displayed locale' "$work/$build.log") == 2 ]]
  else
    [[ "$rc" == 0 ]]
  fi
done

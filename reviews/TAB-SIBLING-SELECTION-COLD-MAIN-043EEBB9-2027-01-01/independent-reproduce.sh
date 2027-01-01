#!/usr/bin/env bash
# MOTTY_SOURCE and VIVA_SOURCE must be unmodified, already verified source checkouts.
# Expect Motty 043eebb9 and its CI companion Viva 6a61d4d4; see INDEPENDENT.md.
set -euo pipefail
if [[ $# != 2 ]]; then echo "usage: $0 MOTTY_SOURCE VIVA_SOURCE" >&2; exit 2; fi
src_m=$(realpath "$1"); src_v=$(realpath "$2"); here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
mkdir -m 700 -p "$tmp"/{motty,viva,home}
cp -R "$src_m"/. "$tmp/motty/"; cp -R "$src_v"/. "$tmp/viva/"
cp "$here/independent_disk_test.go" "$tmp/motty/internal/workbench/qa_independent_disk_test.go"
export GOCACHE="${GOCACHE:-$(go env GOCACHE)}" GOMODCACHE="${GOMODCACHE:-$(go env GOMODCACHE)}"
export HOME="$tmp/home" XDG_CONFIG_HOME="$tmp/home/config" XDG_CACHE_HOME="$tmp/home/cache" GOWORK=off GOTOOLCHAIN=local
cd "$tmp/motty"
go test -p=1 -count=1 -v ./internal/workbench -run '^TestIndependentTabColdDisk$'

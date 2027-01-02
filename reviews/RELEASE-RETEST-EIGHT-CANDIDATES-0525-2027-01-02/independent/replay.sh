#!/usr/bin/env bash
# prepare EMPTY_DIRECTORY MOTTY_REPO VIVA_REPO HANDOFF_REPO
# run PREPARED_DIRECTORY /absolute/path/to/go
# This independent replay needs Go 1.26.12 and cached upstream dependencies.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
mode=$1; w=$(realpath "$2")
app=f9cbeb2668f10871d34e7237a098fb63d26ee16a
viva=90a2ea35b9b939cb523e87537b47ba0868df334b
ref=42b98aae05f4a225e4ded9743307acea04b9aa0b
if [[ $mode == prepare ]]; then
 for d in raw home tmp inputs; do mkdir "$w/$d"; done
 for entry in "motty:$3:$app" "viva:$4:$viva"; do
  IFS=: read -r dest src rev <<<"$entry"
  git init -q "$w/$dest"
  git -C "$w/$dest" -c protocol.file.allow=always fetch -q --depth=1 "$src" "$rev"
  git -C "$w/$dest" checkout --quiet --detach "$rev"
  git -C "$w/$dest" diff --quiet "$rev" --
  test -z "$(git -C "$w/$dest" status --porcelain)"
 done
 while read -r sha path; do
  mkdir -p "$w/inputs/$(dirname "$path")"
  git -C "$5" show "$ref:reviews/$path" >"$w/inputs/$path"
 done < <(cat "$here/patches.sha256" "$here/fixtures.sha256")
 (cd "$w/inputs"; sha256sum -c "$here/patches.sha256"; sha256sum -c "$here/fixtures.sha256") > "$w/raw/inputs.log"
 for list in "$here/fixtures.sha256"; do
  while read -r sha path; do
   name=$(basename "$path")
   # The original published replay explicitly requires this neutral basename: _windows_test.go filters Linux builds.
   if [[ $name == search_combined_windows_test.go ]]; then name=zz_combined_independent_test.go; fi
   to="$w/motty/internal/workbench/$name"
   test ! -e "$to"; cp "$w/inputs/$path" "$to"
  done <"$list"
 done
 exit
fi
test "$mode" = run; go=$(realpath "$3")
cd "$w/motty"
export GOMODCACHE="${GOMODCACHE:-$("$go" env GOMODCACHE)}" GOCACHE="${GOCACHE:-$("$go" env GOCACHE)}"
export HOME="$w/home" XDG_CONFIG_HOME="$w/home/.config" TMPDIR="$w/tmp" GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off GOMAXPROCS=2 GOGC=45 GOMEMLIMIT=2GiB
"$go" version >"$w/raw/compiler.log"
test "$(git rev-parse HEAD)" = "$app" && test "$(git -C ../viva rev-parse HEAD)" = "$viva"
for variant in stock staged; do
 if [[ $variant == staged ]]; then
  while read -r sha path; do
   git apply --index --check --whitespace=error-all "$w/inputs/$path"
   git apply --index --whitespace=error-all "$w/inputs/$path"
  done <"$here/patches.sha256"
  git diff --cached --check
  git diff --cached --numstat >"$w/raw/changed.tsv"; test "$(wc -l <"$w/raw/changed.tsv")" = 10
  git diff --cached --raw --full-index --no-abbrev >"$w/raw/tree.tsv"
  test "$(git rev-parse :internal/workbench/settings_search.go)" = aff114920961611fa750a9df1a8bbfc8045c49d5
 fi
 git diff --quiet && git -C ../viva diff --quiet "$viva" --
 set +e; "$go" test -vet=off -p=1 -c -o "$w/$variant.test" ./internal/workbench >"$w/raw/$variant-build.log" 2>&1; rc=$?; set -e
 echo "$rc" >"$w/raw/$variant-build.exit"; test "$rc" = 0
 while IFS=$'\t' read -r name regex; do
  (cd internal/workbench; set +e; "$w/$variant.test" -test.v -test.count=1 -test.run "$regex" -test.timeout=3m >"$w/raw/$variant-$name.log" 2>&1; echo "$?" >"$w/raw/$variant-$name.exit")
  grep -q "^=== RUN" "$w/raw/$variant-$name.log"
  ! grep -q "no tests to run" "$w/raw/$variant-$name.log" || exit 21
 done <"$here/suites.tsv"
done

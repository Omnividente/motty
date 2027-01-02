#!/usr/bin/env bash
# prepare WORK_EMPTY MOTTY_REPO VIVA_REPO HANDOFF_REPO; then run WORK GO_BINARY
# Repositories must contain the pinned objects. Go 1.26.12 dependencies must be cached.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
mode=$1; w=$(realpath "$2")
app=f9cbeb2668f10871d34e7237a098fb63d26ee16a
viva=90a2ea35b9b939cb523e87537b47ba0868df334b
handoff=3120b31a0e3e8aa0f0356ca8a862a98af1d6fcaa
if [[ $mode == prepare ]]; then
 m=$(realpath "$3"); v=$(realpath "$4"); h=$(realpath "$5")
 for dir in motty viva input home tmp logs; do mkdir "$w/$dir"; done
 for spec in "motty:$m:$app" "viva:$v:$viva"; do
  IFS=: read -r dest gitrepo rev <<<"$spec"
  git -C "$gitrepo" archive "$rev" | tar -xf - -C "$w/$dest"
 done
 while read -r hash path; do
  mkdir -p "$w/input/$(dirname "$path")"
  git -C "$h" show "$handoff:reviews/$path" > "$w/input/$path"
 done < <(cat "$here/patch-inputs.sha256" "$here/test-inputs.sha256")
 (cd "$w/input"; sha256sum -c "$here/patch-inputs.sha256"; sha256sum -c "$here/test-inputs.sha256") > "$w/logs/inputs.log"
 while read -r hash path; do
  dest="$w/motty/internal/workbench/$(basename "$path")"
  test ! -e "$dest"; cp -- "$w/input/$path" "$dest"
 done < "$here/test-inputs.sha256"
 python3 "$here/verify-trees.py" "$m" "$app" "$w/motty" "$here/test-inputs.sha256" > "$w/logs/motty-tree.txt"
 python3 "$here/verify-trees.py" "$v" "$viva" "$w/viva" > "$w/logs/viva-tree.txt"
 cd "$w/motty"; git init -q
 # Index application sources only so --index and per-path blob checks apply.
 mapfile -t targets < <(while read -r hash path; do sed -n 's|^+++ b/||p' "$w/input/$path"; done < "$here/patch-inputs.sha256" | sort -u)
 test "${#targets[@]}" = 10
 git add -- "${targets[@]}"
 for p in "${targets[@]}"; do test "$(git hash-object "$p")" = "$(git -C "$m" rev-parse "$app:$p")"; done
 exit
fi
test "$mode" = run; go=$(realpath "$3")
export GOCACHE="${GOCACHE:-$("$go" env GOCACHE)}" GOMODCACHE="${GOMODCACHE:-$("$go" env GOMODCACHE)}"
export HOME="$w/home" XDG_CONFIG_HOME="$w/home/.config" TMPDIR="$w/tmp" GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOSUMDB=off GOMAXPROCS=2 GOGC=45 GOMEMLIMIT=2GiB
"$go" version > "$w/logs/go-version.log"
cd "$w/motty"
baseline_tree=$(git write-tree)
git ls-files -s > "$w/logs/baseline-index.txt"
for variant in baseline candidate; do
 if [[ $variant == candidate ]]; then
  while read -r hash path; do
   git apply --index --check --whitespace=error-all "$w/input/$path"
   git apply --index --whitespace=error-all "$w/input/$path"
   printf '%s\t%s\t%s\n' "$hash" "$path" applied
  done < "$here/patch-inputs.sha256" > "$w/logs/applied.tsv"
  git diff --cached --check "$baseline_tree"
  git diff --cached --numstat "$baseline_tree" > "$w/logs/changed.tsv"
  test "$(wc -l < "$w/logs/changed.tsv")" = 10
  test "$(git hash-object internal/workbench/settings_search.go)" = aff114920961611fa750a9df1a8bbfc8045c49d5
  git ls-files -s > "$w/logs/candidate-index.txt"
 fi
 set +e; "$go" test -mod=readonly -buildvcs=false -vet=off -p=1 -c -o "$w/$variant.test" ./internal/workbench > "$w/logs/$variant-build.log" 2>&1; rc=$?; set -e
 echo "$rc" > "$w/logs/$variant-build.exit"; test "$rc" = 0
 while IFS=$'\t' read -r suite regex; do
  [[ $suite != suite ]] || continue
  (cd internal/workbench; set +e; "$w/$variant.test" -test.v -test.count=1 -test.run "$regex" -test.timeout=4m > "$w/logs/$variant-$suite.log" 2>&1; echo "$?" > "$w/logs/$variant-$suite.exit")
 done < "$here/selection.tsv"
done

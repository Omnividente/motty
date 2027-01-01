#!/usr/bin/env bash
# Usage: bash replay.sh MOTTY_GIT VIVA_GIT HANDOFF_GIT GO_BINARY
# Existing source repos must contain the pinned objects, including the older
# retention patch preimage for the optional --3way test. Cache dependencies
# locally in advance. No network service, real user profile or installed app.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
m=$(realpath "$1"); v=$(realpath "$2"); h=$(realpath "$3"); go=$(realpath "$4")
w=$(mktemp -d "${TMPDIR:-/tmp}/motty-search-combined.XXXXXXXX")
echo "Temporary proof directory: $w"
tag=eb0f2c2e6646eaa3188e3a43a61d561ee0b74ef9
lib=72b651cce754c19fa4b7e62de4743ed5e58e10f0
keep=fc1daf5400c3877a35103eadaea96f7fd68f4a35
retest=d9e5b605b80d175197eb687b76e845a3fda00a49
wrap=de8c3f91538d984e1cb0c680de6640096a721de4
k=reviews/SYNC-KEEP-SEARCH-MAIN-1FA71F-2027-01-01
u=reviews/RU-TERMINAL-WRAP-SEARCH-0524-2027-01-01/runtime
mkdir -p "$w"/{app,viva,logs,tmp,home}
git -C "$m" archive "$tag" | tar -xf - -C "$w/app"
git -C "$v" archive "$lib" | tar -xf - -C "$w/viva"
git -C "$h" show "$keep:$k/patches/sync-keep-search.patch" >"$w/keep.patch"
git -C "$h" show "$wrap:$u/ru-wrap-search.patch" >"$w/wrap.patch"
src=internal/workbench
git -C "$m" show "1fa71f843ed5d01ea5ca86db0c53c42812fd6ddf:$src/settings_search.go" >"$w/older-keep.go"
python3 "$here/git_orders.py" "$w/app/$src/settings_search.go" "$w/keep.patch" "$w/wrap.patch" "$w/older-keep.go"
for f in sync_keep_audit_test.go retain_public_independent_test.go; do
 git -C "$h" show "$retest:$k/tests/$f" >"$w/app/$src/$f"
done
git -C "$h" show "$wrap:$u/zz_review_wrap_search_test.go" >"$w/app/$src/zz_review_wrap_search_test.go"
cp "$here/composition_test.go" "$w/app/$src/zz_review_composition_test.go"
cd "$w/app"
git init -q
git add -- "$src/settings_search.go"
git apply --index --whitespace=error-all "$w/keep.patch"
git apply --index --whitespace=error-all "$w/wrap.patch"
test "$(git hash-object "$src/settings_search.go")" = aff114920961611fa750a9df1a8bbfc8045c49d5
export GOCACHE="${GOCACHE:-$("$go" env GOCACHE)}" GOMODCACHE="${GOMODCACHE:-$("$go" env GOMODCACHE)}"
export HOME="$w/home" XDG_CONFIG_HOME="$w/home/.config" TMPDIR="$w/tmp" GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOMAXPROCS=2 GOGC=65 GOMEMLIMIT=2GiB
"$go" test -c -p=1 -vet=off -o "$w/combined.test" ./internal/workbench
cd "$src"
run(){ "$w/combined.test" -test.v -test.count=1 -test.run "$2" -test.timeout=6m | tee "$w/logs/$1.log"; }
run retention '^Test(KeepAudit.*|RetentionSearchIndependentS3|SyncKeep(RowShowsOnlyForServicesThatKeepVersions|CountStaysWithinBounds)|SettingsSearchKeepsTheChosenResultWhenTheRowsChange)$'
run wrap '^TestReviewRUWrapSearch$|^TestSettingsSearchFormerRussianLabels$|^TestSettingsSearchOldLabelsAndTabMode$|^TestSettingsSearchTechnicalTerms$|^TestWordWrapShortcut$|^TestSettingsSearchOpensTheSubPageOfARow$'
run interaction '^TestCompositionWrapQueryWhileBackupChanges$'

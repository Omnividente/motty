#!/usr/bin/env bash
# Usage: reproduce.sh MOTTY_GIT VIVA_GIT HANDOFF_GIT GO_BINARY
# Requires the documented Go dependencies in GOMODCACHE and writable temporary
# storage. Uses no installed application, real hosts or real user profile.
set -euo pipefail
umask 077
here=$(cd "$(dirname "$0")" && pwd)
m=$(realpath "$1"); v=$(realpath "$2"); h=$(realpath "$3"); go=$(realpath "$4")
w=$(mktemp -d "${TMPDIR:-/tmp}/motty-0524.XXXXXXXX"); printf 'Results directory: %s\n' "$w"
app=eb0f2c2e6646eaa3188e3a43a61d561ee0b74ef9
viva=72b651cce754c19fa4b7e62de4743ed5e58e10f0
packet=35775af796ab6434071eb3d11fe4287208d52dad
mkdir "$w"/{viva,handoff,logs,tmp,home}
git -C "$v" archive "$viva" | tar -xf - -C "$w/viva"
git -C "$h" archive "$packet" reviews | tar -xf - -C "$w/handoff"
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOMAXPROCS=2 GOGC=45 GOMEMLIMIT=2GiB
export GOCACHE="${GOCACHE:-$("$go" env GOCACHE)}" GOMODCACHE="${GOMODCACHE:-$("$go" env GOMODCACHE)}"
export HOME="$w/home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/home/.config"
repo="$w/handoff/reviews"
keep=$(echo "$repo"/SYNC-KEEP-SEARCH-MAIN-*)
tab=$(echo "$repo"/TAB-SIBLING-SELECTION-COLD-MAIN-*)
rdp=$(echo "$repo"/RDP-FULLSCREEN-MINIMIZE-2551-MAIN-*)
old=$(echo "$repo"/RELEASE-RETEST-4441-4434-4435-4218-*)
run() {
 local name=$1; shift
 set +e; "$@" >"$w/logs/$name.log" 2>&1; local rc=$?; set -e
 printf '%s\n' "$rc" >"$w/logs/$name.exit"; printf '%s: %d\n' "$name" "$rc"
}
for variant in base keep tab; do
 dir="$w/$variant"; mkdir "$dir"; git -C "$m" archive "$app" | tar -xf - -C "$dir"
 cd "$dir"; p=internal/workbench
 cp "$keep"/tests/*.go "$p/"
 cp "$tab/runtime/qa_cold_directory_test.go" "$tab/runtime/qa_sibling_timing_test.go" "$tab/independent_disk_test.go" "$p/"
 if [[ $variant == keep ]]; then git apply --whitespace=error-all "$keep/patches/sync-keep-search.patch"; fi
 if [[ $variant == tab ]]; then
  git apply --whitespace=error-all "$tab/runtime/cold-directory-siblings.patch"
  cp "$tab/independent_guards_test.go" "$p/qa_independent_guard_test.go"
  cp "$tab/independent-scope_test.go" "$p/qa_independent_scope_test.go"
 fi
 if [[ $variant == base ]]; then
  cp "$rdp/runtime/qa_monitor_minimize_test.go" "$rdp/independent_delay_test.go" "$here/qa_release24_strip_test.go" "$p/"
  cp "$old/fixtures/sftp_items_locale_observation_test.go" "$old/fixtures/zz_review_quickconnect_isolated_test.go" "$p/"
 fi
 "$go" test -vet=off -p=1 -c -o "$dir/workbench.test" ./internal/workbench >"$w/logs/$variant-build.log" 2>&1
 testbin="$dir/workbench.test"
 if [[ $variant != tab ]]; then
  run "$variant-keep" "$testbin" -test.v -test.count=1 -test.run '^Test(KeepAudit.*|RetentionSearchIndependentS3|SyncKeep(RowShowsOnlyForServicesThatKeepVersions|CountStaysWithinBounds)|SettingsSearchKeepsTheChosenResultWhenTheRowsChange)$'
 fi
 if [[ $variant != keep ]]; then
  run "$variant-tab" "$testbin" -test.v -test.count=1 -test.run '^Test(QACyrillicSiblingTiming|QAColdCyrillicCompletion|IndependentTabColdGuards|IndependentTabColdWrap|IndependentTabSiblingEchoThenListing|IndependentSiblingBatchScope|TabCycleCompletesUniqueDirectoriesInSequence|TabCycleQueuesUniqueDirectoriesWhileEchoIsPending|TabReachesTheShellBesideItsSuggestion)$'
  run "$variant-disk" "$testbin" -test.v -test.count=3 -test.run '^TestIndependentTabColdDisk$'
  run "$variant-parity" python3 "$tab/independent-sibling-parity.py" "$w/logs/$variant-disk.log"
 fi
 if [[ $variant == base ]]; then
  run rdp "$testbin" -test.v -test.count=1 -test.run '^Test(QARDPSecondaryMinimize|IndependentRDPMinimizeNotification|Release24RussianRDPStrip|DesktopPictureAloneAndFullscreenKeepBarsOffThePicture)$'
  run quick-rdp "$testbin" -test.v -test.count=1 -test.run '^TestReviewQuickConnectIsolatedCancellation$/^selected_RDP$'
  run sftp-panel "$testbin" -test.v -test.count=1 -test.run '^Test(SFTPItemsLocaleObservation|SFTPPanelCountLocale|SFTPPanelCountAfterSave)$'
  run sftp-shared "$go" test -p=1 -vet=off -count=1 -v -run '^Test(InitialDownloadStagesShareOneReplacement|InitialRecoveryGetsNoSecondReplacement|InitialRecoveryRequiresLiveSSH|CanceledInitialOpenDoesNotReplaceTheSubsystem|InitialOpenRecoveryChecksThePlannedFile|DirectoryDownloadDoesNotReplaceALostSubsystem)$' ./internal/sftpclient
  git apply --whitespace=error-all "$old/fixtures/schedule.patch"
  run sftp-ordered "$go" test -p=1 -vet=off -count=5 -v -run '^TestDownloadsAndAListingOpenBesideEachOther$/^the_server_allows_one_channel_at_a_time$' ./internal/sftpclient
 fi
done
python3 "$here/verify-results.py" "$w/logs"

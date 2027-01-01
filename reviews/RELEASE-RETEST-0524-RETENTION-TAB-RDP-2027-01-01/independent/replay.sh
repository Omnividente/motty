#!/usr/bin/env bash
# Usage: bash replay.sh /path/printed/by/the/main/reproduce.sh
# Each run uses a fresh process, isolated HOME and config. This repeats the
# already-compiled binaries; it is not an independent compilation.
set -euo pipefail
w=$(realpath "$1"); here=$(cd "$(dirname "$0")" && pwd)
d=$(mktemp -d "${TMPDIR:-/tmp}/motty-focused-replay.XXXXXXXX")
for variant in base keep tab; do
 bin="$w/$variant/workbench.test"; test -x "$bin"
 cd "$w/$variant"; dir="$d/profile-$variant"; mkdir -p "$dir"/{config,tmp}
 export HOME="$dir" XDG_CONFIG_HOME="$dir/config" TMPDIR="$dir/tmp"
 case "$variant" in
 base) cases=(RetentionSearchIndependentS3 IndependentTabColdDisk Release24RussianRDPStrip IndependentRDPMinimizeNotification);;
 keep) cases=(RetentionSearchIndependentS3);;
 tab) cases=(IndependentTabColdDisk);;
 esac
 for test in "${cases[@]}"; do
  pattern="^Test${test}$"
  if [[ $test == IndependentTabColdDisk ]]; then pattern='^TestIndependentTabColdDisk$/^siblings_two_(cold|ready)$'; fi
  set +e; "$bin" -test.count=1 -test.v -test.run "$pattern" >"$d/$variant-$test.log" 2>&1; rc=$?; set -e
  printf '%s\n' "$rc" >"$d/$variant-$test.exit"
 done
done
python3 "$here/compare.py" "$d"

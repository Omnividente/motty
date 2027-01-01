#!/bin/sh
# Use a disposable clean Motty checkout with the exact CI Viva checkout at ../viva.
# Run this script from the evidence directory; it adds one test file temporarily.
set -eu
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
motty=${1:?usage: sh reproduce.sh /path/to/disposable/motty}
motty=$(CDPATH= cd -- "$motty" && pwd)
viva=$(CDPATH= cd -- "$motty/../viva" && pwd)
test "$(git -C "$motty" rev-parse HEAD)" = 8b45c77618221322ac526837b56c6138925d946d
test "$(git -C "$viva" rev-parse HEAD)" = 6a61d4d49743e54c1fdb3661f8f0f4f40a85cdf7
test -z "$(git -C "$motty" status --porcelain --untracked-files=normal)"
test -z "$(git -C "$viva" status --porcelain --untracked-files=normal)"
target="$motty/internal/workbench/qa_monitor_minimize_test.go"
test ! -e "$target"
# Only our new file from this invocation is removed. No checkout/reset or profile changes.
cp "$here/qa_monitor_minimize_test.go" "$target"
trap 'rm -f -- "$target"' EXIT HUP INT TERM
cd "$motty"
GOWORK=off go test -p=1 -count=1 -v ./internal/workbench -run '^Test(QARDPSecondaryMinimize|DesktopFullscreenMinimize(Layout|AndRestore|ClosesDockMenu|FocusKeepsBarShown|Failure)|RDPFullscreenDisplaySurvivesSaveAndTargetsOneMonitor)$'

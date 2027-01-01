#!/bin/sh
# From the packet, use complete local Git checkouts of t8y2/motty and vivaui/viva.
# Go 1.26.12, Linux amd64, working PTY, /bin/bash and dependencies required.
# Only temporary source copies and synthetic profiles are written. No app installation.
set -eu
packet=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
m=$(CDPATH= cd -- "${1:?Motty checkout}" && pwd)
v=$(CDPATH= cd -- "${2:?Viva checkout}" && pwd)
w=$(mktemp -d)
printf 'Temporary results: %s\n' "$w"
mkdir -p "$w/motty" "$w/viva" "$w/home" "$w/tmp"
git -C "$m" archive b49e1b1db90bb573614ca6dccaee7870c675b7a5 > "$w/motty.tar"
git -C "$v" archive 17f0f53ab392ad91c7a7043bb2585eea51f290d0 > "$w/viva.tar"
tar xf "$w/motty.tar" -C "$w/motty"
tar xf "$w/viva.tar" -C "$w/viva"
cp "$packet/qa_local_folder_test.go" "$w/motty/internal/workbench/qa_local_folder_test.go"
cd "$w/motty"
GOTOOLCHAIN=local GOWORK=off go test -p=1 -c -o "$w/workbench.test" ./internal/workbench
stock='Test(InitialLocalMuxRestoreIsAutomatic|InitialLocalRestorePublishesTextInputBeforeTheFirstWindowWake|LocalTerminalRunsAShellOnThisComputerWithoutDialing|LocalTerminalIsSavedAndRestoredAsLocalNotAsAHost|LocalTerminalReconnectsWithANewShellAfterItEnds|LocalTerminalLaunchRunsCommandInItsShell|SettingsChoicesHaveRovingKeyboardFocus)'
env -i HOME="$w/home" TMPDIR="$w/tmp" XDG_CONFIG_HOME="$w/home/.config" XDG_CACHE_HOME="$w/home/.cache" PATH=/usr/local/bin:/usr/bin:/bin SHELL=/bin/bash TERM=xterm-256color LANG=C.UTF-8 GOMAXPROCS=2 "$w/workbench.test" -test.v -test.count=1 -test.run "^(TestQA4754LocalShell|TestQA4754LocalSetting|$stock)$"

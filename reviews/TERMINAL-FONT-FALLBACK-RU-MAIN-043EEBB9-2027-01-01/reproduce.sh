#!/usr/bin/env bash
# Inputs are clean, previously verified copies of the complete Motty and Viva
# source trees at the refs in README.md; they are never edited.
set -euo pipefail
umask 077
if [[ $# != 3 ]]; then echo "usage: $0 MOTTY_SOURCE VIVA_SOURCE DEJAVUSANSMONO_TTF" >&2; exit 2; fi
src_m=$(realpath "$1"); src_v=$(realpath "$2"); font=$(realpath "$3")
here=$(cd "$(dirname "$0")" && pwd)
d=$(mktemp -d)
printf 'Temporary evidence directory: %s\n' "$d"
mkdir -p "$d"/{motty,viva,home,system,named}
cp -R "$src_m"/. "$d/motty/"
cp -R "$src_v"/. "$d/viva/"
cp "$here/motty_font_test.go" "$d/motty/internal/workbench/qa_mixed_font_test.go"
cp "$here/viva_font_test.go" "$d/viva/internal/platform/linux/qa_mixed_font_test.go"
# Honor an explicit existing Go module/build cache, but isolate desktop settings.
export GOCACHE="${GOCACHE:-$(go env GOCACHE)}" GOMODCACHE="${GOMODCACHE:-$(go env GOMODCACHE)}"
export HOME="$d/home" XDG_CONFIG_HOME="$d/home/.config" XDG_CACHE_HOME="$d/home/.cache"
export GOWORK=off GOTOOLCHAIN=local FONTCONFIG_FILE="$d/fixture/fonts.conf"
go version
python3 "$here/make_fixture.py" "$d/fixture" "$font"
(cd "$d/motty" && go test -p=1 -c -o "$d/workbench.test" ./internal/workbench)
for QA_MODE in system named; do
  export QA_MODE QA_PROFILE="$d/$QA_MODE"
  for QA_ROLE in select reopen; do
    export QA_ROLE
    "$d/workbench.test" -test.v -test.run '^TestQAMixedPicker$'
  done
  (cd "$d/motty" && go test -p=1 -count=1 -v github.com/vivaui/viva/internal/platform/linux -run '^TestQAMixedGridRasters$')
done
# Use a Python interpreter with PyGObject/Pango installed (can differ from fontTools).
"${GI_PYTHON:-/usr/bin/python3}" "$here/provider_review.py" "$d/motty"

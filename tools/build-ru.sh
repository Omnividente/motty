#!/usr/bin/env bash
# From a clean ru-stable checkout with the pinned ../viva alongside it:
#   bash tools/build-ru.sh FULL_COMMIT_SHA ru-v0.5.8-r1
# No tags, signatures, update feeds or releases are created here.
set -euo pipefail
umask 022
export LC_ALL=C TZ=UTC GIT_NO_REPLACE_OBJECTS=1
unset TAR_OPTIONS GZIP
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_ATTR_NOSYSTEM=1
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.attributesFile GIT_CONFIG_VALUE_0=/dev/null
cd "$(dirname "$0")/.."
root=$PWD
base=5a97d2da8883d665dd636a6cc6f4930c5cfa9f24
viva=6b28f1fdb35661e81a0fc801eb8c5b393d9118d4
source_sha=${1:-}
tag=${2:-}
fail() { echo "build-ru: $*" >&2; exit 1; }
[[ $# == 2 && $source_sha =~ ^[0-9a-f]{40}$ && $tag =~ ^ru-v0\.5\.8-r[1-9][0-9]*$ ]] ||
    fail 'usage: bash tools/build-ru.sh FULL_COMMIT_SHA ru-v0.5.8-rN'
out=$root/build/$tag
[[ ! -e $out ]] || fail "output already exists: $out"

check_source() {
    local status
    [[ $(git -C "$1" rev-parse HEAD) == "$2" ]] || fail "unexpected HEAD: $1"
    status=$(git -C "$1" status --porcelain --untracked-files=all)
    [[ -z $status ]] || fail "dirty checkout: $1"
}
check_source . "$source_sha"
check_source ../viva "$viva"
git merge-base --is-ancestor "$base" HEAD || fail 'not based on Motty v0.5.8'
git diff --quiet "$base" HEAD -- go.mod go.sum third_party internal/localshell/conpty ||
    fail 'dependencies differ from Motty v0.5.8'
for icon in assets/{icon,icon-tile,lockup-dark,lockup-light}.png; do
    [[ $(git rev-parse "HEAD:$icon") != "$(git rev-parse "$base:$icon")" ]] || fail "upstream artwork: $icon"
done

# Isolate ignored files, Git filters, worktree .git files and local version tags.
# Go must stamp the commit itself, not a version inferred from nearby tags.
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
snapshot() {
    git init -q "$work/$1"
    git -C "$work/$1" fetch -q --no-tags --depth=1 "$2" "$3"
    git -C "$work/$1" checkout -q --detach FETCH_HEAD
    check_source "$work/$1" "$3"
}
snapshot motty "$root" "$source_sha"
snapshot viva "$root/../viva" "$viva"
cd "$work/motty"
export SOURCE_DATE_EPOCH
SOURCE_DATE_EPOCH=$(git show -s --format=%ct HEAD)
stamp=$(date -u -d "@$SOURCE_DATE_EPOCH" +%FT%TZ)

export GOENV=off GOWORK=off GOFLAGS=-mod=readonly GOAMD64=v1 CGO_ENABLED=0
export GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org GOVCS='*:off'
unset GOOS GOARCH GOEXPERIMENT GOPRIVATE GONOPROXY GONOSUMDB GOINSECURE
# Also support an already cached modular toolchain selected by Motty's go.mod.
export GOTOOLCHAIN=go1.26.11
[[ $(go version) == 'go version go1.26.11 linux/amd64' ]] || fail 'expected Go 1.26.11 on Linux amd64'
goroot=$(go env GOROOT)
export PATH="$goroot/bin:$PATH" GOTOOLCHAIN=local
for repo in . ../viva; do
    (cd "$repo" && go mod download && go mod verify && git diff --exit-code -- go.mod go.sum)
done
export GOPROXY=off

# Same release flags as Viva build, plus the fork's manual update mode.
# Viva's CLI cannot pass an extra -X, so apply its Windows resources below.
flags='-s -w -buildid= -X motty/internal/workbench.distribution=ru'
windows=$work/windows
linux=$work/terminal-$tag-linux-amd64
mkdir "$windows" "$linux" "$work/out"
GOOS=windows go build -trimpath -buildvcs=true -ldflags "$flags -H=windowsgui" -o "$windows/motty.exe" ./cmd/motty
GOOS=linux go build -trimpath -buildvcs=true -ldflags "$flags" -o "$linux/motty" ./cmd/motty
# Portable only. Viva's system installer would replace the upstream executable.
cp assets/icon.png "$linux/"

# Only the files explicitly listed here enter the archives.
# Microsoft's x64 ConPTY also needs the arm64 console host under emulation.
mkdir "$windows/conpty"
(cd internal/localshell/conpty && cp --parents LICENSE.txt NOTICE.md x64/conpty.dll \
    x64/{x64,arm64}/OpenConsole.exe "$windows/conpty/")
common=$work/common
mkdir -p "$common/licenses/"{viva,go} "$common/motty-data"
cp LICENSE NOTICE THIRD_PARTY_NOTICES.md "$common/"
cp ../viva/{LICENSE,NOTICE,THIRD_PARTY_NOTICES.md} "$common/licenses/viva/"
# Go's tool cache may mark the same text files executable on hosted runners.
install -m 644 "$goroot"/{LICENSE,PATENTS} "$common/licenses/go/"
git ls-files -z -- assets internal third_party | grep -zE '/(LICENSE|NOTICE|PATENTS|COPYING)(\..*)?$' |
    xargs -0 cp --parents -t "$common/"
for target in windows linux; do
    GOOS=$target go list -deps -f '{{with .Module}}{{if not (or .Main .Replace)}}{{.Path}}@{{.Version}} {{.Dir}}{{end}}{{end}}' ./cmd/motty
done | sort -u | while read -r module dir; do
    [[ -n $module ]] || continue
    [[ -f $dir/LICENSE ]] || fail "missing license: $module"
    mkdir -p "$common/licenses/$module"
    (shopt -s nullglob; install -m 644 "$dir"/{LICENSE*,NOTICE*,PATENTS*,AUTHORS*} "$common/licenses/$module/")
done
cat > "$common/motty-data/README.txt" <<'EOF'
Terminal RU — неофициальная сборка на основе Motty

Чтобы хранить настройки и подключения рядом с программой, оставьте папку
motty-data рядом с исполняемым файлом. Для записи в неё нужны права доступа.
В Linux запускайте ./motty прямо из распакованной папки. Установка не нужна.

В папке motty-data хранится и ключ vault.key. Тот, кто скопирует папку,
сможет прочитать сохранённые пароли. Храните резервные копии в надёжном месте.

Обновляйте программу вручную. Закройте её, сделайте резервную копию motty-data,
распакуйте новый архив отдельно и перенесите в него свою папку motty-data.
EOF
cp -R "$common/." "$windows/"
cp -R "$common/." "$linux/"
zip=terminal-$tag-windows-amd64-portable.zip
tgz=terminal-$tag-linux-amd64.tar.gz
go run ./tools/build-ru "$windows" "$work/out/$zip"
for target in windows linux; do
    program=$windows/motty.exe
    if [[ $target == linux ]]; then program=$linux/motty; fi
    go run ./tools/checkbuild -program "$program" -revision "$source_sha" -time "$stamp" -target "$target" -arch amd64
done
# Only the user extracting the archive should have access to the portable profile.
chmod 700 "$linux/motty-data"
tar --format=gnu --sort=name --owner=0 --group=0 --numeric-owner --mtime="@$SOURCE_DATE_EPOCH" \
    -C "$work" -cf - "${linux##*/}" | gzip -n -9 > "$work/out/$tgz"
check_source . "$source_sha"
check_source ../viva "$viva"
cd "$work/out"
sha() { sha256sum "$1" | cut -d' ' -f1; }
cat > build-info.json <<EOF
{
  "tag": "$tag",
  "source_sha": "$source_sha",
  "source_date_epoch": $SOURCE_DATE_EPOCH,
  "upstream": {"tag": "v0.5.8", "sha": "$base"},
  "viva_sha": "$viva",
  "go": "go1.26.11",
  "go_sum_sha256": "$(sha ../motty/go.sum)",
  "viva_go_sum_sha256": "$(sha ../viva/go.sum)",
  "cgo_enabled": false,
  "signed": false,
  "updates": "manual",
  "artifacts": [
    {"platform": "windows/amd64", "file": "$zip", "binary_sha256": "$(sha "$windows/motty.exe")"},
    {"platform": "linux/amd64", "file": "$tgz", "binary_sha256": "$(sha "$linux/motty")"}
  ]
}
EOF
sha256sum "$zip" "$tgz" build-info.json > SHA256SUMS
mkdir -p "$root/build"
mv -T "$work/out" "$out"
echo "Unsigned packages: $out"

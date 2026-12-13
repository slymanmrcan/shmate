#!/bin/sh
# Exercise the packaged installer without contacting GitHub.
set -eu

packages=$(CDPATH= cd "$1" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export HOME="$work/test home"
unset SHMATE_INSTALL_DIR
installer=$packages/install.sh
target=$HOME/.local/bin/shmate
cmp install.sh "$installer"

case $(uname -m) in
    x86_64|amd64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) exit 1 ;;
esac
name=shmate-$(uname -s | tr '[:upper:]' '[:lower:]')-$arch
sh "$installer" --from-dir "$packages"
[ -x "$target" ]
cmp "$packages/$name" "$target"
"$target" --help | grep -q -- '--production'

# A failed upgrade must leave the old file and no temporary directories.
expect_failure() {
    if sh "$installer" "$@" > "$work/log" 2>&1; then
        echo "Unexpected install success for $*" >&2
        exit 1
    fi
    cmp "$packages/$name" "$target"
    [ -z "$(find "$HOME/.local/bin" -name '.shmate.*' -print)" ]
}

cp "$packages/SHA256SUMS" "$work/"
printf 'corrupt' > "$work/$name.tar.gz"
expect_failure --from-dir "$work"
grep -q 'SHA-256 verification failed' "$work/log"
cp "$packages/$name.tar.gz" "$work/"
: > "$work/SHA256SUMS"
expect_failure --from-dir "$work"
cat "$packages/SHA256SUMS" "$packages/SHA256SUMS" > "$work/SHA256SUMS"
expect_failure --from-dir "$work"
expect_failure --unknown

# Serve local fixtures for both supported GitHub URL formats.
mkdir "$work/mock"
cat > "$work/mock/curl" <<'MOCK'
#!/bin/sh
set -eu
while [ "$1" != --output ]; do shift; done
file=${2##*/}
[ "$3" = "https://github.com/slymanmrcan/shmate/releases/$expected_path/$file" ]
cp "$packages/$file" "$2"
MOCK
export packages PATH="$work/mock:$PATH"
chmod +x "$work/mock/curl"
export expected_path=latest/download
expect_failure --release '../wrong'
expect_failure --release ''
export SHMATE_INSTALL_DIR="$work/custom bin"
sh "$installer" --release
cmp "$packages/$name" "$SHMATE_INSTALL_DIR/shmate"
export expected_path=download/v0.1.0-alpha
printf 'old version' > "$SHMATE_INSTALL_DIR/shmate"
sh "$installer" --release v0.1.0-alpha
cmp "$packages/$name" "$SHMATE_INSTALL_DIR/shmate"
printf '#!/bin/sh\nexit 22\n' > "$work/mock/curl"
unset SHMATE_INSTALL_DIR
expect_failure --release

mkdir "$work/link"
ln -s "$target" "$work/link/shmate"
SHMATE_INSTALL_DIR="$work/link" expect_failure --from-dir "$packages"
[ -L "$work/link/shmate" ]
echo 'Installer tests passed'

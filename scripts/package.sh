#!/bin/sh
set -eu

out=$(cd "$1" && pwd)
shift
stage=$(mktemp -d "$out/.package.XXXXXXXX")
trap 'rm -rf "$stage"' EXIT
export LC_ALL=C COPYFILE_DISABLE=1

goroot=$(go env GOROOT)
go_license=$goroot/LICENSE
# Homebrew keeps the Go license beside its libexec directory.
if [ ! -f "$go_license" ] && [ "${goroot##*/}" = libexec ]; then
    go_license=$goroot/../LICENSE
fi

package() {
    os=$1
    arch=$2
    name=shmate-$os-$arch
    dir=$stage/$name
    mkdir -p "$dir/docs/references"
    cp "$out/$name" "$dir/shmate"
    cp LICENSE README.md README.tr.md SECURITY.md CONTRIBUTING.md DESIGN.md config.example.json "$dir/"
    cp docs/BRIEF.md docs/ROADMAP.md "$dir/docs/"
    cp docs/references/layout-a-right-split.png docs/references/shmate.gif "$dir/docs/references/"

    # Collect the modules linked for this target, excluding test dependencies.
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go list -deps \
        -f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}} {{.Dir}}{{end}}{{end}}' \
        ./cmd/shmate > "$stage/deps"
    sort -u "$stage/deps" > "$stage/modules"
    {
        echo "Go standard library and runtime ($(go env GOVERSION))"
        cat "$go_license"
        while read -r module root; do
            [ -n "$module" ] || continue
            printf '\n\n%s\n' "$module"
            license=$root/LICENSE
            if [ ! -f "$license" ]; then
                license=$root/LICENSE.txt
            fi
            cat "$license"
            if [ -f "$root/NOTICE" ]; then
                printf '\n'
                cat "$root/NOTICE"
            fi
        done < "$stage/modules"
    } > "$dir/THIRD_PARTY_NOTICES.txt"
    # Skip host account names, IDs and platform-specific extended attributes.
    if tar --version | grep -q bsdtar; then
        tar --format ustar --uid 0 --gid 0 --uname root --gname root \
            -czf "$out/$name.tar.gz" -C "$stage" "$name"
    else
        tar --owner=0 --group=0 --numeric-owner -czf "$out/$name.tar.gz" -C "$stage" "$name"
    fi
}

cp install.sh "$out/install.sh"
for platform do
    package "$platform" amd64
    package "$platform" arm64
done
cd "$out"
set -- install.sh
for dir in "$stage"/shmate-*; do
    set -- "$@" "${dir##*/}.tar.gz"
done
if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$@" > SHA256SUMS
else
    shasum -a 256 "$@" > SHA256SUMS
fi

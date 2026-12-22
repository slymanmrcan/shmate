#!/bin/sh
set -eu

script=$(pwd)/scripts/next-release.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null
git init -q "$work"
cd "$work"
git config user.name 'Release test'
git config user.email 'release@example.invalid'
git commit -qm base --allow-empty
git tag v1.2.9
git tag v1.2.10
git tag v2.0.0-rc.1
git tag v3.0.00
[ -z "$(sh "$script")" ]
git commit -qm next --allow-empty
[ "$(sh "$script")" = v1.2.11 ]
git tag -a v1.2.11 -m release
[ -z "$(sh "$script")" ]
git checkout -q --detach HEAD^
[ -z "$(sh "$script")" ]
echo "Release version tests passed"

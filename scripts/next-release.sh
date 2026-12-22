#!/bin/sh
# Run in a full checkout with tags. An empty result means no new release.
set -eu

latest=$(git tag --sort=-version:refname | awk '/^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$/ { print; exit }')
[ -n "$latest" ] || { echo "No stable version tag found" >&2; exit 1; }

# Re-running an already released push must not republish it or roll back latest.
if git merge-base --is-ancestor HEAD "$latest"; then
    exit 0
fi
git merge-base --is-ancestor "$latest" HEAD || {
    echo "Latest stable tag $latest is outside this commit's history" >&2
    exit 1
}
patch=${latest##*.}
printf '%s.%s\n' "${latest%.*}" "$((patch + 1))"

#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# Read a scalar from a top-level section of wails.yaml, e.g. project version.
read_yaml() {
    awk -v section="$1" -v key="$2" '
        /^[[:space:]]*#/ || /^[[:space:]]*$/ { next }
        /^[^[:space:]]/ {
            current = $0
            sub(/:.*/, "", current)
            next
        }
        current == section && $1 == key ":" {
            $1 = ""
            sub(/^[[:space:]]+/, "")
            sub(/[[:space:]]+#.*$/, "")
            gsub(/^["'\'']|["'\'']$/, "")
            print
            exit
        }
    ' wails.yaml
}

version="$(read_yaml project version)"
if [ -z "$version" ]; then
    echo "error: wails.yaml has no project.version" >&2
    exit 1
fi

tag="${1:-}"
if [ -z "$tag" ]; then
    echo "usage: scripts/release.sh vX.Y.Z (current version: v$version)" >&2
    exit 1
fi
if [[ "$tag" != v* ]]; then
    tag="v$tag"
fi

expected="v$version"
if [[ "$tag" != "$expected" ]]; then
    echo "error: $tag does not match wails.yaml project.version $version (expected $expected)" >&2
    exit 1
fi

if [[ -n "$(git status --porcelain)" ]]; then
    echo "error: working tree is not clean" >&2
    exit 1
fi

if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
    echo "error: tag $tag already exists" >&2
    exit 1
fi

scripts/bundle.sh

# The bundle script must not leave anything for the tag to miss.
if [[ -n "$(git status --porcelain)" ]]; then
    echo "error: the build changed tracked files; commit them and retry" >&2
    exit 1
fi

git tag -a "$tag" -m "$tag"
git push origin "$tag"
echo "pushed $tag; GitHub Actions will publish the release"

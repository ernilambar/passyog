#!/usr/bin/env bash
# Run the quality gate and build the publishable macOS bundle.
#
#   ./scripts/bundle.sh
#
# Produces the .app bundle, its -macos-arm64.zip archive and SHA256SUMS under
# dist/. The zip name matches what the homebrew-tap cask scripts expect. Only
# darwin/arm64 is supported: no Intel build, no universal binary.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

# Read a scalar from a top-level section of wails.yaml, e.g. project product_name.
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
    ' "$root/wails.yaml"
}

app_name="$(read_yaml project product_name)"
binary_name="$(read_yaml project binary_name)"
version="$(read_yaml project version)"
deployment_target="$(read_yaml darwin minimum_version)"
if [ -z "$app_name" ] || [ -z "$binary_name" ] || [ -z "$version" ] || [ -z "$deployment_target" ]; then
    printf 'error: wails.yaml must define project.product_name, project.binary_name, project.version and darwin.minimum_version\n' >&2
    exit 1
fi

if [ "$(uname -s)" != "Darwin" ]; then
    printf 'error: this app targets macOS only (this host is %s)\n' "$(uname -s)" >&2
    exit 1
fi

macos_version="$(sw_vers -productVersion)"
if ! awk -v v="$macos_version" 'BEGIN { split(v, p, "."); exit !(p[1] + 0 >= 15) }'; then
    printf 'error: macOS 15 or later required (this host is %s)\n' "$macos_version" >&2
    exit 1
fi

# hw.optional.arm64 stays 1 on Apple silicon even under Rosetta, where uname -m
# reports x86_64; checking the hardware keeps an Intel build from passing as the
# supported target.
if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" != "1" ]; then
    printf 'error: Apple silicon required; this is an Intel Mac\n' >&2
    exit 1
fi

wails="${WAILS:-$(command -v wails3 || true)}"
if [ -z "$wails" ]; then
    wails="$(go env GOPATH)/bin/wails3"
fi
if [ ! -x "$wails" ]; then
    wails_version="$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)"
    printf 'error: wails3 CLI not found; install with:\n' >&2
    printf '  go install github.com/wailsapp/wails/v3/cmd/wails3@%s\n' "$wails_version" >&2
    exit 1
fi

printf '==> gofmt\n'
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
    printf 'error: not gofmt-formatted:\n%s\n' "$unformatted" >&2
    exit 1
fi

printf '==> go vet\n'
go vet ./...

printf '==> go test\n'
go test ./...

printf '==> go build\n'
go build -o /dev/null ./...

printf '==> wails3 build (darwin/arm64)\n'
rm -rf dist
mkdir -p dist
"$wails" build --targets darwin/arm64

built_app="$root/bin/$app_name.app"
if [ ! -d "$built_app" ]; then
    printf 'error: expected bundle not found: %s\n' "$built_app" >&2
    exit 1
fi

dist_app="$root/dist/$app_name.app"
ditto "$built_app" "$dist_app"

binary="$dist_app/Contents/MacOS/$binary_name"
app_arch="$(lipo -archs "$binary" 2>/dev/null || true)"
if [ "$app_arch" != "arm64" ]; then
    printf 'error: expected arm64 app binary, got: %s\n' "${app_arch:-none}" >&2
    exit 1
fi

min_version="$(plutil -extract LSMinimumSystemVersion raw -o - "$dist_app/Contents/Info.plist" 2>/dev/null || true)"
if [ "$min_version" != "$deployment_target" ]; then
    printf 'error: expected LSMinimumSystemVersion %s, got: %s\n' "$deployment_target" "${min_version:-none}" >&2
    exit 1
fi

binary_version="$(vtool -show-build "$binary" 2>/dev/null | awk '/minos/ { print $2; exit }')"
if [ "$binary_version" != "$deployment_target" ]; then
    printf 'error: expected Mach-O minos %s, got: %s\n' "$deployment_target" "${binary_version:-none}" >&2
    exit 1
fi

printf '==> package\n'
zip="$root/dist/$app_name-macos-arm64.zip"
# --norsrc --noextattr keeps AppleDouble ._* entries out of the archive; the
# signature lives in the Mach-O and CodeResources, not in an xattr.
ditto -c -k --norsrc --noextattr --keepParent "$dist_app" "$zip"
(cd "$root/dist" && shasum -a 256 "$app_name-macos-arm64.zip" >SHA256SUMS)

printf '\nbundle:  %s\narchive: %s\ndigest:  %s\nversion: %s\n' \
    "$dist_app" "$zip" "$(cat "$root/dist/SHA256SUMS")" "$version"

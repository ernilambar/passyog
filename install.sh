#!/usr/bin/env bash
# Download and install the latest Passyog release on macOS.
#
#   curl -fsSL https://raw.githubusercontent.com/ernilambar/passyog/main/install.sh | bash
#   ./install.sh --version v0.1.0 --dir "$HOME/Applications"
#
# Only macOS 15 or later on Apple silicon is supported. The release archive is
# verified against the SHA256SUMS published with it before it is installed.
set -euo pipefail

repo="ernilambar/passyog"
app_name="Passyog"
archive="$app_name-macos-arm64.zip"
install_dir="/Applications"
version=""

usage() {
    cat <<'EOF'
usage: install.sh [--version vX.Y.Z] [--dir DIR]

  --version VERSION  install a specific release (default: latest)
  --dir DIR          install into DIR (default: /Applications)
  -h, --help         show this help
EOF
}

while [ "$#" -gt 0 ]; do
    case "$1" in
        --version)
            if [ "$#" -lt 2 ] || [ -z "$2" ]; then
                printf 'error: --version needs a value\n' >&2
                exit 2
            fi
            version="$2"
            shift 2
            ;;
        --dir)
            if [ "$#" -lt 2 ] || [ -z "$2" ]; then
                printf 'error: --dir needs a value\n' >&2
                exit 2
            fi
            install_dir="$2"
            shift 2
            ;;
        -h | --help)
            usage
            exit 0
            ;;
        *)
            printf 'unknown argument: %s\n\n' "$1" >&2
            usage >&2
            exit 2
            ;;
    esac
done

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
# reports x86_64; checking the hardware keeps an Intel Mac from passing.
if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" != "1" ]; then
    printf 'error: Apple silicon required; this is an Intel Mac\n' >&2
    exit 1
fi

if command -v curl >/dev/null 2>&1; then
    fetch() { curl -fsSL --proto '=https' --retry 3 -o "$2" "$1"; }
elif command -v wget >/dev/null 2>&1; then
    fetch() { wget -q -O "$2" "$1"; }
else
    printf 'error: curl or wget is required to download the release\n' >&2
    exit 1
fi

if [ -z "$version" ]; then
    release_url="https://github.com/$repo/releases/latest/download"
else
    if [[ "$version" != v* ]]; then
        version="v$version"
    fi
    release_url="https://github.com/$repo/releases/download/$version"
fi

tmp="$(mktemp -d "${TMPDIR:-/tmp}/passyog-install.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT

printf '==> downloading %s\n' "$archive"
if ! fetch "$release_url/$archive" "$tmp/$archive"; then
    printf 'error: failed to download %s\n' "$release_url/$archive" >&2
    exit 1
fi
if ! fetch "$release_url/SHA256SUMS" "$tmp/SHA256SUMS"; then
    printf 'error: failed to download %s\n' "$release_url/SHA256SUMS" >&2
    exit 1
fi

expected="$(awk -v file="$archive" '$2 == file || $2 == "*" file { print $1; exit }' "$tmp/SHA256SUMS")"
if [ -z "$expected" ]; then
    printf 'error: %s is missing from SHA256SUMS\n' "$archive" >&2
    exit 1
fi

if command -v shasum >/dev/null 2>&1; then
    actual="$(shasum -a 256 "$tmp/$archive" | awk '{ print $1 }')"
elif command -v sha256sum >/dev/null 2>&1; then
    actual="$(sha256sum "$tmp/$archive" | awk '{ print $1 }')"
else
    actual="$(openssl dgst -sha256 "$tmp/$archive" | awk '{ print $NF }')"
fi

if [ "$actual" != "$expected" ]; then
    printf 'error: checksum mismatch for %s\n' "$archive" >&2
    printf '  expected: %s\n  actual:   %s\n' "$expected" "$actual" >&2
    exit 1
fi
printf '==> checksum verified\n'

extract="$tmp/extract"
mkdir -p "$extract"
if command -v ditto >/dev/null 2>&1; then
    ditto -x -k "$tmp/$archive" "$extract"
else
    unzip -q "$tmp/$archive" -d "$extract"
fi

app_src="$extract/$app_name.app"
if [ ! -d "$app_src" ]; then
    printf 'error: %s.app not found in %s\n' "$app_name" "$archive" >&2
    exit 1
fi

if ! mkdir -p "$install_dir" 2>/dev/null; then
    printf 'error: could not create %s\n' "$install_dir" >&2
    exit 1
fi
if [ ! -w "$install_dir" ]; then
    printf 'error: %s is not writable; use sudo or pass --dir\n' "$install_dir" >&2
    exit 1
fi

dest="$install_dir/$app_name.app"
lsregister="/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"
if pkill -f "$dest/Contents/MacOS/" 2>/dev/null; then
    while pgrep -f "$dest/Contents/MacOS/" >/dev/null 2>&1; do
        sleep 0.1
    done
fi

rm -rf "$dest"
ditto "$app_src" "$dest"
if [ -x "$lsregister" ]; then
    "$lsregister" -f "$dest" >/dev/null 2>&1 || true
fi

printf 'Installed %s to %s\n' "$app_name" "$dest"
printf 'Open it with: open "%s"\n' "$dest"

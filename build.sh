#!/usr/bin/env bash
# Cross-compile the UnRen-Go application for the supported 64-bit targets.
# The Actions workflow additionally builds and pairs a native rpycdec decoder
# for each target. This script builds the Go executable set only.

set -Eeuo pipefail

OUTPUT_DIR="dist"
BINARY_NAME="unren-go"

# GOOS GOARCH output suffix
TARGETS=(
    "windows amd64 windows-x64.exe"
    "windows arm64 windows-arm64.exe"
    "linux amd64 linux-x64"
    "linux arm64 linux-arm64"
    "darwin amd64 macos-x64"
    "darwin arm64 macos-arm64"
)

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"
mkdir -p "$OUTPUT_DIR"

# Remove stale output before compiling so a partial build cannot be mistaken
# for a complete platform set.
rm -f "$OUTPUT_DIR"/"$BINARY_NAME"-*

# Windows executables need a VERSIONINFO resource for Explorer's Details tab.
# go-winres generates architecture-specific .syso files that the Go compiler
# embeds automatically. The files are removed when this script exits.
needs_windows_resource=false
for target in "${TARGETS[@]}"; do
    read -r goos _ _ <<< "$target"
    if [[ "$goos" == "windows" ]]; then
        needs_windows_resource=true
        break
    fi
done

cleanup_resources() {
    rm -f "$ROOT_DIR"/rsrc_windows_*.syso
}
trap cleanup_resources EXIT

if [[ "$needs_windows_resource" == true ]]; then
    VERSION="$(sed -nE 's/^const version = "([^"]+)".*/\1/p' main.go | head -n 1)"
    if [[ -z "$VERSION" ]]; then
        echo "ERROR: Could not read the application version from main.go." >&2
        exit 1
    fi

    go install github.com/tc-hib/go-winres@v0.3.3
    GO_BIN="$(go env GOPATH)/bin"
    if command -v cygpath >/dev/null 2>&1; then
        GO_BIN="$(cygpath -u "$GO_BIN")"
    fi
    export PATH="$GO_BIN:$PATH"

    FILE_VERSION="${VERSION}.0"
    echo "Generating Windows VERSIONINFO resources (${FILE_VERSION})..."
    go-winres make --in winres/winres.json --arch amd64,arm64 \
        --file-version "$FILE_VERSION" \
        --product-version "$FILE_VERSION"
    test -f rsrc_windows_amd64.syso
    test -f rsrc_windows_arm64.syso
    echo
fi

echo "Building UnRen-Go for supported 64-bit platforms..."
echo

for target in "${TARGETS[@]}"; do
    read -r goos goarch suffix <<< "$target"
    output="$OUTPUT_DIR/$BINARY_NAME-$suffix"

    echo "Building $output ($goos/$goarch)..."
    if ! env CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" \
        go build -trimpath -ldflags="-s -w" -o "$output" .; then
        rm -f "$output"
        echo "ERROR: Build failed for $goos/$goarch." >&2
        exit 1
    fi

    size=$(wc -c < "$output" | tr -d '[:space:]')
    echo "OK: $output ($size bytes)"
    echo
done

echo "Build completed successfully."
echo "Generated Go binaries:"
ls -lh "$OUTPUT_DIR"

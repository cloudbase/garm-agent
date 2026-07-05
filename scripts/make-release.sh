#!/bin/bash
set -e

VERSION=$(git describe --tags --match='v[0-9]*' --dirty --always)
RELEASE="$PWD/release"

mkdir -p "$RELEASE"

if [ -n "${GARM_REF:-}" ]; then
    VERSION=$(git describe --tags --match='v[0-9]*' --always "$GARM_REF")
fi

BUILD_DIR="build/$VERSION"
if [ ! -d "$BUILD_DIR" ]; then
    # The container build computes its own VERSION (e.g. a clean checkout inside
    # the build image drops the -dirty suffix the host tree carries), so the
    # recomputed path may not exist. Fall back to the sole build output dir when
    # there is exactly one, and adopt its version for the artifact names.
    dirs=(build/*/)
    if [ ${#dirs[@]} -eq 1 ] && [ -d "${dirs[0]}" ]; then
        BUILD_DIR="${dirs[0]%/}"
        VERSION="$(basename "$BUILD_DIR")"
    else
        echo "missing $BUILD_DIR (run 'make build-static' first)"
        exit 1
    fi
fi

echo "Packaging garm-agent release $VERSION"

ARCHES=("amd64" "arm64")

# Ship the raw binaries (uncompressed) so they can be downloaded and run
# directly, each alongside a .sha256 checksum.
emit() {
    local src="$1" name="$2"
    if [ ! -f "$src" ]; then
        echo "missing $src"
        exit 1
    fi
    cp "$src" "$RELEASE/$name"
    (cd "$RELEASE" && sha256sum "$name" > "$name.sha256")
}

for arch in "${ARCHES[@]}"; do
    emit "$BUILD_DIR/linux/$arch/garm-agent" "garm-agent-linux-$arch-$VERSION"
    emit "$BUILD_DIR/windows/$arch/garm-agent.exe" "garm-agent-windows-$arch-$VERSION.exe"
done

echo "Release artifacts written to $RELEASE:"
ls -1 "$RELEASE"

#!/bin/sh

GARM_SOURCE="/build/garm-agent"
git config --global --add safe.directory /build/garm-agent
cd $GARM_SOURCE

CURRENT_BRANCH=$(git rev-parse --abbrev-ref HEAD)
if [ ! -z "$GARM_REF" ] && [ "$GARM_REF" != "$CURRENT_BRANCH" ];then
    git checkout $GARM_REF
fi

cd $GARM_SOURCE

OUTPUT_DIR="/build/output"
VERSION=$(git describe --tags --match='v[0-9]*' --dirty --always)
BUILD_DIR="$OUTPUT_DIR/$VERSION"


mkdir -p "$BUILD_DIR/linux/amd64" "$BUILD_DIR/linux/arm64" \
    "$BUILD_DIR/windows/amd64" "$BUILD_DIR/windows/arm64"

# garm-agent is pure Go: every target cross-compiles with CGO disabled and links
# statically by default, so no C toolchain or cross-compilers are needed.
export CGO_ENABLED=0
USER_ID=${USER_ID:-$UID}
USER_GROUP=${USER_GROUP:-$(id -g)}

LDFLAGS="-s -w -X github.com/cloudbase/garm-agent/cmd.Version=$VERSION"

# Linux
GOOS=linux GOARCH=amd64 go build -o "$BUILD_DIR/linux/amd64/garm-agent" -ldflags "$LDFLAGS" .
GOOS=linux GOARCH=arm64 go build -o "$BUILD_DIR/linux/arm64/garm-agent" -ldflags "$LDFLAGS" .

# Windows
GOOS=windows GOARCH=amd64 go build -o "$BUILD_DIR/windows/amd64/garm-agent.exe" -ldflags "$LDFLAGS" .
GOOS=windows GOARCH=arm64 go build -o "$BUILD_DIR/windows/arm64/garm-agent.exe" -ldflags "$LDFLAGS" .

git checkout $CURRENT_BRANCH || true
chown $USER_ID:$USER_GROUP -R "$OUTPUT_DIR"

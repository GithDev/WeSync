#!/usr/bin/env bash
set -euo pipefail

: "${SYNCTHING_VERSION:?SYNCTHING_VERSION must be set, e.g. v2.2.0}"
ANDROID_API=24
OUT=/src/platform/android/app/src/main/jniLibs/arm64-v8a/libsyncthing.so
WORK=$(mktemp -d)

git clone --quiet --depth 1 --branch "$SYNCTHING_VERSION" https://github.com/syncthing/syncthing.git "$WORK/syncthing"
cd "$WORK/syncthing"

CGO_ENABLED=1 EXTRA_LDFLAGS="-s -checklinkname=0" go run build.go \
    -goos android -goarch arm64 \
    -cc "$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android${ANDROID_API}-clang" \
    -no-upgrade \
    -version "$SYNCTHING_VERSION" \
    -build-out "$OUT" \
    build syncthing

go version -m "$OUT" | head -3
echo "[syncthing] $SYNCTHING_VERSION -> $OUT ($(du -h "$OUT" | cut -f1))"

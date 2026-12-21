#!/bin/sh
# Builds the panel program as a static binary, and its protocol test.
#
#   panel/build.sh <version>
#
# Needs g++, make, curl and ca-certificates, as on Debian trixie (arm64 is what the Pi runs):
#   docker run --rm -v "$PWD":/src -w /src debian:trixie-slim sh -c \
#     'apt-get update && apt-get install -y --no-install-recommends g++ make curl ca-certificates \
#      && panel/build.sh 0.0.0-test && panel/build/panel-protocol-test panel/build/panel'
#
# Output: panel/build/panel and panel/build/panel-protocol-test.
set -eu

VERSION="${1:?usage: panel/build.sh <version>}"
# The version is pasted into a compiler flag, so it may hold nothing a shell or the compiler would read
case "$VERSION" in
  *[!A-Za-z0-9._+-]*)
    echo "panel/build.sh: version '$VERSION' may hold only letters, digits and . _ + -" >&2
    exit 2
    ;;
esac

# hzeller/rpi-rgb-led-matrix, pinned to one commit of its master branch (2026-12-14). To move the pin,
# change the commit, download its tarball once, read it, and record the new checksum here.
MATRIX_COMMIT=6d137a4abea24dbb543844462862b508938670f7
MATRIX_SHA256=096189231a459a5d05865df32f4d095ae00d815dc8e11921446bd81e14196c5c
MATRIX_URL="https://github.com/hzeller/rpi-rgb-led-matrix/archive/$MATRIX_COMMIT.tar.gz"

PANEL="$(cd "$(dirname "$0")" && pwd)"
BUILD="$PANEL/build"
TARBALL="$BUILD/rpi-rgb-led-matrix-$MATRIX_COMMIT.tar.gz"
MATRIX="$BUILD/rpi-rgb-led-matrix-$MATRIX_COMMIT"

mkdir -p "$BUILD/objects"

matrix_tarball_is_right() {
  [ -f "$TARBALL" ] && echo "$MATRIX_SHA256  $TARBALL" | sha256sum --check --status
}

if ! matrix_tarball_is_right; then
  curl --fail --silent --show-error --location --retry 3 --output "$TARBALL" "$MATRIX_URL"
  if ! matrix_tarball_is_right; then
    echo "panel/build.sh: $MATRIX_URL does not have the sha256 $MATRIX_SHA256" >&2
    echo "  it has $(sha256sum "$TARBALL" | cut -d' ' -f1); refusing to build from it" >&2
    rm -f "$TARBALL"
    exit 1
  fi
  # A new tarball: nothing unpacked from an earlier one may survive
  rm -rf "$MATRIX"
fi

if [ ! -d "$MATRIX" ]; then
  tar -xzf "$TARBALL" -C "$BUILD"
fi

# The library's own Makefile and flags (-O3, link-time optimisation), with one exception. Its config.mk
# asks for -march=native, which is the machine that BUILDS: a release built on a CI runner or a laptop
# would then hold instructions the Pi Zero 2 W's Cortex-A53 does not have. Name the Pi's processor.
case "$(uname -m)" in
  aarch64) CPU_FLAGS="-mcpu=cortex-a53" ;;
  # Any other machine can only ever run --simulate
  *) CPU_FLAGS="" ;;
esac
make -C "$MATRIX/lib" librgbmatrix.a CPU_ARCH_FLAGS="$CPU_FLAGS"

CXXFLAGS="-std=c++17 -O2 -Wall -Wextra -Werror $CPU_FLAGS"
# The version as a C string, quotes included. Kept apart from CXXFLAGS, which is split into words
VERSION_DEFINE="-DCELESTIAL_VERSION=\"$VERSION\""

OBJECTS=""
for source in "$PANEL"/src/*.cc; do
  object="$BUILD/objects/$(basename "$source" .cc).o"
  # The library's headers are not ours to make warning-free, hence -isystem
  # shellcheck disable=SC2086
  g++ $CXXFLAGS "$VERSION_DEFINE" -isystem "$MATRIX/include" -c "$source" -o "$object"
  OBJECTS="$OBJECTS $object"
done

# Static, so that a release runs whatever libraries the device has. The library's objects hold
# link-time-optimisation bytecode, so the link needs -flto to turn them into code. The linker warns
# that getpwnam and getgrnam need shared libraries at run time: they are in the library's
# drop-privileges code, which the panel never calls. -s leaves out the debugging symbols, which are
# more than half of the file and of no use on a device nobody can log in to.
# shellcheck disable=SC2086
g++ -static -s -O2 -flto=auto $CPU_FLAGS -o "$BUILD/panel" $OBJECTS "$MATRIX/lib/librgbmatrix.a" \
  -lrt -lm -lpthread

# shellcheck disable=SC2086
g++ $CXXFLAGS "$VERSION_DEFINE" -o "$BUILD/panel-protocol-test" \
  "$PANEL/test/protocol_test.cc" "$PANEL/src/boot_dot.cc"

echo "built $BUILD/panel ($("$BUILD/panel" --version)) and $BUILD/panel-protocol-test"

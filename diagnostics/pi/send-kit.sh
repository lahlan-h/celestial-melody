#!/usr/bin/env bash
# Copies the test kit to the Pi, into ~/celestial-melody-diagnostics. Run from the repository's top folder
# after building hwtest (Dockerfile.hwtest) and drawing the frames (laptop/make-test-frames.ts). Any
# arguments are passed to ssh, for a connection that is already open.
set -euo pipefail

PI="pi@celestial.local"

cd "$(dirname "$0")"
cp panel-tests.sh watch.sh watch-drawing-thread.sh watch-sd-interrupt-thread.sh node-panel-test.mts kit/
COPYFILE_DISABLE=1 tar --create --gzip --no-xattrs --directory kit . \
  | ssh "$@" "$PI" "mkdir -p celestial-melody-diagnostics && tar --extract --gzip --directory celestial-melody-diagnostics && ls -la celestial-melody-diagnostics"

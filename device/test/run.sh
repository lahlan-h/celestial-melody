#!/usr/bin/env bash
# Checks everything in device/ that can be checked without a Pi. Run it on the laptop; it needs Docker.
#   device/test/run.sh
#
# 1. Static: bash -n, shellcheck, and systemd-analyze verify on every unit (static-checks.sh).
# 2. Live: a Debian trixie container booted with the same systemd as the Pi (257) and stand-ins for the
#    selector and the release. provision.sh is run in it twice, the container is restarted as the Pi would
#    be, and the units are driven through every path the design relies on (integration.sh).
#
# What this cannot show is listed in device/README.md: the firmware, the kernel command line, the
# watchdog, the panel, the SD card. Those need the Pi.
set -euo pipefail

DEVICE_DIRECTORY="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
IMAGE=celestial-device-test
CONTAINER="celestial-device-test-$$"

docker build --quiet --tag "$IMAGE" "$DEVICE_DIRECTORY/test" > /dev/null

echo "######## static checks"
docker run --rm --volume "$DEVICE_DIRECTORY:/device:ro" "$IMAGE" bash /device/test/static-checks.sh

echo "######## live checks"
trap 'docker rm --force "$CONTAINER" > /dev/null 2>&1' EXIT
# systemd is the container's first process; --privileged gives it loop devices and mounts. Docker hands a
# container its root with private mount propagation, where a booted machine has it shared, so that is
# put right before systemd starts: sandboxed services then see mounts come and go as they do on the Pi.
docker run --detach --name "$CONTAINER" --privileged --cgroupns=private --stop-signal=SIGRTMIN+3 \
  --tmpfs /run --tmpfs /run/lock --tmpfs /tmp --volume "$DEVICE_DIRECTORY:/device:ro" \
  "$IMAGE" /bin/sh -c 'mount --make-rshared / && exec /sbin/init' > /dev/null

phase() {
  if ! docker exec "$CONTAINER" bash /device/test/integration.sh "$1"; then
    echo "---- phase $1 failed; what the celestial units and the data mount logged last:"
    docker exec "$CONTAINER" journalctl --no-pager --lines=80 --output=short-monotonic \
      --unit='celestial-*' --unit=data.mount
    exit 1
  fi
}

wait_for_boot() {
  for _ in $(seq 1 60); do
    if docker exec "$CONTAINER" systemctl is-system-running --wait > /dev/null 2>&1; then
      return
    fi
    # "degraded" is also a finished boot; integration.sh looks at the units it cares about
    if [[ "$(docker exec "$CONTAINER" systemctl is-system-running 2> /dev/null)" == degraded ]]; then
      return
    fi
    sleep 1
  done
  echo "the container did not finish booting" >&2
  exit 1
}

restart() {
  echo "---- restarting the container: $1"
  docker restart "$CONTAINER" > /dev/null
  wait_for_boot
}

wait_for_boot
phase provision
restart "as the Pi is restarted after provisioning"
phase units
phase acceptance
phase damage-repairable
restart "with a damaged data filesystem"
phase after-repair
phase damage-gutted
restart "with a data filesystem that has lost its directories"
phase after-gutted
phase damage-beyond-repair
restart "with a destroyed data filesystem"
phase unusable
echo "---- waiting for the container to stop, which is how a container restarts itself"
docker wait "$CONTAINER" > /dev/null
docker start "$CONTAINER" > /dev/null
wait_for_boot
phase after-erase
echo "######## all checks passed"

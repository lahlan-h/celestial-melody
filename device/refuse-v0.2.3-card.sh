#!/usr/bin/env bash
# Fails, and says why, on a card that is set up for v0.2.3 or an earlier release of the first build. That
# card is the quick way back to v0.2.3, and nothing here can undo a setup made over it.
#
# install-release.sh runs this on the Pi before it copies anything there, and provision.sh runs it before
# it changes anything. It changes nothing itself.
set -euo pipefail

# What v0.2.3's pi/setup.sh leaves on a card. The files are looked for, not a running container: a card
# whose Docker is stopped or broken is still that card. The releases up to v0.1.1 had a boot light in place
# of the boot dot. The volume holds the PIN and the Spotify login, and its name starts with the name of the
# folder compose.yaml was in; only root can see it, so install-release.sh's own look relies on the units.
traces=(
  /etc/systemd/system/celestial-melody-boot-dot.service
  /etc/systemd/system/celestial-melody-boot-light.service
  /var/lib/docker/volumes/*_celestial-melody-data
)

for trace in "${traces[@]}"; do
  if [[ -e "$trace" ]]; then
    cat >&2 << MESSAGE
This card is set up for v0.2.3, the first build ($trace is there).
Nothing has been changed. Setting this build up over it would spoil the quick way back to v0.2.3.

Keep this card as it is and set this build up on a second, freshly flashed SD card. See "Going back to
v0.2.3" in device/README.md. To go ahead on this card all the same, read "Setting up over a v0.2.3 card"
there first, then pass --over-v0.2.3.
MESSAGE
    exit 1
  fi
done

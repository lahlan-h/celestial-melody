#!/usr/bin/env bash
# Runs this checkout's code on the Pi, to see a change on the real panel before releasing it. The code is
# copied to the Pi and mounted over the released image's, so it has that image's dependencies to run on: a
# change that adds a dependency can only be tried by releasing it. Run it from the Mac:
#   pi/try.sh            runs this checkout's code
#   pi/try.sh released   goes back to the released image's own code
set -euo pipefail

PI="pi@celestial.local"

cd "$(dirname "$0")/.."

if [[ "${1:-}" == "released" ]]; then
  ssh "$PI" "cd celestial-melody && docker compose up -d --force-recreate celestial-melody && rm -rf trial"
  exit
fi

npm run build --workspace @celestial-melody/web

# Sent and started over one connection, so an SSH key that needs a touch needs only one. The Mac's own
# .env, config and node_modules stay behind: the Pi has its own of each
COPYFILE_DISABLE=1 tar --create --gzip --no-xattrs \
  --exclude node_modules --exclude ".env*" --exclude packages/core/data \
  package.json packages pi/compose.trial.yaml \
  | ssh "$PI" "
    set -e
    cd celestial-melody
    rm -rf trial && mkdir trial
    tar --extract --gzip --directory trial
    docker compose -f compose.yaml -f trial/pi/compose.trial.yaml up -d --force-recreate celestial-melody
  "

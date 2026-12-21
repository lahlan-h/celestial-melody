FROM node:26-bookworm-slim AS build
WORKDIR /app

# rpi-led-matrix compiles its native driver during npm ci
RUN apt-get update \
  && apt-get install -y --no-install-recommends python3 make g++ \
  && rm -rf /var/lib/apt/lists/*

# Only the manifests are copied before npm ci, so a change to source code reuses the node_modules layer
COPY package.json package-lock.json ./
COPY packages/ada5407/package.json packages/ada5407/
COPY packages/ada5407-mimic/package.json packages/ada5407-mimic/
COPY packages/core/package.json packages/core/
COPY packages/display/package.json packages/display/
COPY packages/types/package.json packages/types/
COPY packages/typescript-config/package.json packages/typescript-config/
COPY packages/web/package.json packages/web/
RUN npm ci

COPY packages packages
RUN npm run build --workspace @celestial-melody/web


FROM node:26-bookworm-slim
WORKDIR /app/packages/core

# nmcli is how core controls the host's NetworkManager
RUN apt-get update \
  && apt-get install -y --no-install-recommends network-manager \
  && rm -rf /var/lib/apt/lists/*

# node_modules is a layer of its own, so the Pi only downloads it again when a dependency changes
COPY --from=build /app/node_modules /app/node_modules
# core reads the released version from the root package.json
COPY --from=build /app/package.json /app/package.json
COPY --from=build /app/packages /app/packages

# On the Pi Zero 2 W, V8's top compiler never finishes a job: its threads run flat out, the Pi heats up and
# the drawing code is left uncompiled. The compiler below it finishes, and draws a frame just as fast
CMD ["node", "--no-turbofan", "--import", "tsx", "src/index.ts"]

# syntax=docker/dockerfile:1
# Builds a release: the directory /release with app, panel, updater, VERSION and MANIFEST, as ONE image
# layer. The updater on a device downloads that layer and unpacks it; it refuses an image of any other
# shape (`updater verify <image>` checks a pushed image the same way).
#
#   docker build --platform linux/arm64 --build-arg VERSION="$(cat VERSION)" \
#     --build-arg RELEASE_NOTES="$(dev/release-notes)" -t celestial-melody .
#
# With `--target selector --output build` instead of the tag it puts the selector in build/.
#
# The image also runs anywhere as a preview: `docker run -p 8080:8080 celestial-melody` starts the app
# with --dev, which needs no panel and no Pi. The image holds no certificates, so that preview has no weather;
# `make dev` has.

# ---- the panel: C++, linked statically against the pinned matrix library
FROM debian:trixie-slim AS panel
ARG VERSION
RUN test -n "$VERSION" || { echo "pass --build-arg VERSION=<version>, as in the VERSION file" >&2; exit 1; }
# The panel is compiled for the Pi's processor; on another architecture build.sh would quietly make a
# binary that can only simulate
RUN test "$(uname -m)" = aarch64 \
  || { echo "a release is built on arm64: pass --platform linux/arm64" >&2; exit 1; }
RUN apt-get update \
  && apt-get install -y --no-install-recommends g++ make curl ca-certificates \
  && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY panel/build.sh panel/build.sh
COPY panel/src panel/src
COPY panel/test panel/test
RUN panel/build.sh "$VERSION"


# ---- the dashboard: checked, then built into files the app embeds
FROM node:24-trixie-slim AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-fund --no-audit
COPY web ./
RUN npm run test && npm run build


# ---- the Go programs: vetted, tested, then built
FROM golang:1.27-trixie AS build
ARG VERSION
RUN test -n "$VERSION" || { echo "pass --build-arg VERSION=<version>, as in the VERSION file" >&2; exit 1; }
# What the version brings, for the dashboard. The tests below read it too, and refuse what a display could not show.
ARG RELEASE_NOTES
RUN test -n "$RELEASE_NOTES" \
  || { echo "pass --build-arg RELEASE_NOTES=<notes>, as dev/release-notes prints them" >&2; exit 1; }
ENV CGO_ENABLED=0
WORKDIR /src
COPY go.mod ./
COPY cmd cmd
COPY internal internal
COPY test test
COPY --from=web /src/internal/webui/dist internal/webui/dist
# The test of the Go panel client against the real panel finds it here
COPY --from=panel /src/panel/build/panel panel/build/panel

# -short leaves out the four-minute update tests (`make test-update`, and CI, run those)
RUN --mount=type=cache,target=/root/.cache/go-build \
  go vet ./... && go test -short ./...

RUN --mount=type=cache,target=/root/.cache/go-build \
  go build -trimpath \
    -ldflags "-s -w -X github.com/lahlan-h/celestial-melody/internal/buildinfo.Version=$VERSION \
      -X github.com/lahlan-h/celestial-melody/internal/buildinfo.Notes=$RELEASE_NOTES" \
    -o /out/ ./cmd/app ./cmd/updater ./cmd/selector

RUN mkdir /release \
  && cp /out/app /out/updater panel/build/panel /release/ \
  && printf '%s\n' "$VERSION" > /release/VERSION \
  && /release/updater manifest /release
# provision.sh and the updater both refuse a release whose programs do not all report its VERSION
RUN for program in app panel updater; do \
      test "$(/release/$program --version)" = "$VERSION" \
        || { echo "$program reports $(/release/$program --version), not $VERSION" >&2; exit 1; }; \
    done


# ---- the selector: installed once on a device and never updated, so not part of a release
FROM scratch AS selector
COPY --from=build /out/selector /selector


# ---- the release image. The single COPY is the single layer.
FROM scratch
ARG VERSION
COPY --from=build /release /release
LABEL org.opencontainers.image.version=$VERSION
# A display reads this one before it offers the release: see NotesLabel in internal/registry
ARG RELEASE_NOTES
LABEL io.github.lahlan-h.celestial-melody.notes=$RELEASE_NOTES
EXPOSE 8080
ENTRYPOINT ["/release/app", "--dev"]

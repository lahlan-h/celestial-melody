# The owner's laptop has Docker and no Go, so every target runs in a container.
#   make dev           the preview, on http://localhost:8080
#   make mimic         the preview with the panel and the device's state drawn in this terminal, and open to
#                      phones on the home network
#   make test          the quick checks
#   make web           the dashboard alone: its checks, then its build
#   make test-update   the update tests: bad image, failed health check, network drop, power cut, and the way
#                      from the previous version and back
#   make image         the release image, runnable as a preview on port 8080

VERSION := $(shell cat VERSION)
IMAGE := celestial-melody:$(VERSION)
# One plain image, without attestations, as CI pushes it: see .github/workflows/release.yml. A version without notes
# that a display can show is not built.
BUILD := notes="$$(dev/release-notes $(VERSION))" && docker build --platform linux/arm64 --provenance=false \
  --build-arg VERSION=$(VERSION) --build-arg RELEASE_NOTES="$$notes"
PANEL_TOOLS := apt-get update -qq \
  && apt-get install -y -qq --no-install-recommends g++ make curl ca-certificates >/dev/null

PANEL := panel/build/panel

# The dashboard, built into the Go package that embeds it. Its packages live in a volume, because those a Mac
# installs in web/node_modules hold programs for a Mac.
DASHBOARD := internal/webui/dist/index.html
WEB_SOURCES := $(shell find web -name node_modules -prune -o -type f -print)
npm = docker run --rm --volume "$(1)":/src --workdir /src/web \
  --volume $(2):/src/web/node_modules node:24-trixie-slim sh -ec
NPM := $(call npm,$(CURDIR),celestial-melody-node-modules)
NPM_INSTALL := cmp -s package-lock.json node_modules/installed || { npm ci --no-fund --no-audit; \
  cp package-lock.json node_modules/installed; }

# The version that devices update from, whose programs the update tests put on their simulated one. Named by its
# commit because the tag v0.4.0 was put on the wrong commit, one of an earlier build.
PREVIOUS_COMMIT := f7dcb41b8ba173d1ef1f580c0203e728fbb6b365
PREVIOUS := build/previous
PREVIOUS_DASHBOARD := $(PREVIOUS)/internal/webui/dist/index.html

# `go run` for a program that serves the dashboard on port 8080 of the address given: the same container as dev/go,
# plus the port and a terminal. The app is given what a display has in its device.env from the file .env, if there is
# one: see .env.example. A version whose notes are still to be written runs without them.
RUN_WITHOUT_HARDWARE = docker run --rm --interactive --tty --name celestial-melody-dev \
  --publish $(1):8080:8080 $(if $(wildcard .env),--env-file .env) \
  --volume "$(CURDIR)":/src --workdir /src \
  --volume celestial-melody-go-modules:/go/pkg/mod \
  --volume celestial-melody-go-build:/root/.cache/go-build \
  --env CGO_ENABLED=0 golang:1.27-trixie go run \
  -ldflags "-X github.com/lahlan-h/celestial-melody/internal/buildinfo.Version=$(VERSION) \
    -X github.com/lahlan-h/celestial-melody/internal/buildinfo.Notes=$$(dev/release-notes $(VERSION))"

.PHONY: web test test-panel test-update image release-dir dev mimic clean

# Type checks and tests the dashboard, then builds it
web:
	$(NPM) '$(NPM_INSTALL); npm run test; npm run build'

$(DASHBOARD): $(WEB_SOURCES)
	$(NPM) '$(NPM_INSTALL); npm run build'

# The previous version's source, with its own dashboard built into it. Made again when the commit above changes.
$(PREVIOUS_DASHBOARD): Makefile
	rm -rf $(PREVIOUS)
	mkdir -p $(PREVIOUS)
	git archive --output build/previous.tar $(PREVIOUS_COMMIT)
	tar -xf build/previous.tar -C $(PREVIOUS)
	rm build/previous.tar
	$(call npm,$(CURDIR)/$(PREVIOUS),celestial-melody-previous-node-modules) '$(NPM_INSTALL); npm run build'

# Checks the dashboard, vets the Go code and runs every test except the four-minute update tests
test: web
	dev/go vet ./...
	dev/go test -short -count=1 ./...

# Builds the panel program in a Debian container and runs its own protocol test (about two minutes)
$(PANEL): VERSION panel/build.sh $(wildcard panel/src/* panel/test/*)
	docker run --rm --platform linux/arm64 --volume "$(CURDIR)":/src --workdir /src debian:trixie-slim sh -c \
	  '$(PANEL_TOOLS) && panel/build.sh $(VERSION) && panel/build/panel-protocol-test panel/build/panel'

# Runs the Go panel client against the real panel program in its simulate mode
test-panel: $(PANEL)
	dev/go test -count=1 -v ./test/panel/ -args -require-panel

# Installs good and bad releases on a simulated device with the real programs (about four minutes). An app
# without its dashboard answers its front page with an error, for which the updater rightly gives it up.
test-update: $(PANEL) $(DASHBOARD) $(PREVIOUS_DASHBOARD)
	dev/go test -count=1 -v -timeout 15m ./test/update/ -args -require-panel -require-previous

# Builds the release image, tests included
image:
	$(BUILD) --tag $(IMAGE) .

# Extracts the release and the selector from the image build into build/, for device/install-release.sh
release-dir: image
	rm -rf build/release build/selector
	mkdir -p build/release
	docker rm --force celestial-melody-release-dir >/dev/null 2>&1 || true
	docker create --name celestial-melody-release-dir $(IMAGE) >/dev/null
	docker cp celestial-melody-release-dir:/release/. build/release/
	docker rm celestial-melody-release-dir >/dev/null
	$(BUILD) --target selector --output type=local,dest=build .
	ls -l build/release build/selector

# Runs the app without a panel or a Pi, on http://localhost:8080. Photos and settings stay in build/dev-data; delete
# it to start afresh.
dev: $(DASHBOARD)
	$(call RUN_WITHOUT_HARDWARE,127.0.0.1) ./cmd/app --dev --data=build/dev-data

# The same, with the picture the panel would show and the device's state drawn in this terminal: cmd/mimic/README.md.
# It answers on every network the laptop is on, so that a phone at home can open the dashboard, and the screen says
# where: at the laptop's address on the network its traffic leaves by, as a Mac tells it.
mimic: $(DASHBOARD)
	$(call RUN_WITHOUT_HARDWARE,0.0.0.0) ./cmd/mimic --data=build/dev-data --home-address="$$(ipconfig getifaddr \
	  "$$(route -n get default 2>/dev/null | awk '/interface:/ { print $$2 }')" 2>/dev/null)"

# Removes what the targets above built
clean:
	rm -rf build panel/build
	docker rmi --force $(IMAGE) >/dev/null 2>&1 || true

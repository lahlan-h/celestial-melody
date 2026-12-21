# The owner's laptop has Docker and no Go, so every target runs in a container.
#   make test          the quick checks
#   make test-update   the update tests: bad image, failed health check, network drop, power cut
#   make image         the release image, runnable as a preview on port 8080

VERSION := $(shell cat VERSION)
IMAGE := celestial-melody:$(VERSION)
# One plain image, without attestations, as CI pushes it: see .github/workflows/release.yml
BUILD := docker build --platform linux/arm64 --provenance=false --build-arg VERSION=$(VERSION)
PANEL_TOOLS := apt-get update -qq \
  && apt-get install -y -qq --no-install-recommends g++ make curl ca-certificates >/dev/null

PANEL := panel/build/panel

.PHONY: test test-panel test-update image verify-image release-dir dev clean

# Vets everything and runs every test except the three-minute update tests
test:
	dev/go vet ./...
	dev/go test -short -count=1 ./...

# Builds the panel program in a Debian container and runs its own protocol test (about two minutes)
$(PANEL): VERSION panel/build.sh $(wildcard panel/src/* panel/test/*)
	docker run --rm --platform linux/arm64 --volume "$(CURDIR)":/src --workdir /src debian:trixie-slim sh -c \
	  '$(PANEL_TOOLS) && panel/build.sh $(VERSION) && panel/build/panel-protocol-test panel/build/panel'

# Runs the Go panel client against the real panel program in its simulate mode
test-panel: $(PANEL)
	dev/go test -count=1 -v ./test/panel/ -args -require-panel

# Installs good and bad releases on a simulated device with the real programs (about three minutes)
test-update: $(PANEL)
	dev/go test -count=1 -v -timeout 15m ./test/update/ -args -require-panel

# Builds the release image, tests included
image:
	$(BUILD) --tag $(IMAGE) .

# Checks, before anything is pushed, that the image is one a device's updater would install
verify-image:
	rm -rf build/image-oci
	mkdir -p build/image-oci
	$(BUILD) --output type=oci,dest=- . | tar -x -C build/image-oci
	dev/go test -count=1 -v ./test/image/ -args -oci-layout=/src/build/image-oci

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

# Runs the app without a panel or a Pi, on http://localhost:8080 (the same container as dev/go, plus the port)
dev:
	docker run --rm --interactive --tty --name celestial-melody-dev --publish 127.0.0.1:8080:8080 \
	  --volume "$(CURDIR)":/src --workdir /src \
	  --volume celestial-melody-go-modules:/go/pkg/mod \
	  --volume celestial-melody-go-build:/root/.cache/go-build \
	  --env CGO_ENABLED=0 golang:1.27-trixie go run ./cmd/app --dev --data=build/dev-data

# Removes what the targets above built
clean:
	rm -rf build panel/build
	docker rmi --force $(IMAGE) >/dev/null 2>&1 || true

GO ?= go
SHOTS ?= build/shots
BIN = Anker Prime Desktop
APP = build/darwin-$(shell $(GO) env GOARCH)/$(BIN).app
# Prefer an installed Developer ID Application identity for local macOS builds,
# then the legacy self-signed identity, else ad hoc. One stable identity keeps
# the Bluetooth grant across rebuilds; local builds always skip notarization.
SIGN ?= $(shell security find-identity -v -p codesigning 2>/dev/null | awk -F'"' '/Developer ID Application:/ { print $$2; found=1; exit } END { if (!found) exit 1 }' || (security find-identity -p codesigning 2>/dev/null | grep -q '"$(BIN)"' && echo "$(BIN)" || echo -))

.PHONY: build app run demo test vet check generate shots shots-headless

build:
	CGO_ENABLED=0 $(GO) build ./...

# The macOS app, without a disk image or notarization.
app:
	$(GO) tool mygo build -skip-dmg -skip-notarize -sign "$(SIGN)"

run:
	$(GO) tool mygo dev

demo: app
	"$(APP)/Contents/MacOS/$(BIN)" -demo

test:
	MYGO_CHECK_ACCESS=1 MYGO_CHECK_SCENE=1 $(GO) test ./...

vet:
	$(GO) vet ./...
	$(GO) tool mygo vet

generate:
	$(GO) tool mygo generate

check: vet test
	GOOS=windows GOARCH=amd64 $(GO) vet ./...
	GOOS=linux GOARCH=amd64 $(GO) vet ./...
	$(GO) tool mygo i18n check -generated
	python3 tools/contract.py verify

# Every screen, light and dark, wide and narrow, and the menu bar panel, in
# Chinese; the main pages again in English and Japanese, for how they fit.
shots: app
	"$(APP)/Contents/MacOS/$(BIN)" -demo -lang zh-Hans -shots "$(abspath $(SHOTS))"
	for l in en ja; do "$(APP)/Contents/MacOS/$(BIN)" -demo -lang $$l -shots "$(abspath $(SHOTS))/$$l"; done

# Fast deterministic headless screenshot capture via MyGo's offscreen tester
# (works on Linux/macOS/Windows without window-manager resizing interference).
shots-headless:
	$(GO) run . -demo -headless -lang zh-Hans -shots "$(abspath $(SHOTS))"
	for l in en ja; do $(GO) run . -demo -headless -lang $$l -shots "$(abspath $(SHOTS))/$$l"; done

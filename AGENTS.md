# anker-prime-desktop

A desktop app (Go, MyGo native UI) that shows and controls Anker devices over
Bluetooth, on macOS, Windows and Linux, plus the Python debugger the protocol was reverse-engineered with.
README.md has the layout; docs/adding-a-device.md the path for a new model.

## Rules

- The Python debugger is the reference for what a byte means. A decoding
  change goes into `debugger/anker_prime_ble` first, then
  `debugger/.venv/bin/python tools/contract.py export`, then the Go decoder
  until `go test ./internal/device/...` replays every fixture again.
  `contract.py verify` fails on a stale contract.
- Decrypt a frame by its `0x40` flag, never by device: some telemetry is
  plaintext (`internal/ff09#Crypto.Open`).
- The firmware reuses one GCM nonce for every frame in both directions;
  `internal/ff09` does the same on purpose.
- Every model is one entry in `internal/model#Models` with a decoder
  registered in `internal/device#decoders`. Views and the backend read
  capabilities from the model, never from a model number.
- Store fields and reactive MyGo 1.0 signals change only on the UI thread.
  Link goroutines hand results to the backend's callbacks, which `Store.Post`
  them (`internal/backend#newLink`). Views live in `internal/ui` on top of
  `internal/ui/theme` (paint-time `style.LightDark` tokens) and
  `internal/ui/uikit` (shared controls, motion, and telemetry).
- Nothing touches the Bluetooth stack (CoreBluetooth, WinRT, BlueZ) until
  `ble.NewCentral`: tests never raise the permission prompt. No cgo:
  `CGO_ENABLED=0` builds everything. Code above `internal/ble` is the same on
  every system; only `internal/ble` has per-system files.
- User-visible text comes from `locales/` (en is the source; zh-Hans and ja
  must have every key). Run `go tool mygo generate` after editing a catalog
  and commit `locales/catalog_gen.go`. Links and the backend return sentinel
  errors (`internal/link/status.go`, `internal/store`) and notice kinds; the
  views word them.
- The Anker account ID lives in the file `anker-user-id` of the user data
  directory, mode 0600, not the Keychain (`internal/backend#userIDFile`
  says why). Never log or print it. `ANKER_USER_ID` overrides it for
  development builds.
- The app never talks to Anker's servers. The account ID only marks the
  session: the user pastes one or the app generates a random one.
- Covers need no cloud: any id below 65536 works, and the charger keeps the
  last four pushed (docs/screensaver.md).

## Release

Bump `version` in `mygo.json`, add its section to `CHANGELOG.md` (the
update window shows it), commit, then push the tag `v<version>` (or trigger
`release.yml` via `workflow_dispatch`): `.github/workflows/release.yml`
builds all six platform targets in parallel, signs and notarizes macOS builds
with Apple Developer ID + `xcrun notarytool` (keychain profile `anker-notary`
configured in `mygo.json`), verifies `codesign`/`spctl`/`stapler`, signs the
update archives with `MYGO_UPDATER_PRIVATE_KEY`, computes `SHA256SUMS` once,
uploads `update-*.json` manifests last, and publishes the release. Installed
apps update from the latest release. The updater key lives in
`~/Library/Application Support/mygo/update-keys` on lyjw's Mac; losing it
strands installed apps.

macOS releases require six repository secrets: `MACOS_SIGNING_IDENTITY`,
`MACOS_CERTIFICATE`, `MACOS_CERTIFICATE_PASSWORD`, `APPLE_NOTARY_KEY`,
`APPLE_NOTARY_KEY_ID`, and `APPLE_NOTARY_ISSUER_ID`. Local `make app` passes
`-skip-notarize` and picks an installed Developer ID Application identity (or
the legacy self-signed `"Anker Prime Desktop"` identity, else `-`) so local
rebuilds keep the macOS Bluetooth grant.

## Verify

```bash
make check
make shots-headless
```

`make check` runs `go vet ./...`, `go tool mygo vet`,
`MYGO_CHECK_ACCESS=1 MYGO_CHECK_SCENE=1 go test ./...`, Windows/Linux cross
`go vet`, `go tool mygo i18n check -generated`, and
`python3 tools/contract.py verify`. For native macOS vibrancy verification,
build with `make app` and run with `-demo -shots /tmp/anker-shots` (add
`-lang en`, `-lang ja`). CoreBluetooth aborts a process without Bluetooth
permission: run the built binary from a terminal that has it, or `open` the
app, to test against real devices.

# Reverse-Engineering BLE Control Commands

How every writable control command on the **A2687 (160W Prime Charger)** and
**A110G (20K 220W Prime Power Bank)** was captured, decrypted, and verified
end-to-end without cloud calls or jailbroken phones. Reuse this workflow when
adding future Anker Prime devices or auditing new firmware releases.

```
iPhone (Anker app) + Pinky (USB/WDA)
        │  automated UI sweep + JSONL event log
        ▼
macOS PacketLogger (New iOS Trace over USB) ──► .pklg v2 trace
        │  little-endian HCI/ATT parser + AES-GCM nonce-reuse keystream XOR
        ▼
Plaintext TX/RX TLVs ──► Python reference (debugger/) ──► spec/ contract ──► Go app ──► real-hardware smoke test
```

---

## 1. Why real iPhone HCI capture instead of sideloading or static APK analysis

Two dead ends were ruled out before setting up the iPhone capture pipeline:

1. **Running the iOS app directly on Apple Silicon macOS is blocked.** Both
   the US (`com.anker.charging`) and CN (`com.anker.charging.cn`) App Store
   builds opt out of Apple Silicon Mac compatibility (`supportedDevices` has no
   Mac entries), and sideloading via PlayCover requires disabling SIP/AMFI.
2. **Static Android APK decompilation stops at the native BLE kit.** In the
   Flutter APK, `libapp.so` exposes Dart method/parameter names, but the actual
   `0xFF09` TLV assembly lives inside the iJiami VMP-protected native
   `ak_iot_kit` library while `classes.dex` is only a stub loader.

Capturing live HCI Bluetooth packets from an unjailbroken iPhone over USB via
Apple's **PacketLogger** gives ground-truth wire bytes for every feature in the
official app with zero binary patching.

---

## 2. Prerequisites (macOS + iPhone)

1. **Xcode & PacketLogger**: Install Xcode and Apple's *Additional Tools for
   Xcode*, placing `PacketLogger.app` in `/Applications/`.
2. **iPhone Developer Mode**: Enable *Settings → Privacy & Security → Developer
   Mode* on the iPhone and trust the Mac over USB.
3. **Apple *Bluetooth for iOS* logging profile**: Download and install the
   official profile from Apple Developer Profiles & Logs onto the iPhone.
   - **Expiry trap**: Apple's Bluetooth logging profile expires automatically
     after a few months. An expired profile produces a 260-byte `.pklg`
     containing only a metadata record (`iOS Device connection has been lost`)
     and **0 HCI ACL frames**, with no obvious error banner in PacketLogger.
     Reinstall a fresh profile from Apple Developer whenever iOS traces come
     back empty.
4. **USB cable required**: Wireless Xcode pairing is not enough for iOS HCI
   tracing; plug the iPhone into the Mac via USB before starting a trace.

---

## 3. Coexisting automated iPhone control (Pinky) + USB PacketLogger

Manually tapping through dozens of toggles while recording exact timestamps is
slow and error-prone. We drove the official Anker iOS app automatically using
[**Pinky**](https://github.com/DIYgod/pinky) (`Pinky.app` + MCP server
`/Applications/Pinky.app/Contents/MacOS/Pinky mcp`, backed by WebDriverAgent
and CoreDevice) **at the same time as `PacketLogger` `New iOS Trace` over the
same USB cable**.

### Verified coexistence & workflow rules

- **No USB exclusivity conflict**: Both Pinky and PacketLogger multiplex over
  macOS `usbmuxd` / `remoted`. Continuous 10–15 minute captures (30,000+ HCI
  records, 1,000–2,700 `0xFF09` frames) completed with zero Bluetooth drops.
- **Flutter UI interaction**: The Anker app is built with Flutter, whose
  iOS accessibility tree often merges nested controls or exposes generic
  containers. Combining screenshot/OCR inspection (`phone_observe`) with
  targeted taps (`phone_tap` / `phone_swipe`) proved fast and reliable.
- **Structured event log (`events.jsonl`)**: Record a UTC/local timestamped
  JSONL entry right before and after every UI action, pausing **≥ 3 seconds**
  between writes (≥ 6 seconds for display language changes on A2687, whose
  ESP32 takes ~4.3 s to reload assets). That makes correlating every UI change
  to its exact BLE TX frame and subsequent telemetry echo unambiguous.
- **Single-session rule**: Start **File → New iOS Trace** *before* opening the
  device page in the Anker app so the capture covers the ECDH handshake,
  initial `0x0030`/`0x0200`/`0x020A` probes, and every control write inside
  **one unbroken BLE connection**. Reconnecting mid-sweep negotiates a new
  ECDH session key and breaks same-session keystream reuse.
- **Stop before Save**: PacketLogger cannot save/export while a trace is live.
  Stop recording first, then save as `.pklg`.
- **Restore & privacy discipline**: Restore every toggled setting to its
  baseline before stopping the trace (avoid destructive controls like factory
  reset, remove device, or firmware update). **Never commit raw `.pklg` or
  `.har` files** — they contain live session keys, account IDs, and personal
  device metadata.

---

## 4. Parsing `.pklg` v2 and recovering plaintext via AES-GCM nonce reuse

### `.pklg` v2 binary layout

Modern macOS `PacketLogger.app` (v26+) writes `.pklg` v2 records with a
**little-endian 13-byte header** (`<IIIB`, not big-endian):

| Offset | Size | Field | Notes |
| --- | --- | --- | --- |
| `0` | 4 | `rec_len` | Payload length in bytes after the 4-byte length field (`9 + data_len`) |
| `4` | 4 | `ts_sec` | Timestamp seconds (local wall clock on macOS PacketLogger) |
| `8` | 4 | `ts_usec` | Timestamp microseconds |
| `12` | 1 | `rec_type` | `0x02` = HCI ACL TX (phone → device), `0x03` = HCI ACL RX (device → phone), `0xFC` = metadata |

Inside `0x02` / `0x03` HCI ACL packets:
1. Strip the 4-byte HCI ACL header (handle + PB/BC flags + length) and reassemble
   continuation fragments (`PB == 0x01`) per connection handle.
2. Strip the 4-byte L2CAP header (`CID == 0x0004` for ATT).
3. Filter ATT opcodes:
   - TX: `0x52` (Write Command) / `0x12` (Write Request) on the `0xFF09` write
     characteristic handle;
   - RX: `0x1B` (Handle Value Notification) on the `0xFF09` notify handle.
4. Reassemble multi-packet `0xFF09` frames (`FF 09 <len16le> ... <xor>`) and
   multi-part transport fragments when `cmd_hi & 0x80` (`FLAG_FRAGMENTED`) is
   set (1-byte `(part<<4)|total` header followed by raw ciphertext+tag).

### Same-session AES-GCM keystream recovery

Both A2687 and A110G derive an AES-128-GCM session key via ECDH P-256 on
`0x0021`, so the private key never crosses the air. However, the firmware
**reuses a single GCM nonce for every encrypted frame in both directions**
within one BLE connection:

```
C_a ⊕ C_b = P_a ⊕ P_b
```

Once a known-plaintext template `P_ref` of length `L` is XORed against a
same-session ciphertext `C_ref`, the resulting `L`-byte keystream
`K = C_ref ⊕ P_ref` decrypts every other frame in that connection up to byte
`L`:

1. **Short frames & ACKs (0–20 B)**:
   - Every control write begins with `A1 01 21 A2 ...` and ends with
     `FE 04 <epoch_u32le>` (or typed `FE 05 03 <epoch_u32le>`). Comparing the
     decrypted timestamp against the PacketLogger wall-clock timestamp gives an
     instant sub-second sanity check (`dt ∈ [-1s, 0s]`).
   - Standard control ACKs are always `00 A1 01 31`.
2. **Telemetry & snapshots (up to 208 B)**:
   - On **A2687**, `0x0300` frames have deterministic TLV headers, port blocks
     (voltage/current/power matching visible readings, idle ports zeroed), and
     known serial/MAC/firmware strings.
   - On **A110G**, when the official 64-byte authenticated `0x0200` probe is
     used, all `0x0200` / `0x0300` / `0x0223` responses switch to `enc=1`.
     Because `0x0300` has identical structure to earlier plaintext captures
     (`captures/powerbank-*.jsonl`), matching known fields recovers the first
     ~164 bytes of keystream immediately.
3. **Extending keystream past `0x0300` via variable-length TLV shifting**:
   - On A110G, `0x0200` snapshots ran 200–208 bytes — longer than `0x0300` —
     leaving the trailing bytes initially opaque.
   - Changing the custom clock display text (`0xC0`) from 4 bytes (`"xxxx"`)
     to 5 bytes (`"ANKER"`) and 8 bytes (`"PRIME TE"`) shifted every subsequent
     TLV (`0xE1`, `0xE2`, `0xFE`) rightward by 1 to 4 bytes **within the same
     keystream**. XORing the shifted snapshots against the unshifted baseline
     chained plaintext recovery cleanly all the way to byte 208, confirming
     100% of `0x0200` with zero remaining gaps.

---

## 5. Implementation, cross-language contract & real-hardware verification

Every newly decoded command and telemetry field follows the repository's
single-source-of-truth pipeline:

1. **Python reference first**: Add constants, TLV builders, and decoder updates
   in `debugger/anker_prime_ble/{ff09,device,charger,powerbank}.py` and
   document the evidence in `docs/charger.md` / `docs/powerbank.md`.
2. **Export the contract**:
   ```bash
   python3 tools/contract.py export
   python3 internal/device/testdata/gen_quirks.py
   ```
   This regenerates `spec/protocol.json` (request byte vectors + constants),
   `spec/fixtures/*.json`, and `internal/device/testdata/quirks.json`.
3. **Mirror in Go & UI**: Implement matching builders/decoders in
   `internal/ff09` and `internal/device`, expose capability flags in
   `internal/model` (views never branch on model numbers), wire link/backend/demo
   actions, add localized UI controls (`locales/{en,zh-Hans,ja}.json` +
   `go tool mygo generate`), and verify locally with `make check`.
4. **Live hardware verification on macOS**:
   - **Quit the Anker app on iPhone first**: a device connected to the phone
     stops advertising over BLE.
   - **CoreBluetooth TCC permission**: Non-GUI subshells abort with `SIGABRT`
     (exit 134) as soon as CoreBluetooth initializes. Run live BLE probes
     (`cmd/bleprobe`, `cmd/linkprobe`, or a custom smoke runner) inside a
     Bluetooth-authorized `Terminal.app` session, or build a signed app with
     `make app`.
   - **Keep real user data isolated**: When running `-live -shots <dir>` to
     capture real-device native macOS screenshots, **always pass
     `-data /tmp/<isolated-dir>`** (placing copies of `settings.json`,
     `anker-user-id`, and `covers/` under `<isolated-dir>/data/`). Running
     `-shots` against the live data directory clears `settings.json` during
     the empty-state capture step.

### Firmware quirks uncovered by live testing

- **A2687 `0x0206 mode=2` dual-ACK timing**: Activating custom mode emits an
  intermediate `0x04` ACK immediately followed by the real `0x00` ACK ~119 ms
  later. Draining `PauseSelect` (150 ms) immediately after the first reply
  swallows the `0x00` ACK; `internal/link/controls.go#sendWrite` defers the
  post-step drain until after awaiting the follow-up `0x00` ACK.
- **A2687 `0x0202` language echo latency**: Changing display language takes
  ~4.3–4.5 s to echo in `0x0300 0xB0` while ESP32 reloads UI assets; UI
  optimistic state holds for 6 s so controls do not snap back prematurely.
- **A2687 `0x0209` frozen countdown tail**: Canceling a port timer flips
  `cd_en` to `0`, while `total_sec` and `remaining_sec` stay frozen at their
  last values — decoders always gate on `cd_en != 0`.
- **A2687 `0x021D` write-only protocol mask & 3-of-4 PPS cap**: Protocol masks
  are never echoed in `0x0300` or `0x0200` (persisted locally in
  `settings.json`), and firmware allows at most 3 of `{PD 12V, 5–11V PPS,
  5–16V PPS, 4.5–21V PPS}` enabled simultaneously per port.
- **A110G settings echo only in `0x0200`**: `0x0300` never carries settings;
  after every A110G control write, `internal/link/controls.go#sendWrite`
  re-arms the 64-byte authenticated `0x0200` snapshot to pull updated state.
- **A110G `0x0205` custom mode enum is `0x03`**: Smart Dynamic is `0x00`,
  Longevity is `0x02`, and Custom Mode is `0x03` (not `0x01`), with slot
  echoed in `0x0200 0xB1`. Creating/deleting custom presets is app-side only.
- **A110G `0x0207` custom display text constraints**: Accepts 1–8 ASCII
  letters and spaces (`[A-Za-z ]`) only; digits and non-ASCII characters are
  rejected.

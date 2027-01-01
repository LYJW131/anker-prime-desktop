# Anker Prime Power Bank (20K, 220W) — A110G

Field map for the power bank's telemetry, with the evidence behind each entry.
For how it was worked out — and the five hypotheses that were wrong along the
way — see [NOTES.md](../NOTES.md).

Everything below is pushed at 1 Hz once a session is open, with no polling.

**An Anker account ID is required**, though not to start the stream. The bank
begins streaming from the plain handshake and then drops the link after 26
seconds; sending it on `0x0027` is what makes the session persist. See
[The 26-second session](#the-26-second-session).

Target device on which it was observed:

| | |
|---|---|
| model | **A110G** — Anker Prime Power Bank (20K, 220W), Black Myth: Wukong edition |
| advertised name | `AJ7DLCH0F49600286` |
| MAC | `7C:E9:13:78:CA:DA` |
| CoreBluetooth address (this Mac) | `AABFD37C-5524-715F-1F3E-6B167D41ED4B` |
| firmware | `v0.0.5.1`, `v0.0.5.2` (MCU) / `v1.7.0.7` (ESP32 via `0x0030`) |

Product specs that the captures line up with: 220 W total output across 2x USB-C
plus 1x USB-A, 100 W USB-C input (20 V / 5 A), and a Pogo-pin charging base —
either the 100 W A1902 or the 150 W 3-port A1903. The dock captures here peaked
at 99.4 W, and Anker documents that a bank on the A1902 base cannot output to
other devices while charging, which matches those captures showing both USB-C
ports as empty.

## A110B

The regular 20K 220W bank is an **A110B**. Everything else on this page was
measured on the A110G; this is what an A110B (firmware `v0.0.5.2` MCU,
`v1.7.0.7` ESP32) showed while charging on C1, then discharging through C1, C2
and A in turn:

- its model byte is `06` instead of `0A`; the five bytes after it,
  `35 59 55 00 04`, are the same as on the A110G;
- `0x0030` answers with `A110B`, `A110B_mcu` and `A110B_esp32`;
- the handshake, `0x0200` and `0x0300` decode with the map below. A small 5 V
  load moved from port to port showed up in that port's block alone, and `0xA6`
  read the same power each time: C1 3.4 W, C2 1.6 W, A 3.4 W;
- C1 kept its last 3.4 W after the load came off, the sticky power slot again;
- `0x0202` to `0x0207` work as on the A110G: language, auto-lock, always-on,
  brightness, all three charging modes, Pomodoro switch and duration, and every
  clock setting were each written, read back from `0x0200` and restored;
- `0x021D` is acknowledged with `00` for every UFCS/SCP combination on C1 and C2.
  The mask echoes nowhere in `0x0200`, so the ACK is the only evidence.

Not tested yet: output above 5 V, two ports at once, the charging base, and
whether a custom charging mode or the protocol mask changes what a port
negotiates.
`internal/device/testdata/gen_quirks.py` keeps one `0x0300` frame from the
charging session, noted down cut off inside C2's block:

    A2 1B3D         27.61 %
    A3 01 01 1A     1h26m to full
    A5 01 A201      41.8 W in
    A8 02 C600 1500 A201   C1 in, 19.8 V x 2.1 A = 41.6 W, reported 41.8 W

## Snapshot-only settings (`0x0200`)

`0x0200` carries every writable setting (unlike the A2687 charger, A110G does
**not** echo settings in `0x0300`). All fields below were verified against live
control writes on `v1.7.0.7` (`v0.0.5.2` MCU):

| field | meaning | how verified |
|---|---|---|
| `0xA2` | **ESP32 firmware version integer** | `1605` = `v1.6.0.5`, `1707` = `v1.7.0.7` (matches A2687 `1606`/`1610`) |
| `0xA4` | **Fault / protection bitmask** | `0x0000` normal, `0x0004` (bit 2) when thermally limited |
| `0xA8` | **Temperature 1 (°C)** | mirrors `0xBC` / `0x0300 0xAF` |
| `0xA9` | **Battery health %** | held at `100` while brightness moved `0xAA` |
| `0xAA` | **Screen brightness %** (`0..100`) | moved `100 → 60 → 30 → 100` on `0x0204` |
| `0xAB` | **Packed timeout + always-on**: `(always_on << 7) \| timeout_idx` | moved `0x80..0x83` (`0x0203 A2`) and `0x80 ↔ 0x00` (`0x0203 A3`) |
| `0xAC` | **Pomodoro timer, seconds** (`u16le`) | moved `1500 → 900 → 1200 → 1800 → 1500` on `0x0206 A2` |
| `0xAD` | **Display language** (`0`=EN, `1`=ZH) | moved `1 ↔ 0` on `0x0202` |
| `0xAE` | **Clock screensaver state** (10B): `byte[0]` (`bit7`=ON, `bit6`=Always, `bit4`=Custom, `bit3`=12h), `byte[1]` = style `0/1/2` | tracked all five `0x0207` sub-writes |
| `0xAF` | **Charging mode** (`0`=Smart, `2`=Longevity, `3`=Custom) | moved `0 ↔ 2` and `0 ↔ 3` on `0x0205` |
| `0xB1` | **Custom charging mode slot** (`0`=inactive, `1+`=active slot) | echoed `A7[0]=0x01` while `0xAF=0x03`, cleared to `0` on restore |
| `0xC0` | **Custom clock display text** (`0..8` ASCII `[A-Za-z ]`, variable length) | tracked `"lyjw" → "ANKER" → "PRIME TE" → "lyjw"`; persists in flash after restoring Standard theme (`0x0200` total length varies 200–208 B) |
| `0xE1` | **Clock screensaver mirror** (10B): `byte[0]` flags, `byte[1]` category (`0`=Standard, `1`=Custom), `byte[2]` standard theme `0/1/2` | XOR-matched `0xAE` on every `0x0207` transition |
| `0xE2` | **Pomodoro mirror** `[enabled, seconds u16le]` | tracked `0x0206 A3` and `A2` |

Still unidentified: `0xA3` (constant `7` across months), `0xA5`/`0xB0` (`0`),
and `0xBE` (`0x0300 0xB1`: `5 → 6 → 27`, likely cycle or boot counter). All
remaining bytes of the 200–208 B authenticated `0x0200` snapshot are decoded.

## Control commands (`grp=0x0F` → `grp=0x11` ACK `00 A1 01 31`)

All commands below were verified end-to-end on `v1.7.0.7` (`v0.0.5.2` MCU).
Note that `0x0206` and `0x021D` require a **typed 5-byte `FE 05 03 <epoch>`**,
while the rest take bare 4-byte `FE 04 <epoch>`:

| command | body (`A1 01 21 …` unless noted) | notes |
|---|---|---|
| `0x0030` | `A1(4):<ep> A2(40):<uid>` | Dual-MCU firmware query (`v0.0.5.2` / `v1.7.0.7`, `A110G_mcu` / `A110G_esp32`) |
| `0x0200` | `A2(3):04"CN" A3(41):04<uid> F0(5):03 00000000 FE(4)` (64B) | Authenticated snapshot request (switches session RX to `enc=1`) |
| `0x0202` | `A2(2):01 <0=EN,1=ZH> FE(4)` | Display language (`0xAD`) |
| `0x0203` | `A2(2):01 <0=30s,1=1m,2=5m,3=30m> FE(4)` or `A3(2):01 <always_on 0/1> FE(4)` | Auto-lock & always-on while active (`0xAB`) |
| `0x0204` | `A2(2):01 <0..100> FE(4)` | Screen brightness % (`0xAA`) |
| `0x0205` | `A2(2):01 <0=Smart,2=Longevity,3=Custom>` [`A7(8):04 <slot><flags><c1_out><c1_in><c2_out><c2_in><a_out>`] `FE(4)` | Charging mode (`0xAF`, `0xB1`); budgets: C1/C2 out 20–140W, in 20–80W, A out 18–22W, Σout≤220W, Σin≤100W |
| `0x0206` | `A3(2):01 <0/1> FE(5):03<ep>` or `A2(3):02 <sec u16le> FE(5):03<ep>` | Pomodoro switch & duration 5–120m (`0xAC`, `0xE2`) |
| `0x0207` | `A2(2):01<en>` / `A3(2):01 00 A4(5):04<style u32le>` / `A3(2):01 01 A8(1+N):04<ascii>` / `A5(2):01<always>` / `A9(2):01<12h>` + `FE(4)` | Clock screensaver switch, standard theme 1–3 (`0..2`), custom display text (1–8 ASCII `[A-Za-z ]`), effective time, 12/24h format (`0xAE`, `0xC0`, `0xE1`) |
| `0x021D` | `A2(5):04 <c1 u16le><c2 u16le> FE(5):03<ep>` | C1/C2 protocol mask (`bit0=UFCS`, `bit1=SCP`, default `0x0003`) |
| `0x0223` | *(RX push every 120 s, 15B)* | Periodic region/heartbeat (`A2="CN"`, `A3=8`) |

## Telemetry encryption depends on session auth

When the 9-byte unauthenticated `0x0200` probe is used without `0x0027`, the
bank pushes plaintext `0x0200`/`0x0300` (`enc=0`). When the official 64-byte
authenticated `0x0200` is used after `0x0027`, **100% of frames (`0x0200`,
`0x0300`, `0x0223`, and all write ACKs) are encrypted (`enc=1`)**. Always branch
decryption on each frame's `0x40` flag.

## Firmware

Decoded against **v0.0.5.1**, re-verified unchanged on **v0.0.5.2**. Every
realtime field survived the update; the two differences were `0xE0` widening
from one byte to four, and the sticky per-port power slots resetting to zero,
which a reboot would explain.

After any future update, re-run `replay --decode` over a stored capture and then
a live `status` before trusting the map again.

## What is identical to the charger

The power bank is the same stack as the A2687 top to bottom, so
`ff09.py` is shared between the two device decoders rather than duplicated:

- same GATT service `8c850001-0302-41c5-b46e-cf057c562025`, write on `…0002`,
  notify on `…0003`;
- same `FF 09 <len16> 03 00 <group> <cmd|flags>` framing with the trailing XOR
  checksum;
- same AES-GCM with the fixed initial key, same 16-byte AAD;
- same ECDH P-256 session-key exchange on command `0x0021`;
- same TLV bodies with a leading type tag (`01` u8, `02` u16, `03` u32, `04`
  struct).

It advertises `0000ff09` exactly like the charger. Manufacturer data is the same
shape too — `02 | MAC(6) | 02 B4 | model | 5 more bytes` — with model byte `0A`
for the A110G and `06` for the A110B against `05` for the charger.

## What is different

**No account ID is needed.** The charger will not start its `0x0300` stream
unless `0x0027` carries the Anker account ID. The bank starts streaming at 1 Hz
after `0x0022` alone; `0x0027` and `0x020A` were never sent in any capture here.

**Telemetry lives in different TLVs.** The charger's per-port structs do not
apply. The bank's layout is below.

## Frames

| command | direction | what it is |
|---|---|---|
| `0x0029` | reply | fixed label (`Charging`), firmware, serial, MAC |
| `0x0200` | reply | settings + status snapshot, sent once on request |
| `0x0300` | pushed | realtime telemetry, ~1 Hz, unprompted |

`0x0300` is a subset of `0x0200`: the realtime block appears in the snapshot
shifted by `+0x0D` (`0x0300 0xA5` is `0x0200 0xB2`, and so on).

## The 26-second session

Without `0x0027` carrying the account ID, the bank streams for **26 seconds** and
then drops the BLE link. With it, the session runs indefinitely — a 99-second
test ran to completion with 100 frames and no drop.

    no 0x0027:   27 frames over 26.1 s, then disconnect
    with 0x0027: 100 frames over 99.0 s, still connected

The timing is identical every time: eleven separate captures here all ran 26 s
give or take a frame, whether the bank was charging, discharging, driving two
ports or thermally limited. It behaves like an unauthenticated grace period.

This was missed for a long time because **every capture taken here was shorter
than 26 seconds**, so both "no account ID needed" and "account ID needed" predict
exactly the same recording. That is the failure mode this repository's own notes
warn about, walked into anyway.

### A new account ID needs the button

An A110B answers `0x0027` with a 40-character ID it has not seen with

    09 A1 02 1E 00

Result code `0x09`, then `A1` as a bare u16: `0x001E` = 30, the seconds to press
its button. What recordings of it showed:

- telemetry streams in the meantime, in plaintext even after the authenticated
  `0x0200`; sessions with an accepted ID are encrypted;
- on the press it sends `0x0027` again by itself, with `00`, and it remembers the
  ID: later sessions get `00` at once;
- sending `0x0027` again gets the same `09` reply. A press 43 s after the first
  request and 7 s after the last was accepted;
- without a press the link was still up after 50 s.

`0x020A` remains charger-only: the bank has never been sent one and streams
without it.

## Telemetry frames are not encrypted

The handshake is encrypted — fixed key, then the ECDH session key, exactly like
the charger. **The telemetry that follows is not.** A `0x0300` frame carries its
TLVs in clear right after the header, with the encrypted flag clear in the
command byte:

    FF09 7300 03 01 11 03 00 | A1 01 31 A2 03 04 3B 55 …
                        └flags=0x03, bit 0x40 not set
                                     └TLVs, no ciphertext

The charger encrypts its telemetry, so an implementation written for it first
tends to grow a `if frame.encrypted` guard and silently drop every power bank
frame. That produces a connection that handshakes fine and then never delivers
anything — which is exactly what happened to the macOS reporter. Branch on the
frame's own flag, never on which device you think you are talking to.

Note that fixtures cannot catch this: they replay decoded payloads and bypass
the frame layer entirely. It needs a test at the raw-frame level.

## `0x0300` field map

Two encodings are in play, and mixing them up is the main trap here:

- **tenths** — u16 little-endian, one decimal place. Volts, amps and watts.
- **decimal pair** — two bytes, `[integer, remainder out of 100]`. Battery
  percentage and time remaining. Read as a u16 these produce large numbers that
  look plausible and are wrong.

The hardware has three ports: **C1 and C2 are bidirectional, A is output only.**

| TLV | meaning | encoding | confidence |
|---|---|---|---|
| `0xA1` | state code, `0x31` in every capture | raw u8 | unknown, constant |
| `0xA2` | **battery percentage** | decimal pair → `31.91 %` | confirmed |
| `0xA3` | **time to full** | `[flag, hours, minutes]` | confirmed |
| `0xA4` | **thermal state**, `1` normal / `2` limited | u8 | confirmed |
| `0xA5` | **total input power** | `[flag, tenths]` | confirmed |
| `0xA6` | **total output power** | `[flag, tenths]` | confirmed |
| `0xA7` | **charging base input** | `[mode, V, A, W]` tenths | confirmed |
| `0xA8` | **port C1**, both directions | 14-byte block, see below | confirmed |
| `0xA9` | **port C2**, both directions | 14-byte block | confirmed |
| `0xAC` | **port A** | 8-byte block | confirmed |
| `0xAF` | **temperature 1** | u8 °C | confirmed via `0xA4` |
| `0xB0` | **temperature 2** | u8 °C | confirmed via `0xA4` |
| `0xB1` | constant 5 | u16 | unknown |
| `0xFE` | timestamp slot, always 0 | u32 | — |

### `0xA4` is the thermal state, and how that was proven

`0xA4` reads `1` both while charging and while discharging, so it is not a
charging flag. It goes to `2` when the bank refuses to charge — a cable can be
attached and live on C2 and it will still sit at 5 V drawing nothing.

That left two readings that fit equally well: "thermally limited", or plainly
"no power is flowing". They were separated by sampling the bank every 45 s with
**nothing plugged into any port** while it cooled:

| sample | temps | `0xA4` |
|---|---|---|
| 1–4 | 46/47 → 45/46 °C | `2` |
| 5–6 | 44/45 °C | `1` |

No power flowed in any of the six samples, so "no power flowing" cannot explain
a field that changed between them. Temperature was the only variable, and the
flip sits between 44 °C and 45 °C on `0xAF`. That also corroborates `0xAF`/`0xB0`
as real temperatures, since an unrelated field tracks their threshold.

**The `0x0029` string is not a state either.** It says `Charging` even
mid-discharge, so it is a fixed product label.

Take the charge/discharge direction from `0xA5`/`0xA6`, the total input and
output power. `0xA4` is thermal, and `0xA7` goes stale — an early version of
this decoder read direction off `0xA7` and reported `charging=False` during a
100 W charge.

`0xA3` only counts down to full. On discharge the firmware sends `0h00m` rather
than switching to a time-to-empty.

Its hours byte read `0` in every early capture, so the `[hours, minutes]` split
was unproven until a pass-through capture — 28.6 W in on C1 while 23.0 W went
out on C2 — reported `9h48m`, which is what ~5.6 W of net input should take.

**Input and output are tracked independently.** In that same capture `0xA5` read
28.6 W and `0xA6` read 23.0 W, each matching its own port exactly.

**`0xA6` is a true sum**, not a mirror of whichever port is busiest. Every
single-port capture leaves those two possibilities indistinguishable, so it took
driving both C ports at once: C1 at 14.9 V x 1.9 A = 28.6 W and C2 at
19.9 V x 4.4 A = 89.1 W, with `0xA6` reading exactly 117.7 W. That capture also
shows the bank negotiating a different PD voltage per port.

### Power can arrive on more than one path at once

`0xA5` is a true sum across every input path, the same way `0xA6` sums the
outputs. Two combinations have been measured:

    dock 35.0 W + C1 32.9 W = 67.9 W total input
    C1  37.3 W + C2 27.9 W = 65.2 W total input

Both USB-C ports report `mode 2` exactly as a single charging port does, so
nothing special marks the multi-source case — it is only visible by counting the
paths that are drawing.

The product spec says "USB-C input 100 W", singular, and every capture in this
repository has a single supply. Both facts made dual input look unsupported, and
neither could have shown otherwise: a recording with one supply cannot
distinguish "sums the paths" from "mirrors the only path". The same shape of
mistake as the account ID, two sections up.

### How the electrical scaling was confirmed

Not by assumption — by watching it move. Early in a charge the input read
`[02, 204, 48, 994]` and later, as the charge tapered, `[02, 204, 34, 700]`:

    20.4 V x 4.8 A = 97.9 W   reported 99.4 W   (current truncated from 4.87)
    20.4 V x 3.4 A = 69.4 W   reported 70.0 W

Both are self-consistent at one decimal place, and 20 V / 5 A / 100 W is exactly
the PD contract this bank charges on.

Battery percentage was confirmed the same way: `31.87 %` rose to `39.10 %` over
4.4 minutes at ~85 W average, which implies a pack of roughly 75 Wh — the right
size for a 20,000 mAh Prime.

### The 14-byte port blocks

    C1 idle      00 0000 0000 E803 FF 00 FFFFFFFF 00
    C1 under load 01 C700 2D00 8403 02 07 FFFFFFFF 00
                  └mode └V── └A── └W── └link┘ └identity┘

Bytes 0..6 are the same `[mode, V, A, W]` shape as the input channel.

**How `0xA8` was bound to C1:** a 90 W laptop was put on C1 while the capture
ran. Only this block moved, and it read `[mode 1, 19.9 V, 4.5 A, 90.0 W]` —
19.9 x 4.5 = 89.6, self-consistent. `0xA6` (total output) carried the identical
number in the same frame and tracked it byte-for-byte for the whole capture, so
the port block and the total confirm each other.

**How `0xA9` was bound to C2:** the charge cable was moved to C2 while the bank
was too hot to accept it. Only this block changed, to `5.0 V` at zero amps —
a cable sitting at USB default voltage with no PD contract negotiated.

**How `0xAC` was bound to the A port:** it was all zeros in every capture until
trickle-charge mode was switched on for the A port, then read `5.0 V` at zero
amps — the rail up, waiting for a low-draw device. Its block is 8 bytes rather
than 14 because USB-A negotiates nothing, so there is no attach or identity tail;
use the voltage, not an attach flag, to tell that port is live.

**Both C ports carry both directions in one block**, separated by the mode byte:
`1` output, `2` input, `0` idle. Each was seen both ways — C1 under a 90 W laptop
load and then taking a 69.6 W charge, C2 idle at 5 V and then taking 100 W.

### `0xA7` is the charging base

It has a port block's `[mode, V, A, W]` shape but no attach or identity tail —
the dock contacts negotiate nothing, so there is nothing to report there.

It was found by contradiction rather than by looking for it. In the earliest
captures it carried a live charge tapering 99.4 W → 70 W **while both C-port
blocks reported nothing attached**, which meant the power was arriving through
something that was not a USB-C port. Every charge since — through C1, through
C2 — has been reported by that port's own block instead, with `0xA7` frozen at
its last live values. The owner then confirmed the bank had been sitting on its
charging base for those first captures.

**It goes stale rather than resetting**, so read it only when its mode byte is
non-zero. This is the same trap as the sticky power slot, one level up.

The remaining bytes:

- **`[5:7]` is sticky.** It is the live power while `mode != 0`, but an idle port
  keeps whatever it last carried instead of resetting: C1 still read `91.3 W`
  minutes after the laptop came off, matching its final live reading exactly.
  Never read this slot without checking the mode byte first.
- **`[7]` is cable e-Marker capability** — `0x02` = `EPR-240W MAX` (matching the
  app's `端口信息` page), `0xFF` when empty, idle, or sinking (`mode == 2`,
  because a USB-PD Sink is not VCONN source and cannot query the cable e-Marker).
  Earlier notes misread this as a generic "source role" flag because all source
  tests used 240 W EPR cables.
- **`[8]` is the negotiated charging protocol code** — `0x00` empty/none,
  `0x07` = `PD` (matching `端口信息`). Treat `b[8] != 0` as attached so non-PD
  protocols are not missed.
- **`[9:13]`** stayed `FF FF FF FF` even with a laptop attached and drawing 90 W.
  It is the same slot the charger uses for VID/PID, so this firmware appears
  simply not to report what is plugged in — unlike the A2687.

## Method, for extending this

`watch` prints only fields that changed, which is the entire technique: make one
thing happen in the physical world, see which bytes move. Put a load on C1 and
`0xA8` stops being all zeros. Pull the input and `0xA5` drops. Anything that
never moves across a session is configuration, not telemetry.

`decode.py` deliberately prints *every* plausible reading of each field — u8,
u16 both endians, decimal pair, scaled by 10/100/1000, ASCII — so the correct
one can be recognized rather than guessed.

Four claims have died this way already, and each had looked solid: `0xA4` as a
charging flag, then `0xA4` as a constant, the `0x0029` string as a live state,
and the port block's power slot as a negotiated PD contract. Each fell to a
capture taken in a condition the earlier ones had never covered — the opposite
power direction, an idle port, a hot bank. Anything above that has only ever
been seen in one condition deserves the same suspicion; the confidence column
records what was tested, not how convincing the number looked.

The `0xA4` case is the template worth copying. Two readings fit every capture
taken, so the next capture was chosen specifically to make them disagree — hold
one candidate cause fixed (no power flowing, in every sample) and vary the other
(temperature). A capture that both hypotheses predict equally is wasted.

## Safety

Read and write controls are verified against hardware (`0x0202`–`0x0207`,
`0x021D`); the `status`/`watch` commands remain read-only.

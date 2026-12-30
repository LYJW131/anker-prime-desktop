# Anker Prime 160W charger — A2687

Field map for the charger's telemetry. This decoder predates the power bank work
and began as a Python port of `AnkerPrimeWebBle_A2687.js` from
[Hyper-Beast/Anker_Prime_160W_WebBLE](https://github.com/Hyper-Beast/Anker_Prime_160W_WebBLE),
which is the origin of the framing, crypto constants and cable tables used here
— see [Prior work](../README.md#prior-work). It is included in this repository
because the two devices share their entire transport, and because having both in
one place is what made the shared layer obvious.

Everything below that is marked as observed was re-verified against hardware;
where this decoder now disagrees with its upstream, the disagreement is called
out with the capture that caused it.

| | |
|---|---|
| advertised name | `ASHDJW…` (stable prefix, unlike the power bank) |
| service | `0000ff09`, same as the whole Prime line |
| serial | `ASHDJW7CF49200487` |
| MAC | `7C:E9:13:77:C3:64` |
| firmware observed | `v0.0.5.1`, `v0.0.5.2` (MCU) / `v1.6.1.0` (ESP32 via `0x0030`) |

## What differs from the power bank

**It needs an Anker account ID.** Without `0x0027` carrying a 40-character
account ID, the pushed `0x0300` stream never starts, and `0x020A` cannot be built
at all. Pass `--user-id` or set `$ANKER_USER_ID`.

That ID is not just authentication. A controlled A/B test — same device, same
handshake, only the ID changed — showed the current account's ID preserved the
selected lock-screen image while an older captured ID made it stop displaying.
The charger ties personalized screen state to that identity.

**Never ship a captured ID as a constant.** Supply it at runtime, and use the
account that actually owns the charger — see below.

### Getting the account ID

It is a 40-character lowercase hex string, and it is **not** the charger serial,
the BLE address, a phone identifier, or an auth token. Nothing on the device or
in the BLE traffic contains it — it belongs to the Anker account.

The way it was obtained here, which needed no decryption at all:

1. Install **ProxyPin** on the phone (an on-device HTTPS capture app; iOS and
   Android both work) and trust its certificate.
2. Open the Anker app and go to the charger's **screensaver / display settings**,
   so it fetches the screensaver endpoints.
3. Export the session as HAR.
4. Find any request to Anker's API and read the plain **`uid` request header**.
   That is the ID.

The request *bodies* are encrypted; they were never needed. The ID travels in
clear in a header.

**It is not only authentication.** A controlled A/B test — same charger, same
handshake, same polling, only the ID changed — found that the account's own ID
preserved the selected lock-screen image, while an older ID captured from a
different session made the image stop displaying. The charger ties personalized
screen state to this identity, so borrowing someone else's ID does not just fail
to authenticate: it changes what the device shows.

Store it somewhere real. On this machine the macOS app keeps it in the Keychain
under `anker-user-id`, and this tooling reads `$ANKER_USER_ID` at runtime. It is
deliberately absent from this repository, including from the captures — see
`captures/README.md`.

The pictures themselves are not on BLE. Listing, naming and downloading them is
documented in [screensaver.md](screensaver.md). The charger reports the cloud
picture id in `0xE1` (10-byte struct: flag word + id u16le + six zero bytes)
and screen brightness 0–100 in snapshot TLV `0xA9`. `0x0204` with the official
single-value envelope (`A1 21` + typed-u8 `A2` + `FE` timestamp) does change
`0xA9`. The official select write is `0x021F` (group `0x0F`, 47-byte
plaintext): type 3 + cloud `id` + `hash_code` + `SmallChargingUrl`, built by
`screensaver_select_tlv`. `0x0027` `A3` (the official “password” field) is
optional — settings writes apply with `A2` = account id alone.

### Other differences

**No temperature.** The power bank reports two, the charger reports none — see
below.

**Different scales.** The charger reports millivolts, milliamps and centiwatts.
The power bank uses tenths for all three. Same struct shape, different divisors —
one of the easier ways to produce a confidently wrong reading.

## Realtime frames

Per-port telemetry arrives as type-`0x04` structs of
`[mode, mV u16le, mA u16le, cW u16le]`. On `v0.0.5.2` / `v1.6.1.0`, `0x0300` is
196 bytes (adding `0xE2` = `01 00` before `0xFE` relative to `v0.0.5.1`'s 192
bytes) and echoes every writable setting except `0x021D` protocol masks:

| TLV | meaning | echoes write |
|---|---|---|
| `0xA2` | ESP32 firmware integer (`1606` → `1610` for `v1.6.1.0`) | — |
| `0xA5` / `0xA6` / `0xA7` | port C1 / C2 / C3 telemetry struct `[mode, mV, mA, cW]` | — |
| `0xA8` | auto-lock timeout (`0`=30s, `1`=1m, `2`=5m, `3`=30m, `4`=12h) | `0x0203` |
| `0xA9` | screen brightness `0..100` | `0x0204` |
| `0xAA` | charging mode (`0`=AI 2.0, `1`=Standard, `2`=Custom) | `0x0206` |
| `0xAB` | custom mode block `[active, auto_exit, c1_w, c2_w, c3_w, 00, 3b, 3b]` (watt caps sticky) | `0x0206` |
| `0xAC` / `0xAD` / `0xAE` | port C1 / C2 / C3 12-byte control + countdown + cable struct (see below) | `0x0207`, `0x0209` |
| `0xAF` | screen orientation (`0`=Up, `1`=Left, `2`=Down, `3`=Right) | `0x020B` |
| `0xB0` | display language (`0`=EN, `1`=ZH, `2`=JA, `3`=DE; ~4.3 s reload latency) | `0x0202` |
| `0xB1` | Standard-mode fixed allocation (`0`=C1 priority, `1`=Dual laptop) | `0x0205` |
| `0xB2` | auto-rotate (`0`=OFF, `1`=ON) | `0x020D` |
| `0xB3` | stored custom profile slot ID (`0xFF` when none) | `0x0206`, `0x020E` |
| `0xB4` | per-port attached-device identity, 3 × (VID u16le, PID u16le) | — |
| `0xB5` | per-port brand/model codes, 3 × 4 bytes | — |
| `0xE1` | screensaver `[flags u16le, cover_id u16le, 6B zero]`; `flags & 0x0080` = display ON/OFF | `0x021F` |
| `0xE2` | new in `v1.6.1.0` (`01 00`, static across captures) | — |

Total output power is summed from the ports rather than read from a field.

### Port control, countdown and cable struct (`0xAC` / `0xAD` / `0xAE`)

The 12-byte payload after the `0x04` type tag is:

```
[0]    power_switch      0 = port OFF, 1 = port ON (0x0207)
[1]    countdown_active  0 = OFF, 1 = running (0x0209)
[2:6]  countdown_total   u32le seconds (default 300; sticky after cancel)
[6:10] countdown_remain  u32le seconds (freezes after cancel; gate on [1] != 0)
[10]   cable_capability  00=60W, 01=100W, 02=240W, 03=none
[11]   fast_protocol     00=none, 01=Apple PD, 02=Samsung FC, 03=Samsung SFC
```

### Cable and charging-protocol codes

The cable descriptor's last two bytes are a capability byte and a fast-charge
protocol byte:

| capability | meaning |
|---|---|
| `00` | 3A-60W MAX |
| `01` | 5A-100W MAX |
| `02` | EPR-240W MAX |

| protocol | meaning |
|---|---|
| `01` | Apple PD Fast Charging |
| `02` | Samsung Fast Charging |
| `03` | Samsung Super Fast Charging |

### Attached-device identity

`0xB4` is **inferred from captured traffic**, not from any recovered app table.
On the capture that established it, C2 held an Apple device and decoded to VID
`0x05AC` while an empty C1 read the `0xFFFA`/`0xFFFB` sentinel.

It has since survived a device swap, which is the first real test it has had:
between `charger-02` and `charger-03` the C1 slot went from `AC05 1973` to
`1A29 0B11` — Apple/MacBook Pro to Anker VID `0x291A`, PID `0x110B`, which is
the 20K Prime power bank. The cable descriptor moved from `0201` to `0200` in
the same frame, dropping the Apple fast-charge flag. Two independent fields
agreeing on a swap neither was told about.

`DEVICE_MODEL_NAMES` in `charger.py` only contains (VID, PID) pairs that have
actually been observed on real hardware alongside what the official app printed.
An unknown PID falls back to the vendor name plus the raw value — never a guess.

`0xB5` carries newer brand/model codes. The brand table is known; the matching
85-entry model table was not recovered, so a model code can be reported
numerically but not named.

**Worth contrasting with the power bank**, whose equivalent identity slot stayed
all-`0xFF` even with a 90 W laptop attached and drawing. That firmware appears
not to report attached-device identity at all.

## Temperature, offline telemetry log (`0x021E`) and `0xAB`

**`0x0300` / `0x0200` do not report a numeric temperature.** `0xAB` once looked
like temperature (`[…, 55, 105, 0, 59, 59]`), but activating custom mode `T1`
(`65W / 65W / 30W`) on `v1.6.1.0` moved `0xAB` verbatim to
`04 01 00 41 41 1E 00 3B 3B`, proving `0xAB` is the custom-mode watt-cap block
(`[active, auto_exit, c1_w, c2_w, c3_w, 00, 3b, 3b]`, sticky after leaving or
deleting custom mode).

However, **the charger does push an internal board temperature inside `0x021E`**,
a Protobuf-encoded 2-second-interval historical telemetry ring buffer that
starts streaming ~2 minutes into a session (when ciphertext+tag exceeds ~286 B,
the firmware sets `cmd_hi` bit 7 `0x80` and splits it across frames with a
1-byte `(part<<4)|total` header such as `0x12`/`0x22`). Each `A2..AB` sample
carries `f1` (`fixed32` timestamp) and `f3` (ports `p1..p3` packed as 40-bit
varints `(mV << 24) | (mA << 8) | temp_c_u8`, cooling `56 → 51 °C` after load
removal).

Qualitative over-temperature protection still arrives as an error condition on
`0x0301`.

## Control commands (`grp=0x0F` → `grp=0x11` ACK `00 A1 01 31`)

All commands below were captured and verified end-to-end on `v1.6.1.0`
(`v0.0.5.2` MCU) via same-session iOS PacketLogger traces:

| command | body (`A1 01 21 …` unless noted) | notes |
|---|---|---|
| `0x0030` | `A1(4):<ep> A2(40):<uid>` (no `A1=21`) | Dual-MCU firmware query: returns `A1="v0.0.5.2"` (MCU), `A2="v1.6.1.0"` (ESP32), `A3="A2687"`, `A4="A2687_mcu"`, `A5="A2687_esp32"` |
| `0x0202` | `A2(2):01 <0=EN,1=ZH,2=JA,3=DE> FE(4)` | Display language (`0xB0`, ~4.3 s reload) |
| `0x0203` | `A2(2):01 <0=30s..4=12h> FE(4)` | Auto-lock timeout (`0xA8`) |
| `0x0204` | `A2(2):01 <0..100> FE(4)` | Screen brightness % (`0xA9`) |
| `0x0205` | `A2(2):01 <0=C1 prio,1=dual laptop> FE(4)` | Standard-mode fixed allocation (`0xB1`) |
| `0x0206` | `A2(2):01 <0=AI2,1=Std,2=Custom> [A3(6):04 <id><autoExit><c1><c2><c3>] FE(4)` | Charging mode (`0xAA`, `0xAB`, `0xB3`). Custom activation may emit an intermediate `0x04` ACK before `0x00` (~120 ms later) |
| `0x0207` | `A2(2):01 <port 0..2> A3(2):01 <0/1> FE(4)` | Per-port output power switch (`0xAC/AD/AE[0]`) |
| `0x0209` | `A2(2):01 <port 0..2> A3(5):04 <sec u32le> FE(4)` | Per-port auto-off countdown (`0` cancels; `0xAC/AD/AE[1..9]`) |
| `0x020B` | `A2(2):01 <0=Up,1=Left,2=Down,3=Right> FE(4)` | Screen orientation (`0xAF`) |
| `0x020C` | `A2(2):01 <0=start,1=next> FE(4)` | 6-hour port history pagination (8×140B pages, 73 samples, 12B/slot = 3×`(mV, mA)`, `0xFFFF` sentinel; truncate final page to `A3` count) |
| `0x020D` | `A2(2):01 <0/1> FE(4)` | Auto-rotate / gyroscope switch (`0xB2`) |
| `0x020E` | `A2(2):01 <profile_id> FE(4)` | Delete stored custom profile (resets `0xB3` to `0xFF`) |
| `0x021D` | `A2(7):04 <c1 u16le><c2 u16le><c3 u16le>` (**no `FE`**) | Per-port fast-charge protocol mask (not echoed in `0x0300`): `bit0=UFCS`, `bit1=SCP`, `bit2=PD 12V`, `bit3=5-11V PPS`, `bit4=5-16V PPS`, `bit5=4.5-21V PPS` (default `0x003B`) |
| `0x021F` | `A2(2):01 <0/1> FE(5):03 <ep>` (14B) | Screensaver display ON/OFF (`0xE1` bit 7 `0x0080`); 47B form selects custom cover |

**Lab "Device Identification" toggle (`充电设备识别`):** Three controlled ON/OFF
toggles on `v1.6.1.0` emitted zero BLE writes and moved zero `0x0300` TLVs;
`0xB4` always reports USB VID/PID unconditionally, so that toggle is purely an
app/cloud-side UI filter.

### The 0x03xx push commands

From the upstream notes. Only `0x0300` has been observed here, which is expected
— the rest are event-driven:

| command | content |
|---|---|
| `0x0300` | device info / charge status — the 1 Hz stream |
| `0x0301` | **device error code** — where the over-temperature state lives |
| `0x0302` | screen brightness or port status |
| `0x0303` | charge mode / current report |
| `0x0304` | screen-off time / error report |
| `0x0305` | clock screensaver / LED brightness |

To catch the thermal state you would have to make the charger actually overheat,
then watch for `0x0301`. Nothing here has provoked one.

## Snapshot frames

`0x0200` (and `0x0A00`, `0x0040`, `0x0405`) carry identifiers and settings
alongside the port data described in the next section:

| TLV | meaning |
|---|---|
| `0xA1` | state code |
| `0xA2` | serial or identifier |
| `0xA4` | product code |
| `0xD0` / `0xD1` | port configuration |
| `0xFD` | firmware tag |

Anything unrecognized is kept as raw hex under `field_0xNN` rather than dropped.

## The snapshot carries live port data

The service this decoder came from deliberately skipped port structs in
`0x0200`, treating it as settings only. A capture taken with no account ID
disagreed — and that case matters, because without an ID the snapshot is the
*only* frame the charger sends.

`0xA5` decoded to 20.08 V x 4.444 A = 89.2 W against a reported 89.15 W, while
`0xB4` named an Apple laptop on that same port and `0xAC` reported an EPR-240W
cable doing Apple PD fast charging. Three independent TLVs agreeing is enough to
trust the struct, so `parse_snapshot` now runs the realtime decoder too.

Whether the original exclusion was protecting against a different firmware, or a
different command in `SNAPSHOT_COMMANDS`, is unknown. Only `0x0200` has been
observed here; `0x0A00`, `0x0040` and `0x0405` have not.

## Status

Verified against hardware end to end: handshake, identity, the `0x0200` snapshot,
and — with an account ID supplied — the `0x020A` reply and the pushed `0x0300`
stream at 1 Hz. See `captures/charger-01.jsonl` (no ID, snapshot only) and
`captures/charger-02.jsonl` (with ID, 35 stream frames).

`0x0027` is what unlocks the stream: the same session without it produced no
`0x0300` frame at all.

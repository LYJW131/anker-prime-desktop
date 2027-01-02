"""Anker Prime Power Bank (20K, 220W) — models A110G and A110B — telemetry decoding.

Every field here was pinned down by making the hardware change state and
watching which bytes moved; `docs/powerbank.md` records what was tested for
each. Firmware v0.0.5.1, re-verified on v0.0.5.2. The evidence is from an A110G;
an A110B decoded with the same map, charging on C1 and discharging on C1, C2 and A.

Two encodings are in play and mixing them up is the main trap:

* **tenths** — u16 little-endian, one decimal place. Volts, amps, watts.
* **decimal pair** — `[integer, remainder out of 100]`. Battery percentage and
  time remaining. Read as a u16 these give large plausible-looking wrong numbers.
"""

from __future__ import annotations

import struct
from dataclasses import dataclass
from typing import Optional

from . import ff09
from .device import DeviceProfile, DeviceState, PortReading, decimal_pair, tenths

# --- Control commands (verified on v1.7.0.7 / v0.0.5.2) --------------------

CMD_SET_LANGUAGE = 0x0202
CMD_SET_AUTO_LOCK = 0x0203
CMD_SET_BRIGHTNESS = 0x0204
CMD_SET_CHARGING_MODE = 0x0205
CMD_SET_POMODORO = 0x0206
CMD_SET_CLOCK = 0x0207
CMD_SET_PROTOCOL_MASK = 0x021D
CMD_HEARTBEAT = 0x0223

LANGUAGE_EN = 0
LANGUAGE_ZH = 1

AUTO_LOCK_30S = 0
AUTO_LOCK_1M = 1
AUTO_LOCK_5M = 2
AUTO_LOCK_30M = 3

MODE_SMART = 0
MODE_LONGEVITY = 2
MODE_CUSTOM = 3

CLOCK_STYLE_THEME_1 = 0
CLOCK_STYLE_THEME_2 = 1
CLOCK_STYLE_THEME_3 = 2

PROTO_UFCS = 0x0001
PROTO_SCP = 0x0002
PROTO_DEFAULT_MASK = 0x0003

# Cable e-Marker capability (port block byte 7) and protocol code (byte 8),
# verified against the official app's 端口信息 page ("EPR-240W" / "PD") and
# C2 PD renegotiation.
CABLE_CAPABILITY_LABELS = {
    0x00: "3A-60W MAX",
    0x01: "5A-100W MAX",
    0x02: "EPR-240W MAX",
}
PROTOCOL_LABELS = {
    0x07: "PD",
}

# --- 0x0300 realtime stream ------------------------------------------------

TLV_STATE = 0xA1  # constant 0x31 through charge and discharge alike; unknown
TLV_BATTERY = 0xA2  # [percent, hundredths]
# [flag, hours, minutes], time to *full*; 0h00m on discharge. The hours byte was
# only ever 0 until a capture that charged at 28.6 W while outputting 23.0 W and
# reported 9h48m, which is what ~5.6 W of net input should take.
TLV_TIME_LEFT = 0xA3
# u8 thermal state: 1 normal, 2 thermally limited. Proven by sampling a bank with
# nothing plugged into it at all as it cooled — no power flowed in any sample, so
# "power is flowing" is ruled out, and it still flipped 2 -> 1 as 0xAF crossed
# from 45 C to 44 C. While it reads 2 the bank refuses to charge even with a
# cable attached and live.
TLV_THERMAL_STATE = 0xA4
TLV_INPUT_TOTAL = 0xA5  # [flag, watts x10]
# [flag, watts x10]. A true sum, not a mirror of the busiest port: with C1 at
# 28.6 W and C2 at 89.1 W simultaneously this read exactly 117.7 W.
TLV_OUTPUT_TOTAL = 0xA6
# The charging base. Same [mode, V, A, W] shape as a port block but no attach or
# identity tail, because dock contacts negotiate nothing. Found by contradiction:
# it carried a live 99.4 W -> 70 W charge while both C-port blocks read "nothing
# attached", so the power was arriving through something that was not a USB-C
# port. The owner confirmed the bank was on its base for those captures.
TLV_DOCK = 0xA7

# C1 and C2 are bidirectional and carry both directions in one block, separated
# by the mode byte. Confirmed on C1 both ways (a 90 W laptop load, then a 69.6 W
# charge) and on C2 both ways (an idle 5 V cable, then a 100 W charge).
TLV_PORT_C1 = 0xA8
TLV_PORT_C2 = 0xA9
# The A port. All zeros in every capture until trickle-charge mode was switched
# on for it, then 5.0 V at zero amps — rail up, waiting for a low-draw device.
# Eight bytes rather than fourteen because USB-A negotiates nothing.
TLV_PORT_A = 0xAC
# Corroborated by 0xA4: the thermal state flipped exactly as these crossed 45 C.
TLV_TEMP_1 = 0xAF
TLV_TEMP_2 = 0xB0

# The realtime block also appears inside the 0x0200 snapshot, shifted by +0x0D
# (0x0300 0xA5 is 0x0200 0xB2). Shifting it back lets one decoder serve both.
SNAPSHOT_SHIFT = 0x0D
SNAPSHOT_STATE = 0xA1
SNAPSHOT_FAULT_MASK = 0xA4
SNAPSHOT_BATTERY = 0xA6
SNAPSHOT_TIME_LEFT = 0xA7
# Settings that appear only in the snapshot. The Pomodoro timer is plain
# seconds: it read 1500 on the 25-minute default and 1200 the moment 20 minutes
# was set in the app. 0xE2 repeats it behind an enable flag.
SNAPSHOT_POMODORO_SECONDS = 0xAC
SNAPSHOT_POMODORO_ENABLE = 0xE2
# Battery health, as a whole percent. Confirmed by elimination: it and 0xAA both
# read 100 in every capture, and setting the app's screen brightness to 30 moved
# 0xAA to 30 while this one held. One observation of "both are 100" could never
# have separated them — the two hypotheses predicted the same recording.
SNAPSHOT_BATTERY_HEALTH = 0xA9
# Screen brightness, 0-100, matching the app's slider.
SNAPSHOT_SCREEN_BRIGHTNESS = 0xAA
# Packed screen timeout & always-on: bit 7 = always-on while active, bits [6:0] = timeout idx 0..3.
SNAPSHOT_AUTO_LOCK_PACKED = 0xAB
SNAPSHOT_LANGUAGE = 0xAD
SNAPSHOT_CLOCK_STATE = 0xAE
SNAPSHOT_CHARGING_MODE = 0xAF
SNAPSHOT_CUSTOM_MODE_SLOT = 0xB1
SNAPSHOT_CUSTOM_TEXT = 0xC0
SNAPSHOT_CLOCK_MIRROR = 0xE1

DIRECTION = {1: "out", 2: "in"}

REALTIME_COMMANDS = frozenset({0x0300})
SNAPSHOT_COMMANDS = frozenset({0x0200})


@dataclass
class PowerBankState(DeviceState):
    state_code: Optional[int] = None
    thermal_state: Optional[int] = None

    battery_percent: Optional[float] = None
    charging: Optional[bool] = None
    time_left_hours: Optional[int] = None
    time_left_minutes: Optional[int] = None

    input_power_w: Optional[float] = None
    output_power_w: Optional[float] = None
    dock: Optional[PortReading] = None

    temperature_1_c: Optional[int] = None
    temperature_2_c: Optional[int] = None

    pomodoro_seconds: Optional[int] = None
    pomodoro_enabled: Optional[bool] = None
    # Snapshot-only settings. They arrive on 0x0200, not 0x0300.
    fault_mask: Optional[int] = None
    battery_health_percent: Optional[int] = None
    screen_brightness: Optional[int] = None
    auto_lock_index: Optional[int] = None
    always_on_active: Optional[bool] = None
    language: Optional[int] = None
    charging_mode: Optional[int] = None
    custom_mode_slot: Optional[int] = None
    clock_enabled: Optional[bool] = None
    clock_always: Optional[bool] = None
    clock_format_12h: Optional[bool] = None
    clock_custom: Optional[bool] = None
    clock_style: Optional[int] = None
    clock_custom_text: Optional[str] = None

    def to_dict(self) -> dict:
        data = super().to_dict()
        data.update(
            {
                "state_code": self.state_code,
                "thermal_state": self.thermal_state,
                "thermal_limited": self.thermal_limited,
                "fault_mask": self.fault_mask,
                "battery_percent": self.battery_percent,
                "charging": self.charging,
                "time_left_hours": self.time_left_hours,
                "time_left_minutes": self.time_left_minutes,
                "input_power_w": self.input_power_w,
                "output_power_w": self.output_power_w,
                "dock": self.dock.to_dict() if self.dock else None,
                "temperature_1_c": self.temperature_1_c,
                "temperature_2_c": self.temperature_2_c,
                "pomodoro_seconds": self.pomodoro_seconds,
                "pomodoro_enabled": self.pomodoro_enabled,
                "battery_health_percent": self.battery_health_percent,
                "screen_brightness": self.screen_brightness,
                "auto_lock_index": self.auto_lock_index,
                "always_on_active": self.always_on_active,
                "language": self.language,
                "charging_mode": self.charging_mode,
                "custom_mode_slot": self.custom_mode_slot,
                "clock_enabled": self.clock_enabled,
                "clock_always": self.clock_always,
                "clock_format_12h": self.clock_format_12h,
                "clock_custom": self.clock_custom,
                "clock_style": self.clock_style,
                "clock_custom_text": self.clock_custom_text,
            }
        )
        return data

    @property
    def thermal_limited(self) -> bool:
        """True while the bank refuses to charge because it is too hot."""
        return self.thermal_state == 2

    @property
    def time_left_text(self) -> Optional[str]:
        if self.time_left_hours is None:
            return None
        return f"{self.time_left_hours}h{self.time_left_minutes:02d}m"


def set_language_tlv(lang: int) -> list[tuple[int, bytes]]:
    """0x0202: 0=English, 1=简体中文 (echoes in 0x0200 0xAD)."""
    if lang not in (LANGUAGE_EN, LANGUAGE_ZH):
        raise ValueError(f"language {lang} must be 0 or 1")
    return [(0xA1, b"\x21"), (0xA2, bytes([0x01, lang])), (0xFE, ff09.epoch_bytes())]


def set_auto_lock_tlv(idx: int) -> list[tuple[int, bytes]]:
    """0x0203 A2: 0=30s, 1=1m, 2=5m, 3=30m (echoes in 0x0200 0xAB[6:0])."""
    if not 0 <= idx <= 3:
        raise ValueError(f"auto-lock index {idx} out of range 0..3")
    return [(0xA1, b"\x21"), (0xA2, bytes([0x01, idx])), (0xFE, ff09.epoch_bytes())]


def set_always_on_active_tlv(enabled: bool) -> list[tuple[int, bytes]]:
    """0x0203 A3: keep screen on while active (echoes in 0x0200 0xAB bit 7)."""
    return [
        (0xA1, b"\x21"),
        (0xA3, bytes([0x01, int(enabled)])),
        (0xFE, ff09.epoch_bytes()),
    ]


def set_brightness_tlv(percent: int) -> list[tuple[int, bytes]]:
    """0x0204: screen brightness 0..100 (echoes in 0x0200 0xAA)."""
    if not 0 <= percent <= 100:
        raise ValueError(f"brightness {percent} out of range 0..100")
    return [(0xA1, b"\x21"), (0xA2, bytes([0x01, percent])), (0xFE, ff09.epoch_bytes())]


def set_charging_mode_tlv(
    mode: int,
    *,
    profile_id: int = 1,
    flags: int = 0,
    c1_out: int = 100,
    c1_in: int = 60,
    c2_out: int = 100,
    c2_in: int = 40,
    a_out: int = 20,
) -> list[tuple[int, bytes]]:
    """0x0205: 0=Smart dynamic, 2=Longevity, 3=Custom (echoes 0x0200 0xAF/0xB1)."""
    if mode not in (MODE_SMART, MODE_LONGEVITY, MODE_CUSTOM):
        raise ValueError(f"charging mode {mode} must be 0, 2, or 3")
    tlvs: list[tuple[int, bytes]] = [(0xA1, b"\x21"), (0xA2, bytes([0x01, mode]))]
    if mode == MODE_CUSTOM:
        if not 1 <= profile_id <= 254:
            raise ValueError(f"profile_id {profile_id} out of range 1..254")
        for name, val in (("c1_out", c1_out), ("c2_out", c2_out)):
            if not 20 <= val <= 140:
                raise ValueError(f"{name}={val} must be in 20..140")
        for name, val in (("c1_in", c1_in), ("c2_in", c2_in)):
            if not 20 <= val <= 80:
                raise ValueError(f"{name}={val} must be in 20..80")
        if not 18 <= a_out <= 22:
            raise ValueError(f"a_out={a_out} must be in 18..22")
        if c1_out + c2_out + a_out > 220:
            raise ValueError("total custom output exceeds 220W")
        if c1_in + c2_in > 100:
            raise ValueError("total custom input exceeds 100W")
        tlvs.append((0xA7, bytes([0x04, profile_id, flags & 0xFF, c1_out, c1_in, c2_out, c2_in, a_out])))
    tlvs.append((0xFE, ff09.epoch_bytes()))
    return tlvs


def set_pomodoro_switch_tlv(enabled: bool) -> list[tuple[int, bytes]]:
    """0x0206 A3 (14B, typed 5B FE): toggle Pomodoro shake-to-start."""
    return [
        (0xA1, b"\x21"),
        (0xA3, bytes([0x01, int(enabled)])),
        (0xFE, b"\x03" + ff09.epoch_bytes()),
    ]


def set_pomodoro_duration_tlv(seconds: int) -> list[tuple[int, bytes]]:
    """0x0206 A2 (15B, typed 5B FE): Pomodoro duration in seconds (300..7200)."""
    if not 60 <= seconds <= 7200:
        raise ValueError(f"pomodoro seconds {seconds} out of range 60..7200")
    return [
        (0xA1, b"\x21"),
        (0xA2, b"\x02" + struct.pack("<H", seconds)),
        (0xFE, b"\x03" + ff09.epoch_bytes()),
    ]


def set_clock_switch_tlv(enabled: bool) -> list[tuple[int, bytes]]:
    """0x0207 A2: clock screensaver ON/OFF (echoes 0xAE/0xE1 bit 7)."""
    return [
        (0xA1, b"\x21"),
        (0xA2, bytes([0x01, int(enabled)])),
        (0xFE, ff09.epoch_bytes()),
    ]


def set_clock_style_tlv(style_idx: int, category: int = 0) -> list[tuple[int, bytes]]:
    """0x0207 A3+A4: standard clock theme (0=Theme 1, 1=Theme 2, 2=Theme 3)."""
    if not 0 <= style_idx <= 2 and category == 0:
        raise ValueError(f"standard clock style {style_idx} out of range 0..2")
    return [
        (0xA1, b"\x21"),
        (0xA3, bytes([0x01, category & 0xFF])),
        (0xA4, b"\x04" + struct.pack("<I", style_idx & 0xFFFFFFFF)),
        (0xFE, ff09.epoch_bytes()),
    ]


def set_clock_custom_text_tlv(text: str) -> list[tuple[int, bytes]]:
    """0x0207 A3=1 + A8: switch to Custom Display and set 1..8 ASCII [A-Za-z ] text."""
    if not 1 <= len(text) <= 8:
        raise ValueError(f"custom display text length {len(text)} out of range 1..8")
    if any(not (("A" <= ch <= "Z") or ("a" <= ch <= "z") or ch == " ") for ch in text):
        raise ValueError("custom display text accepts ASCII letters and spaces only")
    raw = text.encode("ascii")
    return [
        (0xA1, b"\x21"),
        (0xA3, b"\x01\x01"),
        (0xA8, b"\x04" + raw),
        (0xFE, ff09.epoch_bytes()),
    ]


def set_clock_effective_tlv(always: bool) -> list[tuple[int, bytes]]:
    """0x0207 A5: effective time (False=self-charging only, True=always)."""
    return [
        (0xA1, b"\x21"),
        (0xA5, bytes([0x01, int(always)])),
        (0xFE, ff09.epoch_bytes()),
    ]


def set_clock_format_tlv(use_12h: bool) -> list[tuple[int, bytes]]:
    """0x0207 A9: clock format (False=24h, True=12h)."""
    return [
        (0xA1, b"\x21"),
        (0xA9, bytes([0x01, int(use_12h)])),
        (0xFE, ff09.epoch_bytes()),
    ]


def set_protocol_mask_tlv(c1: int, c2: int) -> list[tuple[int, bytes]]:
    """0x021D (17B, typed 5B FE): C1/C2 protocol mask (bit0=UFCS, bit1=SCP)."""
    return [
        (0xA1, b"\x21"),
        (0xA2, b"\x04" + struct.pack("<HH", c1 & 0xFFFF, c2 & 0xFFFF)),
        (0xFE, b"\x03" + ff09.epoch_bytes()),
    ]


def _port(name: str, body: bytes) -> PortReading:
    """Decode a port block: [mode, V, A, W] then, on the C ports, a tail."""
    reading = PortReading(name=name, raw=body.hex().upper())
    if len(body) < 7:
        return reading
    reading.mode = body[0]
    reading.direction = DIRECTION.get(body[0])
    reading.voltage_v = tenths(body, 1)
    reading.current_a = tenths(body, 3)
    # Sticky: an idle port keeps the last power it carried rather than resetting,
    # so this means nothing unless the mode byte is non-zero. (It does reset on
    # reboot — a firmware update cleared every port's value.)
    reading.power_w = tenths(body, 5)
    if len(body) >= 9:
        # [7] is cable e-Marker capability (0x02=EPR-240W, 0xFF=none or sink).
        # [8] is charging protocol code (0x07=PD, 0x00=none).
        reading.cable = CABLE_CAPABILITY_LABELS.get(body[7])
        proto = body[8]
        reading.attached = proto != 0
        if proto != 0:
            reading.charging_info = PROTOCOL_LABELS.get(proto) or f"0x{proto:02X}"
    return reading


def parse_realtime(payload: bytes, state: PowerBankState) -> PowerBankState:
    """Decode one 0x0300 payload, leaving untouched fields alone."""
    fields: dict[int, bytes] = {}
    for tlv_type, value in ff09.parse_tlv(payload, ff09.tlv_offset(payload)):
        fields[tlv_type] = ff09.read_typed_value(value).payload

    def body(tlv_type: int) -> Optional[bytes]:
        return fields.get(tlv_type)

    if (raw := body(TLV_STATE)) is not None and raw:
        state.state_code = raw[0]
    if (raw := body(TLV_THERMAL_STATE)) is not None and raw:
        state.thermal_state = raw[0]
    if (raw := body(TLV_BATTERY)) is not None:
        state.battery_percent = decimal_pair(raw)
    if (raw := body(TLV_TIME_LEFT)) is not None and len(raw) >= 3:
        state.time_left_hours, state.time_left_minutes = raw[1], raw[2]
    if (raw := body(TLV_INPUT_TOTAL)) is not None:
        state.input_power_w = tenths(raw, 1)
    if (raw := body(TLV_OUTPUT_TOTAL)) is not None:
        state.output_power_w = tenths(raw, 1)
    if (raw := body(TLV_DOCK)) is not None:
        state.dock = _port("DOCK", raw)

    # Direction comes from the total-input field, which has matched the active
    # port's own reading in every capture. 0xA4 is thermal, not directional, and
    # the dock block goes stale — neither can be used for this.
    state.charging = (state.input_power_w or 0) > 0.05

    ports = []
    for name, tlv_type in (("C1", TLV_PORT_C1), ("C2", TLV_PORT_C2), ("A ", TLV_PORT_A)):
        if (raw := body(tlv_type)) is not None:
            ports.append(_port(name, raw))
    if ports:
        state.ports = ports

    if (raw := body(TLV_TEMP_1)) is not None and raw:
        state.temperature_1_c = raw[0]
    if (raw := body(TLV_TEMP_2)) is not None and raw:
        state.temperature_2_c = raw[0]

    for tlv_type, raw in fields.items():
        if tlv_type not in _KNOWN:
            state.unknown[f"0x{tlv_type:02X}"] = raw.hex().upper()
    return state


_KNOWN = frozenset(
    {
        TLV_STATE, TLV_BATTERY, TLV_TIME_LEFT, TLV_THERMAL_STATE, TLV_INPUT_TOTAL,
        TLV_OUTPUT_TOTAL, TLV_DOCK, TLV_PORT_C1, TLV_PORT_C2, TLV_PORT_A,
        TLV_TEMP_1, TLV_TEMP_2, 0xFE,
    }
)


def parse_snapshot(payload: bytes, state: PowerBankState) -> PowerBankState:
    """Decode a 0x0200 settings snapshot.

    The realtime block sits at a +0x0D TLV offset inside this frame, so it is
    shifted back and run through the same decoder rather than duplicated.
    """
    shifted = bytearray()
    extras: dict[str, str] = {}
    for tlv_type, value in ff09.parse_tlv(payload, ff09.tlv_offset(payload)):
        if tlv_type == SNAPSHOT_BATTERY:
            mapped = TLV_BATTERY
        elif tlv_type == SNAPSHOT_TIME_LEFT:
            mapped = TLV_TIME_LEFT
        elif tlv_type == SNAPSHOT_STATE:
            mapped = TLV_STATE
        elif tlv_type == SNAPSHOT_POMODORO_ENABLE:
            decoded = ff09.read_typed_value(value)
            if len(decoded.payload) >= 3:
                state.pomodoro_enabled = bool(decoded.payload[0])
                state.pomodoro_seconds = int.from_bytes(decoded.payload[1:3], "little")
            continue
        elif tlv_type == SNAPSHOT_FAULT_MASK:
            decoded = ff09.read_typed_value(value)
            if decoded.u is not None:
                state.fault_mask = decoded.u
            continue
        elif tlv_type == SNAPSHOT_BATTERY_HEALTH:
            decoded = ff09.read_typed_value(value)
            if decoded.u is not None:
                state.battery_health_percent = decoded.u
            continue
        elif tlv_type == SNAPSHOT_SCREEN_BRIGHTNESS:
            decoded = ff09.read_typed_value(value)
            if decoded.u is not None:
                state.screen_brightness = decoded.u
            continue
        elif tlv_type == SNAPSHOT_AUTO_LOCK_PACKED:
            decoded = ff09.read_typed_value(value)
            if decoded.u is not None:
                state.always_on_active = bool(decoded.u & 0x80)
                state.auto_lock_index = decoded.u & 0x7F
            continue
        elif tlv_type == SNAPSHOT_POMODORO_SECONDS:
            decoded = ff09.read_typed_value(value)
            if decoded.u is not None:
                state.pomodoro_seconds = decoded.u
            continue
        elif tlv_type == SNAPSHOT_LANGUAGE:
            decoded = ff09.read_typed_value(value)
            if decoded.u is not None:
                state.language = decoded.u
            continue
        elif tlv_type == SNAPSHOT_CLOCK_STATE:
            decoded = ff09.read_typed_value(value)
            if decoded.tag == 0x04 and len(decoded.payload) >= 2:
                flags = decoded.payload[0]
                state.clock_enabled = bool(flags & 0x80)
                state.clock_always = bool(flags & 0x40)
                state.clock_custom = bool(flags & 0x10)
                state.clock_format_12h = bool(flags & 0x08)
                state.clock_style = decoded.payload[1]
            continue
        elif tlv_type == SNAPSHOT_CHARGING_MODE:
            decoded = ff09.read_typed_value(value)
            if decoded.u is not None:
                state.charging_mode = decoded.u
            continue
        elif tlv_type == SNAPSHOT_CUSTOM_MODE_SLOT:
            decoded = ff09.read_typed_value(value)
            if decoded.u is not None:
                state.custom_mode_slot = None if decoded.u == 0 else decoded.u
            continue
        elif tlv_type == SNAPSHOT_CUSTOM_TEXT:
            decoded = ff09.read_typed_value(value)
            if decoded.tag == 0x04:
                state.clock_custom_text = decoded.payload.decode("ascii", errors="replace")
            continue
        elif tlv_type == SNAPSHOT_CLOCK_MIRROR:
            decoded = ff09.read_typed_value(value)
            if decoded.tag == 0x04 and len(decoded.payload) >= 3:
                flags = decoded.payload[0]
                state.clock_enabled = bool(flags & 0x80)
                state.clock_always = bool(flags & 0x40)
                state.clock_custom = bool(flags & 0x10) or decoded.payload[1] == 1
                state.clock_format_12h = bool(flags & 0x08)
                state.clock_style = decoded.payload[2]
            continue
        elif 0xB2 <= tlv_type <= 0xBE:
            mapped = tlv_type - SNAPSHOT_SHIFT
        else:
            extras[f"0x{tlv_type:02X}"] = value.hex().upper()
            continue
        shifted += bytes([mapped, len(value)]) + value
    parse_realtime(bytes(shifted), state)
    state.unknown.update({f"snapshot {k}": v for k, v in extras.items()})
    return state


def parse_identity(payload: bytes, state: PowerBankState) -> None:
    from .device import parse_identity_0029

    parse_identity_0029(
        payload, state, lambda p: ff09.parse_tlv(p, ff09.tlv_offset(p))
    )


def format_state(state: PowerBankState) -> str:
    lines = [state.header()]

    battery = (
        f"{state.battery_percent:.2f}%" if state.battery_percent is not None else "?"
    )
    row = f"  battery {battery}"
    if state.time_left_text:
        row += f"   time left {state.time_left_text}"
    if state.charging is not None:
        row += f"   charging={state.charging}"
    if state.thermal_limited:
        row += "   THERMALLY LIMITED"
    lines.append(row)

    lines.append(
        f"  in {state.input_power_w or 0:.1f}W    out {state.output_power_w or 0:.1f}W"
    )
    # The dock only prints while live: like the port blocks it goes stale rather
    # than resetting, and would otherwise read as an active input forever.
    dock = [state.dock] if (state.dock and state.dock.active) else []
    for port in dock + state.ports:
        lines.append(f"    {port.name}: {port.summary()}")

    if state.battery_health_percent is not None:
        lines.append(f"  health {state.battery_health_percent}%")
    if state.pomodoro_seconds:
        flag = "" if state.pomodoro_enabled is None else (
            " (on)" if state.pomodoro_enabled else " (off)"
        )
        lines.append(f"  pomodoro {state.pomodoro_seconds // 60} min{flag}")
    temps = [t for t in (state.temperature_1_c, state.temperature_2_c) if t is not None]
    if temps:
        lines.append("  temps " + " / ".join(f"{t}C" for t in temps))
    return "\n".join(lines)


PROFILE = DeviceProfile(
    key="powerbank",
    name="Anker Prime Power Bank (20K, 220W) — A110G / A110B",
    # The bank advertises its bare serial with no stable prefix, so scanning
    # falls back to the ff09 service UUID.
    name_prefix=None,
    needs_account_id=True,
    needs_realtime_probe=False,
    new_state=PowerBankState,
    parse_realtime=parse_realtime,
    parse_snapshot=parse_snapshot,
    parse_identity=parse_identity,
    format_state=format_state,
    realtime_commands=REALTIME_COMMANDS,
    snapshot_commands=SNAPSHOT_COMMANDS,
)

#!/usr/bin/env python3
"""Emit and check the cross-language contract.

Other implementations of this protocol — the Swift reporter, most immediately —
cannot import Python. Two things travel across that boundary instead:

* **`spec/protocol.json`** — the constants, projected out of the Python modules.
  Those modules stay the source of truth because they carry the evidence for
  every field in their comments; this file is a build artifact, never edited.
* **`spec/fixtures/*.json`** — for each capture, the decoded state after every
  frame. This is the part that matters. Constants that disagree fail loudly at
  connect time; an *interpretation* that disagrees produces plausible wrong
  numbers forever, which is exactly the failure mode this repository already hit
  five times in one afternoon. A second implementation replays the capture bytes
  and must reproduce these outputs field for field.

    python3 tools/contract.py export     # regenerate everything
    python3 tools/contract.py verify     # fail if anything is stale
    python3 tools/contract.py swift      # print the generated Swift constants
"""

from __future__ import annotations

import contextlib
import json
import pathlib
import struct
import sys
from unittest import mock

ROOT = pathlib.Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT / "debugger"))

from anker_prime_ble import charger, ff09, powerbank  # noqa: E402

SPEC_DIR = ROOT / "spec"
FIXTURE_DIR = SPEC_DIR / "fixtures"
CAPTURE_DIR = ROOT / "captures"
SWIFT_OUT = SPEC_DIR / "AnkerPrimeSpec.swift"

PROFILES = {"charger": charger.PROFILE, "powerbank": powerbank.PROFILE}

# --- constants that exist only as literals in the Python -------------------
#
# The write-ACK result codes are observed values (docs/screensaver.md, NOTES.md
# "Wrong turns"), not Python constants. The pauses are the asyncio.sleep
# literals of session.handshake / arm_telemetry and cover.transfer_pixels.
RESULT_CODES = {
    "ok": 0x00,
    "bad_body": 0x04,
    "transfer_complete": 0x10,
    "not_on_device": 0x11,
    "overflow": 0x12,
}
TIMING_MS = {
    "pause_handshake": 100,
    "pause_session": 120,
    "pause_status": 200,
    "pause_select": 150,
    "pause_transfer": 200,
    "pause_chunk": 40,
    "pause_after_chunks": 400,
    "reply_timeout": 6000,
    "chunk_ack_timeout": 5000,
    # The last chunk's ack follows the flash write: 3.6 s for 8.6 KB seen
    # from the Go app (2026-11-01). The Python tool still waits 5 s.
    "last_ack_timeout": 10000,
}

# Fixed inputs for the request vectors. The account id and public key are
# placeholders, not anybody's real values.
VECTOR_ACCOUNT_ID = "0123456789abcdef0123456789abcdef01234567"
VECTOR_PUBLIC_KEY = bytes(range(64))


# --- request vectors -------------------------------------------------------


@contextlib.contextmanager
def _fixed_epochs(*values: int):
    """Make ff09.epoch_bytes() return the given values in turn, then the last."""
    calls = iter(values)

    def fake(offset_sec: int = 0) -> bytes:
        return struct.pack("<I", next(calls, values[-1]))

    with mock.patch.object(ff09, "epoch_bytes", fake):
        yield


def _vector(name: str, group: int, command: int, tlv, expects_response=None) -> dict:
    return {
        "name": name,
        "group": group,
        "command": command,
        "expects_response": expects_response,
        "body": ff09.build_tlv(tlv).hex(),
    }


def build_vectors() -> list[dict]:
    """Plaintext request bodies the Python builds for fixed inputs. A second
    implementation must build the same bytes. Epochs are 1 (2 for 0x0005)."""
    out = []
    with _fixed_epochs(1, 2):
        for command, tlv, expects in ff09.handshake_steps():
            out.append(_vector(f"handshake_{command:04x}", ff09.GROUP_SESSION, command, tlv, expects))
    out.append(
        _vector("key_exchange", ff09.GROUP_SESSION, 0x0021, [(0xA1, VECTOR_PUBLIC_KEY)], True)
    )
    with _fixed_epochs(1):
        for command, tlv, expects in ff09.post_session_steps(VECTOR_ACCOUNT_ID):
            out.append(_vector(f"session_{command:04x}", ff09.GROUP_SESSION, command, tlv, expects))
        out.append(
            _vector(
                "firmware_info", ff09.GROUP_TELEMETRY, ff09.CMD_FIRMWARE_INFO,
                ff09.firmware_info_tlv(VECTOR_ACCOUNT_ID), True,
            )
        )
        out.append(
            _vector("status_probe", ff09.GROUP_TELEMETRY, ff09.CMD_STATUS, ff09.status_probe_tlv())
        )
        out.append(
            _vector(
                "charger_status_probe_v2", ff09.GROUP_TELEMETRY, ff09.CMD_STATUS,
                ff09.charger_status_probe_v2_tlv(),
            )
        )
        out.append(
            _vector(
                "powerbank_status_probe", ff09.GROUP_TELEMETRY, ff09.CMD_STATUS,
                ff09.powerbank_status_probe_tlv(VECTOR_ACCOUNT_ID),
            )
        )
        out.append(
            _vector(
                "realtime_probe", ff09.GROUP_TELEMETRY, ff09.CMD_REALTIME,
                ff09.realtime_probe_tlv(VECTOR_ACCOUNT_ID),
            )
        )
        g = ff09.GROUP_TELEMETRY
        # A2687 charger control vectors
        out.append(_vector("charger_language", g, charger.CMD_SET_LANGUAGE, charger.set_language_tlv(charger.LANGUAGE_JA)))
        out.append(_vector("charger_auto_lock", g, charger.CMD_SET_AUTO_LOCK, charger.set_auto_lock_tlv(charger.AUTO_LOCK_5M)))
        out.append(_vector("charger_brightness", g, charger.CMD_SET_BRIGHTNESS, charger.set_brightness_tlv(60)))
        out.append(_vector("charger_fixed_alloc", g, charger.CMD_SET_FIXED_ALLOC, charger.set_fixed_alloc_tlv(charger.FIXED_ALLOC_DUAL_LAPTOP)))
        out.append(_vector("charger_mode_ai2", g, charger.CMD_SET_CHARGING_MODE, charger.set_charging_mode_tlv(charger.MODE_AI2)))
        out.append(_vector("charger_mode_standard", g, charger.CMD_SET_CHARGING_MODE, charger.set_charging_mode_tlv(charger.MODE_STANDARD)))
        out.append(_vector("charger_mode_custom", g, charger.CMD_SET_CHARGING_MODE, charger.set_charging_mode_tlv(charger.MODE_CUSTOM, profile_id=1, auto_exit=False, c1_w=65, c2_w=65, c3_w=30)))
        out.append(_vector("charger_port_switch", g, charger.CMD_SET_PORT_SWITCH, charger.set_port_switch_tlv(1, False)))
        out.append(_vector("charger_port_countdown", g, charger.CMD_SET_PORT_COUNTDOWN, charger.set_port_countdown_tlv(0, 3600)))
        out.append(_vector("charger_orientation", g, charger.CMD_SET_ORIENTATION, charger.set_orientation_tlv(charger.ORIENTATION_RIGHT)))
        out.append(_vector("charger_history_start", g, charger.CMD_PORT_HISTORY, charger.port_history_tlv(False)))
        out.append(_vector("charger_history_next", g, charger.CMD_PORT_HISTORY, charger.port_history_tlv(True)))
        out.append(_vector("charger_auto_rotate", g, charger.CMD_SET_AUTO_ROTATE, charger.set_auto_rotate_tlv(True)))
        out.append(_vector("charger_delete_custom_mode", g, charger.CMD_DELETE_CUSTOM_MODE, charger.delete_custom_mode_tlv(1)))
        out.append(_vector("charger_protocol_mask", g, charger.CMD_SET_PROTOCOL_MASK, charger.set_protocol_mask_tlv(0x003A, 0x003B, 0x003B)))
        out.append(_vector("charger_screensaver_display", g, charger.CMD_SET_SCREENSAVER, charger.screensaver_display_tlv(False)))
        # A110G power bank control vectors
        out.append(_vector("powerbank_language", g, powerbank.CMD_SET_LANGUAGE, powerbank.set_language_tlv(powerbank.LANGUAGE_ZH)))
        out.append(_vector("powerbank_auto_lock", g, powerbank.CMD_SET_AUTO_LOCK, powerbank.set_auto_lock_tlv(powerbank.AUTO_LOCK_5M)))
        out.append(_vector("powerbank_always_on", g, powerbank.CMD_SET_AUTO_LOCK, powerbank.set_always_on_active_tlv(False)))
        out.append(_vector("powerbank_brightness", g, powerbank.CMD_SET_BRIGHTNESS, powerbank.set_brightness_tlv(60)))
        out.append(_vector("powerbank_mode", g, powerbank.CMD_SET_CHARGING_MODE, powerbank.set_charging_mode_tlv(powerbank.MODE_LONGEVITY)))
        out.append(_vector("powerbank_mode_custom", g, powerbank.CMD_SET_CHARGING_MODE, powerbank.set_charging_mode_tlv(
            powerbank.MODE_CUSTOM, profile_id=1, flags=0, c1_out=104, c1_in=62, c2_out=83, c2_in=38, a_out=22,
        )))
        out.append(_vector("powerbank_pomodoro_switch", g, powerbank.CMD_SET_POMODORO, powerbank.set_pomodoro_switch_tlv(False)))
        out.append(_vector("powerbank_pomodoro_duration", g, powerbank.CMD_SET_POMODORO, powerbank.set_pomodoro_duration_tlv(1200)))
        out.append(_vector("powerbank_clock_switch", g, powerbank.CMD_SET_CLOCK, powerbank.set_clock_switch_tlv(True)))
        out.append(_vector("powerbank_clock_style", g, powerbank.CMD_SET_CLOCK, powerbank.set_clock_style_tlv(powerbank.CLOCK_STYLE_THEME_3)))
        out.append(_vector("powerbank_clock_custom_text", g, powerbank.CMD_SET_CLOCK, powerbank.set_clock_custom_text_tlv("ANKER")))
        out.append(_vector("powerbank_clock_effective", g, powerbank.CMD_SET_CLOCK, powerbank.set_clock_effective_tlv(True)))
        out.append(_vector("powerbank_clock_format", g, powerbank.CMD_SET_CLOCK, powerbank.set_clock_format_tlv(True)))
        out.append(_vector("powerbank_protocol_mask", g, powerbank.CMD_SET_PROTOCOL_MASK, powerbank.set_protocol_mask_tlv(0x0001, 0x0003)))
        out.append(
            _vector("cover_select", g, charger.CMD_SET_SCREENSAVER,
                    charger.screensaver_select_tlv(24551, 0x1DA2DDCA))
        )
        out.append(
            _vector("cover_transfer_start", g, charger.CMD_TRANSFER_START,
                    charger.screensaver_transfer_start_tlv(
                        45470, 0xC126BFEF, 25397, chunk_count=163))
        )
        out.append(
            _vector("cover_chunk", g, charger.CMD_TRANSFER_DATA,
                    charger.screensaver_chunk_tlv(5, bytes(range(156))))
        )
        out.append(
            _vector("cover_chunk_short", g, charger.CMD_TRANSFER_DATA,
                    charger.screensaver_chunk_tlv(162, bytes(range(10))))
        )
    return out


# --- spec ------------------------------------------------------------------


def build_spec() -> dict:
    return {
        "_generated_by": "tools/contract.py — do not edit; edit the Python modules",
        "transport": {
            "service_uuid": ff09.SERVICE_UUID,
            "write_characteristic_uuid": ff09.WRITE_CHAR_UUID,
            "notify_characteristic_uuid": ff09.NOTIFY_CHAR_UUID,
            "advertised_service_uuid": ff09.ADVERTISED_SERVICE_UUID,
            "initial_key": ff09.INITIAL_KEY.hex(),
            "initial_iv": ff09.INITIAL_IV.hex(),
            "gcm_aad": ff09.GCM_AAD.hex(),
            "flag_fragmented": ff09.FLAG_FRAGMENTED,
            "flag_encrypted": ff09.FLAG_ENCRYPTED,
            "flag_ack": ff09.FLAG_ACK,
            "group_session": ff09.GROUP_SESSION,
            "group_telemetry": ff09.GROUP_TELEMETRY,
            "command_status": ff09.CMD_STATUS,
            "command_realtime": ff09.CMD_REALTIME,
        },
        "handshake": {
            "tx_header": "0300",
            "cmd_0022_a3": ff09.CMD_0022_A3.hex(),
            "cmd_0022_a5": ff09.CMD_0022_A5.decode("ascii"),
            "cmd_020a_a2": ff09.CMD_020A_A2.hex(),
            "account_id_length": 40,
            "auth_confirm": ff09.AUTH_CONFIRM,
            "public_key_length": 64,
        },
        "cover": {
            "command_select": charger.CMD_SET_SCREENSAVER,
            "command_transfer_start": charger.CMD_TRANSFER_START,
            "command_transfer_data": charger.CMD_TRANSFER_DATA,
            "type_custom": charger.SCREENSAVER_TYPE_CUSTOM,
            "chunk_size": charger.SCREENSAVER_CHUNK,
            "ack_every": charger.SCREENSAVER_ACK_EVERY,
            "url_key": charger._SCREENSAVER_URL_KEY[1:].decode("ascii"),
            "result_codes": RESULT_CODES,
        },
        "timing_ms": TIMING_MS,
        "vectors": {
            "account_id": VECTOR_ACCOUNT_ID,
            "public_key": VECTOR_PUBLIC_KEY.hex(),
            "requests": build_vectors(),
        },
        "devices": {
            "charger": {
                "name": charger.PROFILE.name,
                "name_prefix": charger.PROFILE.name_prefix,
                "needs_account_id": charger.PROFILE.needs_account_id,
                "needs_realtime_probe": charger.PROFILE.needs_realtime_probe,
                "realtime_commands": sorted(charger.REALTIME_COMMANDS),
                "snapshot_commands": sorted(charger.SNAPSHOT_COMMANDS),
                "ports": list(charger._PORT_ORDER),
                "tlv": {
                    "port_struct": {f"0x{k:02X}": v for k, v in charger._PORT_STRUCT_TYPES.items()},
                    "port_cable": {f"0x{k:02X}": v for k, v in charger._PORT_CABLE_TYPES.items()},
                    "identity": f"0x{charger.PORT_IDENTITY_TLV:02X}",
                    "brand_model": f"0x{charger.PORT_BRAND_MODEL_TLV:02X}",
                },
                "scale": {"voltage": "millivolts", "current": "milliamps", "power": "centiwatts"},
                "tables": {
                    "cable_capability": charger.CABLE_CAPABILITY_LABELS,
                    "charging_info": charger.CHARGING_INFO_LABELS,
                    "cable_profiles": {k: list(v) for k, v in charger.CABLE_PROFILES.items()},
                    "vendor_names": {f"0x{k:04X}": v for k, v in charger.USB_VENDOR_NAMES.items()},
                    "device_models": {
                        f"0x{vid:04X}:0x{pid:04X}": name
                        for (vid, pid), name in charger.DEVICE_MODEL_NAMES.items()
                    },
                    "brand_codes": {f"0x{k:02X}": v for k, v in charger.BRAND_CODES.items()},
                    "identity_sentinels": sorted(f"0x{v:04X}" for v in charger._IDENTITY_SENTINELS),
                },
            },
            "powerbank": {
                "name": powerbank.PROFILE.name,
                "name_prefix": powerbank.PROFILE.name_prefix,
                "needs_account_id": powerbank.PROFILE.needs_account_id,
                "needs_realtime_probe": powerbank.PROFILE.needs_realtime_probe,
                "realtime_commands": sorted(powerbank.REALTIME_COMMANDS),
                "snapshot_commands": sorted(powerbank.SNAPSHOT_COMMANDS),
                "ports": ["C1", "C2", "A"],
                "tlv": {
                    "state": f"0x{powerbank.TLV_STATE:02X}",
                    "battery": f"0x{powerbank.TLV_BATTERY:02X}",
                    "time_left": f"0x{powerbank.TLV_TIME_LEFT:02X}",
                    "thermal_state": f"0x{powerbank.TLV_THERMAL_STATE:02X}",
                    "input_total": f"0x{powerbank.TLV_INPUT_TOTAL:02X}",
                    "output_total": f"0x{powerbank.TLV_OUTPUT_TOTAL:02X}",
                    "dock": f"0x{powerbank.TLV_DOCK:02X}",
                    "port_c1": f"0x{powerbank.TLV_PORT_C1:02X}",
                    "port_c2": f"0x{powerbank.TLV_PORT_C2:02X}",
                    "port_a": f"0x{powerbank.TLV_PORT_A:02X}",
                    "temperature_1": f"0x{powerbank.TLV_TEMP_1:02X}",
                    "temperature_2": f"0x{powerbank.TLV_TEMP_2:02X}",
                },
                "snapshot": {
                    "shift": powerbank.SNAPSHOT_SHIFT,
                    "state": f"0x{powerbank.SNAPSHOT_STATE:02X}",
                    "battery": f"0x{powerbank.SNAPSHOT_BATTERY:02X}",
                    "time_left": f"0x{powerbank.SNAPSHOT_TIME_LEFT:02X}",
                    "pomodoro_seconds": f"0x{powerbank.SNAPSHOT_POMODORO_SECONDS:02X}",
                    "pomodoro_enable": f"0x{powerbank.SNAPSHOT_POMODORO_ENABLE:02X}",
                },
                "scale": {"voltage": "tenths", "current": "tenths", "power": "tenths"},
                "encodings": {
                    "battery_percent": "decimal_pair",
                    "time_left": "flag_hours_minutes",
                },
                "direction": {str(k): v for k, v in powerbank.DIRECTION.items()},
                "port_block": {
                    "power_slot_is_sticky": True,
                    "attach_flag_offset": 8,
                    "attach_flag_present": "0x07",
                    "source_role_offset": 7,
                    "source_role_sourcing": "0x02",
                },
            },
        },
    }


# --- fixtures --------------------------------------------------------------


def build_fixture(path: pathlib.Path, device: str) -> dict:
    profile = PROFILES[device]
    state = profile.new_state()
    frames = []
    first = None
    for line in path.read_text().splitlines():
        line = line.strip()
        if not line:
            continue
        event = json.loads(line)
        if event.get("dir") != "rx" or "plain" not in event:
            continue
        first = first if first is not None else event["t"]
        payload = bytes.fromhex(event["plain"])
        command = event["cmd"]
        if command == 0x0029:
            profile.parse_identity(payload, state)
        elif command in profile.snapshot_commands:
            profile.parse_snapshot(payload, state)
        elif command in profile.realtime_commands:
            profile.parse_realtime(payload, state)
        else:
            continue
        frames.append(
            {
                "offset_s": round(event["t"] - first, 3),
                "command": command,
                "state": state.to_dict(),
            }
        )
    return {"capture": path.name, "device": device, "frames": frames}


def device_for(path: pathlib.Path) -> str:
    return "charger" if "charger" in path.name else "powerbank"


# --- Swift generation ------------------------------------------------------


def _swift_literal(value) -> str:
    if isinstance(value, bool):
        return "true" if value else "false"
    if isinstance(value, str):
        return f'"{value}"'
    if isinstance(value, int):
        return str(value)
    raise TypeError(value)


def _swift_dict(mapping: dict, key_type: str, value_type: str, indent: str) -> str:
    if not mapping:
        return "[:]"
    lines = [f"{indent}    {_swift_literal(k)}: {_swift_literal(v)}," for k, v in mapping.items()]
    return "[\n" + "\n".join(lines) + f"\n{indent}]"


def build_swift(spec: dict) -> str:
    t = spec["transport"]
    charger_spec = spec["devices"]["charger"]
    bank = spec["devices"]["powerbank"]
    tables = charger_spec["tables"]

    def hex_keyed(mapping: dict, prefix_len: int) -> dict:
        return {int(k, 16): v for k, v in mapping.items()}

    vendor_lines = "\n".join(
        f"        0x{int(k, 16):04X}: \"{v}\","
        for k, v in tables["vendor_names"].items()
    )
    model_lines = "\n".join(
        f"        modelKey(0x{k.split(':')[0][2:]}, 0x{k.split(':')[1][2:]}): \"{v}\","
        for k, v in tables["device_models"].items()
    )
    brand_lines = "\n".join(
        f"        0x{int(k, 16):02X}: \"{v}\"," for k, v in tables["brand_codes"].items()
    )

    return f'''// Generated by tools/contract.py in anker-prime-desktop. Do not edit.
//
// The Python modules in that repository are the source of truth — they carry the
// evidence for every field in their comments. This file is a projection of their
// constants so a Swift implementation cannot drift from them silently.
//
// Constants are the easy half. For the decoding *behaviour*, replay
// spec/fixtures/*.json and compare field by field; that is what catches the
// mistakes that matter.

import Foundation

public enum AnkerPrimeSpec {{
    public enum Transport {{
        public static let serviceUUID = "{t["service_uuid"].upper()}"
        public static let writeCharacteristicUUID = "{t["write_characteristic_uuid"].upper()}"
        public static let notifyCharacteristicUUID = "{t["notify_characteristic_uuid"].upper()}"
        public static let advertisedServiceUUID = "{t["advertised_service_uuid"].upper()}"

        public static let initialKey = Data([{", ".join(f"0x{b:02X}" for b in bytes.fromhex(t["initial_key"]))}])
        public static let initialIV = Data([{", ".join(f"0x{b:02X}" for b in bytes.fromhex(t["initial_iv"]))}])
        public static let gcmAAD = Data([{", ".join(f"0x{b:02X}" for b in bytes.fromhex(t["gcm_aad"]))}])

        public static let flagEncrypted: UInt8 = 0x{t["flag_encrypted"]:02X}
        public static let flagAcknowledged: UInt8 = 0x{t["flag_ack"]:02X}
        public static let groupSession: UInt8 = 0x{t["group_session"]:02X}
        public static let groupTelemetry: UInt8 = 0x{t["group_telemetry"]:02X}
        public static let commandStatus: UInt16 = 0x{t["command_status"]:04X}
        public static let commandRealtime: UInt16 = 0x{t["command_realtime"]:04X}
    }}

    public enum Charger {{
        public static let namePrefix = "{charger_spec["name_prefix"]}"
        public static let needsAccountID = {str(charger_spec["needs_account_id"]).lower()}
        public static let needsRealtimeProbe = {str(charger_spec["needs_realtime_probe"]).lower()}
        public static let ports = [{", ".join(f'"{p}"' for p in charger_spec["ports"])}]
        public static let realtimeCommands: Set<UInt16> = [{", ".join(f"0x{c:04X}" for c in charger_spec["realtime_commands"])}]
        public static let snapshotCommands: Set<UInt16> = [{", ".join(f"0x{c:04X}" for c in charger_spec["snapshot_commands"])}]

        // Voltage is millivolts, current milliamps, power centiwatts — unlike the
        // power bank, which is tenths throughout.
        public static let portStructTLV: [UInt8: String] = {_swift_dict({int(k,16): v for k,v in charger_spec["tlv"]["port_struct"].items()}, "UInt8", "String", "        ")}
        public static let portCableTLV: [UInt8: String] = {_swift_dict({int(k,16): v for k,v in charger_spec["tlv"]["port_cable"].items()}, "UInt8", "String", "        ")}
        public static let identityTLV: UInt8 = {charger_spec["tlv"]["identity"]}
        public static let brandModelTLV: UInt8 = {charger_spec["tlv"]["brand_model"]}
        public static let identitySentinels: Set<UInt16> = [{", ".join(tables["identity_sentinels"])}]

        public static let cableCapabilityLabels: [String: String] = {_swift_dict(tables["cable_capability"], "String", "String", "        ")}
        public static let chargingInfoLabels: [String: String] = {_swift_dict(tables["charging_info"], "String", "String", "        ")}

        public static let vendorNames: [UInt16: String] = [
{vendor_lines}
        ]

        public static let deviceModels: [UInt32: String] = [
{model_lines}
        ]

        public static let brandCodes: [UInt8: String] = [
{brand_lines}
        ]

        public static func modelKey(_ vendor: UInt16, _ product: UInt16) -> UInt32 {{
            (UInt32(vendor) << 16) | UInt32(product)
        }}
    }}

    public enum PowerBank {{
        public static let needsAccountID = {str(bank["needs_account_id"]).lower()}
        public static let needsRealtimeProbe = {str(bank["needs_realtime_probe"]).lower()}
        public static let ports = [{", ".join(f'"{p}"' for p in bank["ports"])}]
        public static let realtimeCommands: Set<UInt16> = [{", ".join(f"0x{c:04X}" for c in bank["realtime_commands"])}]
        public static let snapshotCommands: Set<UInt16> = [{", ".join(f"0x{c:04X}" for c in bank["snapshot_commands"])}]

        // Volts, amps and watts are all u16 little-endian in tenths.
        public static let stateTLV: UInt8 = {bank["tlv"]["state"]}
        public static let batteryTLV: UInt8 = {bank["tlv"]["battery"]}
        public static let timeLeftTLV: UInt8 = {bank["tlv"]["time_left"]}
        public static let thermalStateTLV: UInt8 = {bank["tlv"]["thermal_state"]}
        public static let inputTotalTLV: UInt8 = {bank["tlv"]["input_total"]}
        public static let outputTotalTLV: UInt8 = {bank["tlv"]["output_total"]}
        public static let dockTLV: UInt8 = {bank["tlv"]["dock"]}
        public static let portC1TLV: UInt8 = {bank["tlv"]["port_c1"]}
        public static let portC2TLV: UInt8 = {bank["tlv"]["port_c2"]}
        public static let portATLV: UInt8 = {bank["tlv"]["port_a"]}
        public static let temperature1TLV: UInt8 = {bank["tlv"]["temperature_1"]}
        public static let temperature2TLV: UInt8 = {bank["tlv"]["temperature_2"]}

        // The realtime block appears inside the 0x0200 snapshot at +0x0D.
        public static let snapshotShift: UInt8 = {bank["snapshot"]["shift"]}
        public static let snapshotStateTLV: UInt8 = {bank["snapshot"]["state"]}
        public static let snapshotBatteryTLV: UInt8 = {bank["snapshot"]["battery"]}
        public static let snapshotTimeLeftTLV: UInt8 = {bank["snapshot"]["time_left"]}
        public static let snapshotPomodoroSecondsTLV: UInt8 = {bank["snapshot"]["pomodoro_seconds"]}
        public static let snapshotPomodoroEnableTLV: UInt8 = {bank["snapshot"]["pomodoro_enable"]}

        /// Byte 8 of a C-port block: a cable is in the port, negotiated or not.
        public static let attachFlagOffset = {bank["port_block"]["attach_flag_offset"]}
        public static let attachFlagPresent: UInt8 = {bank["port_block"]["attach_flag_present"]}
        /// Byte 7: 0x02 while the port is sourcing, 0xFF while drawing in or idle.
        public static let sourceRoleOffset = {bank["port_block"]["source_role_offset"]}
        public static let sourceRoleSourcing: UInt8 = {bank["port_block"]["source_role_sourcing"]}

        /// The per-port power slot keeps its last value when a port goes idle.
        /// Read it only when the mode byte is non-zero.
        public static let powerSlotIsSticky = true
    }}
}}
'''


# --- commands --------------------------------------------------------------


def export() -> list[str]:
    written = []
    SPEC_DIR.mkdir(exist_ok=True)
    FIXTURE_DIR.mkdir(exist_ok=True)

    spec = build_spec()
    spec_path = SPEC_DIR / "protocol.json"
    spec_path.write_text(json.dumps(spec, indent=2, sort_keys=False) + "\n")
    written.append(str(spec_path.relative_to(ROOT)))

    for capture in sorted(CAPTURE_DIR.glob("*.jsonl")):
        fixture = build_fixture(capture, device_for(capture))
        out = FIXTURE_DIR / f"{capture.stem}.json"
        out.write_text(json.dumps(fixture, indent=1) + "\n")
        written.append(str(out.relative_to(ROOT)))

    SWIFT_OUT.write_text(build_swift(spec))
    written.append(str(SWIFT_OUT.relative_to(ROOT)))
    return written


def verify() -> int:
    """Fail if any generated file is out of date with the Python modules."""
    stale = []

    spec = build_spec()
    spec_path = SPEC_DIR / "protocol.json"
    if not spec_path.exists() or spec_path.read_text() != json.dumps(spec, indent=2) + "\n":
        stale.append(str(spec_path.relative_to(ROOT)))

    if not SWIFT_OUT.exists() or SWIFT_OUT.read_text() != build_swift(spec):
        stale.append(str(SWIFT_OUT.relative_to(ROOT)))

    for capture in sorted(CAPTURE_DIR.glob("*.jsonl")):
        out = FIXTURE_DIR / f"{capture.stem}.json"
        expected = json.dumps(build_fixture(capture, device_for(capture)), indent=1) + "\n"
        if not out.exists():
            stale.append(f"{out.relative_to(ROOT)} (missing)")
        elif out.read_text() != expected:
            stale.append(str(out.relative_to(ROOT)))

    if stale:
        print("stale — run `python3 tools/contract.py export`:")
        for name in stale:
            print(f"  {name}")
        return 1
    print(f"contract up to date ({len(list(CAPTURE_DIR.glob('*.jsonl')))} fixtures)")
    return 0


def main() -> int:
    command = sys.argv[1] if len(sys.argv) > 1 else "export"
    if command == "export":
        for name in export():
            print(f"wrote {name}")
        return 0
    if command == "verify":
        return verify()
    if command == "swift":
        print(build_swift(build_spec()))
        return 0
    print(__doc__)
    return 2


if __name__ == "__main__":
    raise SystemExit(main())

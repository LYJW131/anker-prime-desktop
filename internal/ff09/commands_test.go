package ff09

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"testing"
)

func TestFragmentAssembler(t *testing.T) {
	var fa FragmentAssembler

	// Unfragmented passes straight through.
	raw := finishFrame([]byte{0xFF, 0x09, 0, 0, 0x03, 0x01, 0x11, 0x42, 0x1E, 0xAA, 0xBB})
	f, ok := ParseFrame(raw)
	if !ok || f.Fragmented || f.Command != CmdTelemetryLog {
		t.Fatalf("unexpected unfragmented parse: %+v", f)
	}
	if body, ready := fa.Feed(f); !ready || !bytes.Equal(body, []byte{0xAA, 0xBB}) {
		t.Fatalf("unfragmented feed: ready=%v body=%x", ready, body)
	}

	// Two-part fragmented 0x021E (cmd_hi = 0xC2 = FlagFragmented|FlagEncrypted|0x02).
	p1 := finishFrame([]byte{0xFF, 0x09, 0, 0, 0x03, 0x01, 0x11, 0xC2, 0x1E, 0x12, 0x01, 0x02, 0x03})
	p2 := finishFrame([]byte{0xFF, 0x09, 0, 0, 0x03, 0x01, 0x11, 0xC2, 0x1E, 0x22, 0x04, 0x05})
	f1, ok1 := ParseFrame(p1)
	f2, ok2 := ParseFrame(p2)
	if !ok1 || !ok2 || !f1.Fragmented || !f2.Fragmented || f1.Command != CmdTelemetryLog || f2.Command != CmdTelemetryLog {
		t.Fatalf("fragment parse failed: f1=%+v f2=%+v", f1, f2)
	}
	if _, ready := fa.Feed(f1); ready {
		t.Fatal("first of two fragments should not complete")
	}
	got, ready := fa.Feed(f2)
	if !ready || !bytes.Equal(got, []byte{0x01, 0x02, 0x03, 0x04, 0x05}) {
		t.Fatalf("reassembled: ready=%v got=%x", ready, got)
	}
}

func TestApply0030(t *testing.T) {
	plain, err := hex.DecodeString(
		"00" +
			"a10876302e302e352e32" +
			"a20876312e362e312e30" +
			"a3054132363837" +
			"a40941323638375f6d6375" +
			"a50b41323638375f6573703332",
	)
	if err != nil {
		t.Fatal(err)
	}
	var id Identity
	id.Apply0030(plain)
	eq(t, "mcu firmware", id.Firmware, "v0.0.5.2")
	eq(t, "esp32 firmware", id.ESP32Firmware, "v1.6.1.0")
}

func TestParseChargerHistoryPage(t *testing.T) {
	// Build a realistic 140-byte final page (eof=1, count=2, span=360) with stale slot 2.
	slots := make([]byte, 120)
	// Slot 0: C1 empty (FFFF/FFFF), C2 5056mV/0mA, C3 5064mV/419mA
	binary.LittleEndian.PutUint16(slots[0:], 0xFFFF)
	binary.LittleEndian.PutUint16(slots[2:], 0xFFFF)
	binary.LittleEndian.PutUint16(slots[4:], 5056)
	binary.LittleEndian.PutUint16(slots[6:], 0)
	binary.LittleEndian.PutUint16(slots[8:], 5064)
	binary.LittleEndian.PutUint16(slots[10:], 419)
	// Slot 1: C1 20000mV/3000mA, C2/C3 empty
	binary.LittleEndian.PutUint16(slots[12:], 20000)
	binary.LittleEndian.PutUint16(slots[14:], 3000)
	binary.LittleEndian.PutUint16(slots[16:], 0xFFFF)
	binary.LittleEndian.PutUint16(slots[18:], 0xFFFF)
	binary.LittleEndian.PutUint16(slots[20:], 0xFFFF)
	binary.LittleEndian.PutUint16(slots[22:], 0xFFFF)
	// Slot 2 (stale tail past count=2): non-empty garbage that must be truncated
	binary.LittleEndian.PutUint16(slots[24:], 9999)

	body, err := BuildTLV([]TLV{
		{0xA1, []byte{0x31}},
		{0xA2, []byte{0x01, 0x01}}, // eof = 1
		{0xA3, []byte{0x01, 0x02}}, // count = 2
		{0xA4, append([]byte{0x02}, u16le(360)...)},
		{0xA5, append([]byte{0x04}, slots...)},
	})
	if err != nil {
		t.Fatal(err)
	}
	page := ParseChargerHistoryPage(append([]byte{0x00}, body...))
	eq(t, "eof", page.EOF, true)
	eq(t, "count", page.Count, 2)
	eq(t, "span", page.SpanMinutes, 360)
	eq(t, "samples len", len(page.Samples), 2)
	eq(t, "slot0 C1 present", page.Samples[0].Ports[0].Present, false)
	eq(t, "slot0 C2 V", page.Samples[0].Ports[1].VoltageV, 5.056)
	eq(t, "slot0 C3 A", page.Samples[0].Ports[2].CurrentA, 0.419)
	eq(t, "slot1 C1 W", page.Samples[1].Ports[0].PowerW, 60.0)
}

func TestParseChargerTelemetryLog(t *testing.T) {
	// Construct one Protobuf sample: f1(fixed32)=1704110042, f3(ports)={p1: (5056<<24)|(105<<8)|55}
	word := uint64(5056)<<24 | uint64(105)<<8 | 55
	var portPack []byte
	portPack = append(portPack, 0x08) // field 1, varint
	portPack = binary.AppendUvarint(portPack, word)
	var sample []byte
	sample = append(sample, 0x0D) // field 1, fixed32
	sample = binary.LittleEndian.AppendUint32(sample, 1704110042)
	sample = append(sample, 0x1A, byte(len(portPack)))
	sample = append(sample, portPack...)

	body, err := BuildTLV([]TLV{
		{0xA1, []byte{0x31}},
		{0xA2, append([]byte{0x04}, sample...)},
	})
	if err != nil {
		t.Fatal(err)
	}
	recs := ParseChargerTelemetryLog(body)
	eq(t, "records", len(recs), 1)
	eq(t, "ts", recs[0].Timestamp, uint32(1704110042))
	eq(t, "temp", recs[0].BoardTempC, 55)
	eq(t, "c1 V", recs[0].Ports[0].VoltageV, 5.056)
	eq(t, "c1 A", recs[0].Ports[0].CurrentA, 0.105)
	eq(t, "c2 present", recs[0].Ports[1].Present, false)
}

func TestCommandValidation(t *testing.T) {
	if _, err := ChargerLanguageStep(4, 1); err == nil {
		t.Error("invalid charger language accepted")
	}
	if _, err := ChargerAutoLockStep(5, 1); err == nil {
		t.Error("invalid charger auto-lock accepted")
	}
	if _, err := ChargerBrightnessStep(101, 1); err == nil {
		t.Error("invalid brightness accepted")
	}
	if _, err := ChargerModeStep(ChargerModeCustom, nil, 1); err == nil {
		t.Error("nil custom profile accepted")
	}
	if _, err := ChargerModeStep(ChargerModeCustom, &ChargerCustomProfile{ProfileID: 1, C1Watts: 100, C2Watts: 100}, 1); err == nil {
		t.Error(">160W custom profile accepted")
	}
	if _, err := PowerBankPomodoroDurationStep(30, 1); err == nil {
		t.Error("too-short pomodoro accepted")
	}
	if _, err := PowerBankModeStep(PowerBankModeCustom, nil, 1); err == nil {
		t.Error("nil powerbank custom profile accepted")
	}
	if _, err := PowerBankModeStep(PowerBankModeCustom, &PowerBankCustomProfile{ProfileID: 1, C1Out: 140, C1In: 60, C2Out: 100, C2In: 40, AOut: 20}, 1); err == nil {
		t.Error(">220W powerbank custom output accepted")
	}
	if _, err := PowerBankClockCustomTextStep("ANKER20K", 1); err == nil {
		t.Error("digits in powerbank custom display text accepted")
	}
	if _, err := PowerBankClockCustomTextStep("TOO LONG!!", 1); err == nil {
		t.Error(">8 char powerbank custom display text accepted")
	}
}

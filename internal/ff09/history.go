package ff09

import "encoding/binary"

// PortHistoryReading is one port's voltage/current reading inside a 0x0A0C
// 6-hour history sample. Present is false when the firmware wrote the
// 0xFFFF/0xFFFF empty sentinel.
type PortHistoryReading struct {
	Present  bool
	VoltageV float64
	CurrentA float64
	PowerW   float64
}

// PortHistorySample is one chronological sample across C1, C2, C3.
type PortHistorySample struct {
	Ports [3]PortHistoryReading
}

// ChargerHistoryPage is one decoded 0x0A0C (140B) response page.
type ChargerHistoryPage struct {
	EOF         bool
	Count       int
	SpanMinutes int
	Samples     []PortHistorySample
}

// ParseChargerHistoryPage decodes one 0x0A0C 6-hour port history page.
// Trailing slots past Count contain stale ring-buffer bytes and are dropped.
func ParseChargerHistoryPage(plain []byte) ChargerHistoryPage {
	var page ChargerHistoryPage
	var raw []byte
	for _, t := range ParseTLV(plain, TLVOffset(plain)) {
		v := ReadTypedValue(t.Value)
		switch t.Type {
		case 0xA2:
			if v.HasInt {
				page.EOF = v.U != 0
			}
		case 0xA3:
			if v.HasInt {
				page.Count = int(v.U)
			}
		case 0xA4:
			if v.HasInt {
				page.SpanMinutes = int(v.U)
			}
		case 0xA5:
			if v.Tag == 0x04 {
				raw = v.Payload
			}
		}
	}
	limit := min(page.Count, len(raw)/12)
	if limit <= 0 {
		return page
	}
	page.Samples = make([]PortHistorySample, limit)
	for i := range limit {
		slot := raw[i*12 : (i+1)*12]
		for p := range 3 {
			mv := binary.LittleEndian.Uint16(slot[p*4:])
			ma := binary.LittleEndian.Uint16(slot[p*4+2:])
			if mv == 0xFFFF && ma == 0xFFFF {
				continue
			}
			v := float64(mv) / 1000.0
			a := float64(ma) / 1000.0
			page.Samples[i].Ports[p] = PortHistoryReading{
				Present:  true,
				VoltageV: v,
				CurrentA: a,
				PowerW:   v * a,
			}
		}
	}
	return page
}

// TelemetryLogRecord is one 2-second Protobuf record from a 0x021E batch.
type TelemetryLogRecord struct {
	Timestamp  uint32
	BoardTempC int // 0 when no active port reported a temperature byte
	Ports      [3]PortHistoryReading
}

// ParseChargerTelemetryLog decodes a 0x021E Protobuf telemetry backfill batch.
// Each non-zero 40-bit port varint packs (mV << 24) | (mA << 8) | temp_c_u8.
func ParseChargerTelemetryLog(plain []byte) []TelemetryLogRecord {
	var out []TelemetryLogRecord
	for _, t := range ParseTLV(plain, TLVOffset(plain)) {
		if t.Type < 0xA2 || t.Type > 0xAB {
			continue
		}
		v := ReadTypedValue(t.Value)
		if v.Tag != 0x04 {
			continue
		}
		msg := v.Payload
		pos := 0
		var rec TelemetryLogRecord
		hasTS := false
		for pos < len(msg) {
			tag, next, ok := readVarint(msg, pos)
			if !ok {
				break
			}
			pos = next
			fieldNo, wire := tag>>3, tag&0x07
			switch wire {
			case 0:
				_, next, ok = readVarint(msg, pos)
				if !ok {
					pos = len(msg)
				} else {
					pos = next
				}
			case 1:
				if pos+8 > len(msg) {
					pos = len(msg)
				} else {
					pos += 8
				}
			case 2:
				n, next, ok := readVarint(msg, pos)
				if !ok || next+int(n) > len(msg) {
					pos = len(msg)
					continue
				}
				sub := msg[next : next+int(n)]
				pos = next + int(n)
				if fieldNo == 3 {
					parsePortPack(sub, &rec)
				}
			case 5:
				if pos+4 > len(msg) {
					pos = len(msg)
					continue
				}
				if fieldNo == 1 {
					rec.Timestamp = binary.LittleEndian.Uint32(msg[pos:])
					hasTS = true
				}
				pos += 4
			default:
				pos = len(msg)
			}
		}
		if hasTS {
			out = append(out, rec)
		}
	}
	return out
}

func parsePortPack(sub []byte, rec *TelemetryLogRecord) {
	pos := 0
	for pos < len(sub) {
		tag, next, ok := readVarint(sub, pos)
		if !ok || tag&0x07 != 0 {
			return
		}
		pos = next
		word, next, ok := readVarint(sub, pos)
		if !ok {
			return
		}
		pos = next
		portIdx := int(tag>>3) - 1
		if word == 0 || portIdx < 0 || portIdx > 2 {
			continue
		}
		mv := uint16((word >> 24) & 0xFFFF)
		ma := uint16((word >> 8) & 0xFFFF)
		tc := int(word & 0xFF)
		v := float64(mv) / 1000.0
		a := float64(ma) / 1000.0
		rec.Ports[portIdx] = PortHistoryReading{
			Present:  true,
			VoltageV: v,
			CurrentA: a,
			PowerW:   v * a,
		}
		if tc > 0 {
			rec.BoardTempC = tc
		}
	}
}

func readVarint(buf []byte, pos int) (uint64, int, bool) {
	var val uint64
	var shift uint
	for pos < len(buf) {
		b := buf[pos]
		pos++
		val |= uint64(b&0x7F) << shift
		if b&0x80 == 0 {
			return val, pos, true
		}
		shift += 7
		if shift >= 64 {
			return 0, pos, false
		}
	}
	return 0, pos, false
}

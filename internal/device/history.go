package device

import "time"

// PortHistoryReading is one port's reading inside a 6-hour history sample.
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

// TotalPowerW returns the sum of active port power in this sample.
func (s PortHistorySample) TotalPowerW() float64 {
	total := 0.0
	for _, p := range s.Ports {
		if p.Present {
			total += p.PowerW
		}
	}
	return total
}

// PortHistory is a completed 6-hour port history fetch (0x020C / 0x0A0C).
type PortHistory struct {
	FetchedAt   time.Time
	SpanMinutes int
	Samples     []PortHistorySample
}

// CustomModeParams configures a charger custom power-distribution profile.
type CustomModeParams struct {
	ProfileID uint8
	AutoExit  bool
	C1Watts   uint8
	C2Watts   uint8
	C3Watts   uint8
}

// PowerBankCustomModeParams configures a power bank custom power-budget profile.
type PowerBankCustomModeParams struct {
	ProfileID uint8
	Flags     uint8
	C1OutW    uint8
	C1InW     uint8
	C2OutW    uint8
	C2InW     uint8
	AOutW     uint8
}

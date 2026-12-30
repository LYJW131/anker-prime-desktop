package ff09

import "fmt"

// FirmwareInfoStep builds the 0x0030 (grp 0x0F) dual-MCU firmware query.
func FirmwareInfoStep(accountID string, epoch uint32) (Step, error) {
	if err := checkAccountID(accountID); err != nil {
		return Step{}, err
	}
	return newStep(GroupTelemetry, CmdFirmwareInfo, []TLV{
		{0xA1, EpochBytes(epoch)},
		{0xA2, []byte(accountID)},
	}, true, PauseSession)
}

// ChargerStatusProbeV2Body builds the v1.6.1.0 16-byte 0x0200 status probe.
func ChargerStatusProbeV2Body(epoch uint32) []byte {
	return mustBody([]TLV{
		{0xA1, []byte{0x21}},
		{0xF0, []byte{0x03, 0x01, 0x00, 0x00, 0x00}},
		{0xFE, EpochBytes(epoch)},
	})
}

// PowerBankStatusProbeBody builds the v1.7.0.7 64-byte authenticated 0x0200
// request that folds region + account ID into the status snapshot request.
func PowerBankStatusProbeBody(accountID, country string, epoch uint32) ([]byte, error) {
	if err := checkAccountID(accountID); err != nil {
		return nil, err
	}
	if len(country) != 2 || country[0] >= 0x80 || country[1] >= 0x80 {
		return nil, fmt.Errorf("ff09: country must be 2 ASCII chars, got %q", country)
	}
	return BuildTLV([]TLV{
		{0xA1, []byte{0x21}},
		{0xA2, append([]byte{0x04}, country...)},
		{0xA3, append([]byte{0x04}, accountID...)},
		{0xF0, []byte{0x03, 0x00, 0x00, 0x00, 0x00}},
		{0xFE, EpochBytes(epoch)},
	})
}

func boolByte(v bool) byte {
	if v {
		return 1
	}
	return 0
}

func singleU8Step(cmd uint16, tag byte, val byte, epoch uint32) Step {
	return mustStep(GroupTelemetry, cmd, []TLV{
		{0xA1, []byte{0x21}},
		{tag, []byte{0x01, val}},
		{0xFE, EpochBytes(epoch)},
	}, true, PauseSelect)
}

func mustStep(group uint8, cmd uint16, tlvs []TLV, expect bool, pause ...any) Step {
	s, err := newStep(group, cmd, tlvs, expect, PauseSelect)
	if err != nil {
		panic(err)
	}
	return s
}

// --- A2687 Charger Control Builders ----------------------------------------

// ChargerLanguageStep builds 0x0202 (0=EN, 1=ZH, 2=JA, 3=DE).
func ChargerLanguageStep(lang uint8, epoch uint32) (Step, error) {
	if lang > 3 {
		return Step{}, fmt.Errorf("ff09: charger language %d out of range 0..3", lang)
	}
	return singleU8Step(CmdSetLanguage, 0xA2, lang, epoch), nil
}

// ChargerAutoLockStep builds 0x0203 (0=30s, 1=1m, 2=5m, 3=30m, 4=12h).
func ChargerAutoLockStep(idx uint8, epoch uint32) (Step, error) {
	if idx > 4 {
		return Step{}, fmt.Errorf("ff09: charger auto-lock %d out of range 0..4", idx)
	}
	return singleU8Step(CmdSetAutoLock, 0xA2, idx, epoch), nil
}

// ChargerBrightnessStep builds 0x0204 (0..100%).
func ChargerBrightnessStep(percent uint8, epoch uint32) (Step, error) {
	if percent > 100 {
		return Step{}, fmt.Errorf("ff09: brightness %d out of range 0..100", percent)
	}
	return singleU8Step(CmdSetBrightness, 0xA2, percent, epoch), nil
}

// ChargerFixedAllocStep builds 0x0205 (0=C1 priority, 1=dual laptop).
func ChargerFixedAllocStep(preset uint8, epoch uint32) (Step, error) {
	if preset > 1 {
		return Step{}, fmt.Errorf("ff09: fixed allocation %d out of range 0..1", preset)
	}
	return singleU8Step(CmdChargerFixedAlloc, 0xA2, preset, epoch), nil
}

// ChargerCustomProfile specifies a custom power distribution profile for 0x0206.
type ChargerCustomProfile struct {
	ProfileID uint8
	AutoExit  bool
	C1Watts   uint8
	C2Watts   uint8
	C3Watts   uint8
}

// ChargerModeStep builds 0x0206 (0=AI 2.0, 1=Standard, 2=Custom).
// When mode == ChargerModeCustom, custom must be non-nil and valid.
func ChargerModeStep(mode uint8, custom *ChargerCustomProfile, epoch uint32) (Step, error) {
	if mode > ChargerModeCustom {
		return Step{}, fmt.Errorf("ff09: charger mode %d out of range 0..2", mode)
	}
	tlvs := []TLV{
		{0xA1, []byte{0x21}},
		{0xA2, []byte{0x01, mode}},
	}
	if mode == ChargerModeCustom {
		if custom == nil {
			return Step{}, fmt.Errorf("ff09: custom mode requires profile parameters")
		}
		if custom.ProfileID < 1 || custom.ProfileID > 254 {
			return Step{}, fmt.Errorf("ff09: profile id %d out of range 1..254", custom.ProfileID)
		}
		for _, w := range []uint8{custom.C1Watts, custom.C2Watts, custom.C3Watts} {
			if w != 0 && (w < 15 || w > 140) {
				return Step{}, fmt.Errorf("ff09: port wattage %d must be 0 or 15..140", w)
			}
		}
		if int(custom.C1Watts)+int(custom.C2Watts)+int(custom.C3Watts) > 160 {
			return Step{}, fmt.Errorf("ff09: total custom power exceeds 160W")
		}
		tlvs = append(tlvs, TLV{0xA3, []byte{
			0x04, custom.ProfileID, boolByte(custom.AutoExit),
			custom.C1Watts, custom.C2Watts, custom.C3Watts,
		}})
	}
	tlvs = append(tlvs, TLV{0xFE, EpochBytes(epoch)})
	return newStep(GroupTelemetry, CmdChargerMode, tlvs, true, PauseSelect)
}

// ChargerPortSwitchStep builds 0x0207 (port: 0=C1, 1=C2, 2=C3).
func ChargerPortSwitchStep(port uint8, enabled bool, epoch uint32) (Step, error) {
	if port > 2 {
		return Step{}, fmt.Errorf("ff09: charger port %d out of range 0..2", port)
	}
	return newStep(GroupTelemetry, CmdChargerPortSwitch, []TLV{
		{0xA1, []byte{0x21}},
		{0xA2, []byte{0x01, port}},
		{0xA3, []byte{0x01, boolByte(enabled)}},
		{0xFE, EpochBytes(epoch)},
	}, true, PauseSelect)
}

// ChargerPortCountdownStep builds 0x0209 (seconds == 0 cancels).
func ChargerPortCountdownStep(port uint8, seconds uint32, epoch uint32) (Step, error) {
	if port > 2 {
		return Step{}, fmt.Errorf("ff09: charger port %d out of range 0..2", port)
	}
	return newStep(GroupTelemetry, CmdChargerPortCountdown, []TLV{
		{0xA1, []byte{0x21}},
		{0xA2, []byte{0x01, port}},
		{0xA3, append([]byte{0x04}, u32le(seconds)...)},
		{0xFE, EpochBytes(epoch)},
	}, true, PauseSelect)
}

// ChargerOrientationStep builds 0x020B (0=Up, 1=Left, 2=Down, 3=Right).
func ChargerOrientationStep(orient uint8, epoch uint32) (Step, error) {
	if orient > 3 {
		return Step{}, fmt.Errorf("ff09: orientation %d out of range 0..3", orient)
	}
	return singleU8Step(CmdChargerOrientation, 0xA2, orient, epoch), nil
}

// ChargerPortHistoryStep builds 0x020C (nextPage=false starts, true advances).
func ChargerPortHistoryStep(nextPage bool, epoch uint32) Step {
	return singleU8Step(CmdChargerPortHistory, 0xA2, boolByte(nextPage), epoch)
}

// ChargerAutoRotateStep builds 0x020D.
func ChargerAutoRotateStep(enabled bool, epoch uint32) Step {
	return singleU8Step(CmdChargerAutoRotate, 0xA2, boolByte(enabled), epoch)
}

// ChargerDeleteCustomModeStep builds 0x020E.
func ChargerDeleteCustomModeStep(profileID uint8, epoch uint32) (Step, error) {
	if profileID < 1 || profileID > 254 {
		return Step{}, fmt.Errorf("ff09: profile id %d out of range 1..254", profileID)
	}
	return singleU8Step(CmdChargerDeleteCustomMode, 0xA2, profileID, epoch), nil
}

// ChargerProtocolMaskStep builds 0x021D (12B, no FE timestamp).
func ChargerProtocolMaskStep(c1, c2, c3 uint16) Step {
	buf := make([]byte, 7)
	buf[0] = 0x04
	copy(buf[1:3], u16le(c1))
	copy(buf[3:5], u16le(c2))
	copy(buf[5:7], u16le(c3))
	return mustStep(GroupTelemetry, CmdSetProtocolMask, []TLV{
		{0xA1, []byte{0x21}},
		{0xA2, buf},
	}, true)
}

// ChargerScreensaverDisplayStep builds 0x021F (14B, typed 5B FE) to toggle
// screensaver display ON/OFF.
func ChargerScreensaverDisplayStep(enabled bool, epoch uint32) Step {
	return mustStep(GroupTelemetry, CmdSelectCover, []TLV{
		{0xA1, []byte{0x21}},
		{0xA2, []byte{0x01, boolByte(enabled)}},
		{0xFE, append([]byte{0x03}, EpochBytes(epoch)...)},
	}, true)
}

// --- A110G Power Bank Control Builders -------------------------------------

// PowerBankLanguageStep builds 0x0202 (0=EN, 1=ZH).
func PowerBankLanguageStep(lang uint8, epoch uint32) (Step, error) {
	if lang > 1 {
		return Step{}, fmt.Errorf("ff09: powerbank language %d out of range 0..1", lang)
	}
	return singleU8Step(CmdSetLanguage, 0xA2, lang, epoch), nil
}

// PowerBankAutoLockStep builds 0x0203 A2 (0=30s, 1=1m, 2=5m, 3=30m).
func PowerBankAutoLockStep(idx uint8, epoch uint32) (Step, error) {
	if idx > 3 {
		return Step{}, fmt.Errorf("ff09: powerbank auto-lock %d out of range 0..3", idx)
	}
	return singleU8Step(CmdSetAutoLock, 0xA2, idx, epoch), nil
}

// PowerBankAlwaysOnStep builds 0x0203 A3 (keep screen on while active).
func PowerBankAlwaysOnStep(enabled bool, epoch uint32) Step {
	return singleU8Step(CmdSetAutoLock, 0xA3, boolByte(enabled), epoch)
}

// PowerBankBrightnessStep builds 0x0204 (0..100%).
func PowerBankBrightnessStep(percent uint8, epoch uint32) (Step, error) {
	if percent > 100 {
		return Step{}, fmt.Errorf("ff09: brightness %d out of range 0..100", percent)
	}
	return singleU8Step(CmdSetBrightness, 0xA2, percent, epoch), nil
}

// PowerBankCustomProfile specifies a custom per-port power budget for 0x0205 mode=3.
type PowerBankCustomProfile struct {
	ProfileID uint8
	Flags     uint8
	C1Out     uint8
	C1In      uint8
	C2Out     uint8
	C2In      uint8
	AOut      uint8
}

// PowerBankModeStep builds 0x0205 (0=Smart, 2=Longevity, 3=Custom).
func PowerBankModeStep(mode uint8, custom *PowerBankCustomProfile, epoch uint32) (Step, error) {
	if mode != PowerBankModeSmart && mode != PowerBankModeLongevity && mode != PowerBankModeCustom {
		return Step{}, fmt.Errorf("ff09: powerbank mode %d must be 0, 2, or 3", mode)
	}
	tlvs := []TLV{
		{0xA1, []byte{0x21}},
		{0xA2, []byte{0x01, mode}},
	}
	if mode == PowerBankModeCustom {
		if custom == nil {
			return Step{}, fmt.Errorf("ff09: powerbank custom mode requires profile parameters")
		}
		if custom.ProfileID < 1 || custom.ProfileID > 254 {
			return Step{}, fmt.Errorf("ff09: profile id %d out of range 1..254", custom.ProfileID)
		}
		if custom.C1Out < 20 || custom.C1Out > 140 || custom.C2Out < 20 || custom.C2Out > 140 {
			return Step{}, fmt.Errorf("ff09: C1/C2 output must be in 20..140W")
		}
		if custom.C1In < 20 || custom.C1In > 80 || custom.C2In < 20 || custom.C2In > 80 {
			return Step{}, fmt.Errorf("ff09: C1/C2 input must be in 20..80W")
		}
		if custom.AOut < 18 || custom.AOut > 22 {
			return Step{}, fmt.Errorf("ff09: USB-A output %d must be in 18..22W", custom.AOut)
		}
		if int(custom.C1Out)+int(custom.C2Out)+int(custom.AOut) > 220 {
			return Step{}, fmt.Errorf("ff09: total custom output exceeds 220W")
		}
		if int(custom.C1In)+int(custom.C2In) > 100 {
			return Step{}, fmt.Errorf("ff09: total custom input exceeds 100W")
		}
		tlvs = append(tlvs, TLV{0xA7, []byte{
			0x04, custom.ProfileID, custom.Flags,
			custom.C1Out, custom.C1In, custom.C2Out, custom.C2In, custom.AOut,
		}})
	}
	tlvs = append(tlvs, TLV{0xFE, EpochBytes(epoch)})
	return newStep(GroupTelemetry, CmdPowerBankMode, tlvs, true, PauseSelect)
}

// PowerBankPomodoroSwitchStep builds 0x0206 A3 (14B, typed 5B FE).
func PowerBankPomodoroSwitchStep(enabled bool, epoch uint32) Step {
	return mustStep(GroupTelemetry, CmdPowerBankPomodoro, []TLV{
		{0xA1, []byte{0x21}},
		{0xA3, []byte{0x01, boolByte(enabled)}},
		{0xFE, append([]byte{0x03}, EpochBytes(epoch)...)},
	}, true)
}

// PowerBankPomodoroDurationStep builds 0x0206 A2 (15B, typed 5B FE).
func PowerBankPomodoroDurationStep(seconds uint16, epoch uint32) (Step, error) {
	if seconds < 60 || seconds > 7200 {
		return Step{}, fmt.Errorf("ff09: pomodoro seconds %d out of range 60..7200", seconds)
	}
	return newStep(GroupTelemetry, CmdPowerBankPomodoro, []TLV{
		{0xA1, []byte{0x21}},
		{0xA2, append([]byte{0x02}, u16le(seconds)...)},
		{0xFE, append([]byte{0x03}, EpochBytes(epoch)...)},
	}, true, PauseSelect)
}

// PowerBankClockSwitchStep builds 0x0207 A2 (clock screensaver ON/OFF).
func PowerBankClockSwitchStep(enabled bool, epoch uint32) Step {
	return singleU8Step(CmdPowerBankClock, 0xA2, boolByte(enabled), epoch)
}

// PowerBankClockStyleStep builds 0x0207 A3+A4 (0=Theme 1, 1=Theme 2, 2=Theme 3).
func PowerBankClockStyleStep(styleIdx uint32, category uint8, epoch uint32) (Step, error) {
	if category == 0 && styleIdx > 2 {
		return Step{}, fmt.Errorf("ff09: standard clock style %d out of range 0..2", styleIdx)
	}
	return newStep(GroupTelemetry, CmdPowerBankClock, []TLV{
		{0xA1, []byte{0x21}},
		{0xA3, []byte{0x01, category}},
		{0xA4, append([]byte{0x04}, u32le(styleIdx)...)},
		{0xFE, EpochBytes(epoch)},
	}, true, PauseSelect)
}

// PowerBankClockCustomTextStep builds 0x0207 A3=1 + A8 to select Custom Display
// and set 1..8 ASCII letters/spaces.
func PowerBankClockCustomTextStep(text string, epoch uint32) (Step, error) {
	if len(text) < 1 || len(text) > 8 {
		return Step{}, fmt.Errorf("ff09: custom display text length %d out of range 1..8", len(text))
	}
	for i := range len(text) {
		ch := text[i]
		if !((ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == ' ') {
			return Step{}, fmt.Errorf("ff09: custom display text accepts ASCII letters and spaces only")
		}
	}
	return newStep(GroupTelemetry, CmdPowerBankClock, []TLV{
		{0xA1, []byte{0x21}},
		{0xA3, []byte{0x01, 0x01}},
		{0xA8, append([]byte{0x04}, text...)},
		{0xFE, EpochBytes(epoch)},
	}, true, PauseSelect)
}

// PowerBankClockEffectiveStep builds 0x0207 A5 (false=self-charging only, true=always).
func PowerBankClockEffectiveStep(always bool, epoch uint32) Step {
	return singleU8Step(CmdPowerBankClock, 0xA5, boolByte(always), epoch)
}

// PowerBankClockFormatStep builds 0x0207 A9 (false=24h, true=12h).
func PowerBankClockFormatStep(use12h bool, epoch uint32) Step {
	return singleU8Step(CmdPowerBankClock, 0xA9, boolByte(use12h), epoch)
}

// PowerBankProtocolMaskStep builds 0x021D (17B, typed 5B FE).
func PowerBankProtocolMaskStep(c1, c2 uint16, epoch uint32) Step {
	buf := make([]byte, 5)
	buf[0] = 0x04
	copy(buf[1:3], u16le(c1))
	copy(buf[3:5], u16le(c2))
	return mustStep(GroupTelemetry, CmdSetProtocolMask, []TLV{
		{0xA1, []byte{0x21}},
		{0xA2, buf},
		{0xFE, append([]byte{0x03}, EpochBytes(epoch)...)},
	}, true)
}

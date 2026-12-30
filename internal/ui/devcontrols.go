package ui

import (
	"fmt"
	"math"
	"math/bits"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/ff09"
	"github.com/LYJW131/anker-prime-desktop/internal/link"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/settings"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

const controlHold = 1500 * time.Millisecond

func isValidClockCustomText(text string) bool {
	if len(text) < 1 || len(text) > 8 {
		return false
	}
	for i := range len(text) {
		ch := text[i]
		if !((ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == ' ') {
			return false
		}
	}
	return true
}

func deviceAutoLockLabels(count int) []string {
	all := []string{locales.Lock30s(), locales.Lock1m(), locales.Lock5m(), locales.Lock30m(), locales.Lock12h()}
	if count > len(all) {
		count = len(all)
	}
	return all[:count]
}

func deviceLanguageLabels(count int) []string {
	if count >= 4 {
		return []string{"English", "中文", "日本語", "Deutsch"}
	}
	return []string{"English", "简体中文"}
}

func (a *App) renderDeviceControlSections(c *ui.Context, d dev, stacked func() bool) {
	disabled := func() bool {
		d.st.Ver.Get()
		return d.st.Status.Phase != link.PhaseConnected
	}

	if d.m.ChargingModes {
		a.renderChargingSection(c, d, stacked, disabled)
	}
	if d.m.DisplayBrightness || d.m.AutoLockCount > 0 || d.m.AlwaysOnActive || d.m.ScreenRotation || d.m.LanguageCount > 0 {
		a.renderDisplaySection(c, d, stacked, disabled)
	}
	if d.m.ClockScreensaver || d.m.Pomodoro {
		a.renderClockAndTimerSection(c, d, stacked, disabled)
	}
	if d.m.ProtocolPorts > 0 {
		a.renderProtocolSection(c, d, stacked, disabled)
	}
}

// --- Section: Charging Mode ------------------------------------------------

func (a *App) renderChargingSection(c *ui.Context, d dev, stacked, disabled func() bool) {
	if d.m.CustomPowerMode {
		a.renderChargerChargingSection(c, d, stacked, disabled)
		return
	}
	a.renderPowerBankChargingSection(c, d, stacked, disabled)
}

func (a *App) renderChargerChargingSection(c *ui.Context, d dev, stacked, disabled func() bool) {
	deviceID := d.ID()
	maxW := int(d.m.RatedW)
	if maxW <= 0 {
		maxW = 160
	}

	readMode := func() int {
		if ch := d.charger(); ch.ChargingMode != nil && *ch.ChargingMode >= 0 && *ch.ChargingMode <= 2 {
			return *ch.ChargingMode
		}
		return 0
	}
	readAlloc := func() int {
		if ch := d.charger(); ch.FixedAllocation != nil && *ch.FixedAllocation >= 0 && *ch.FixedAllocation <= 1 {
			return *ch.FixedAllocation
		}
		return 0
	}

	modeSig := ui.NewSignal(readMode())
	allocSig := ui.NewSignal(readAlloc())
	var modeHold, allocHold time.Time

	c1W, c2W, c3W := float64(65), float64(65), float64(30)
	autoExitInit := false
	if cm := d.charger().CustomMode; cm != nil && (cm.C1W > 0 || cm.C2W > 0 || cm.C3W > 0) {
		c1W, c2W, c3W = float64(max(15, cm.C1W)), float64(max(15, cm.C2W)), float64(max(15, cm.C3W))
		autoExitInit = cm.AutoExit
	}
	c1Sig := ui.NewSignal(c1W)
	c2Sig := ui.NewSignal(c2W)
	c3Sig := ui.NewSignal(c3W)
	autoExitSig := ui.NewSignal(autoExitInit)
	customEdited := false

	ui.Watch(func() uint64 { return d.st.Ver.Get() }, func(_, _ uint64) {
		now := a.nowOf(c)
		ch := d.charger()
		if ch.ChargingMode != nil {
			want := *ch.ChargingMode
			if want >= 0 && want <= 2 {
				if modeSig.Peek() == want {
					modeHold = time.Time{}
				} else if !now.Before(modeHold) && modeSig.Peek() != 2 {
					// Preserve expanded Custom draft editor while user is configuring before Apply.
					modeSig.Set(want)
				}
			}
		}
		if ch.FixedAllocation != nil {
			want := *ch.FixedAllocation
			if want >= 0 && want <= 1 {
				if allocSig.Peek() == want {
					allocHold = time.Time{}
				} else if !now.Before(allocHold) {
					allocSig.Set(want)
				}
			}
		}
		if cm := ch.CustomMode; cm != nil && !customEdited && (cm.C1W > 0 || cm.C2W > 0 || cm.C3W > 0) {
			if float64(cm.C1W) >= 15 {
				c1Sig.Set(float64(cm.C1W))
			}
			if float64(cm.C2W) >= 15 {
				c2Sig.Set(float64(cm.C2W))
			}
			if float64(cm.C3W) >= 15 {
				c3Sig.Set(float64(cm.C3W))
			}
			autoExitSig.Set(cm.AutoExit)
		}
	})

	uikit.SettingsSection(locales.DevCharging(), func() {
		uikit.SettingsRow(locales.DevChargingMode(), "", stacked, func() {
			uikit.SegmentedDisabled(
				modeSig,
				[]string{locales.ModeAI2(), locales.ModeStandard(), locales.ModeCustom()},
				locales.DevChargingMode(),
				disabled,
				func(idx int) {
					modeHold = a.nowOf(c).Add(controlHold)
					if idx == 0 || idx == 1 {
						if a.Dev != nil {
							a.Dev.SetChargerMode(deviceID, uint8(idx), nil)
						}
					}
				},
			)
		})

		// Contextual Standard-mode fixed allocation preset.
		ui.Show(func() bool { return modeSig.Get() == 1 }, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				uikit.RevealPhases,
				ui.Animate(&uikit.RevealTransition),
			).Children(func() {
				uikit.SettingsDivider()
				uikit.SettingsRow(locales.DevPowerPriority(), "", stacked, func() {
					uikit.SegmentedDisabled(
						allocSig,
						[]string{locales.AllocC1Priority(), locales.AllocDualLaptop()},
						locales.DevPowerPriority(),
						disabled,
						func(idx int) {
							allocHold = a.nowOf(c).Add(controlHold)
							if a.Dev != nil {
								a.Dev.SetChargerFixedAlloc(deviceID, uint8(idx))
							}
						},
					)
				})
			})
		})

		// Contextual Custom-mode inline per-port watt budget editor (no nested box, U-01).
		ui.Show(func() bool { return modeSig.Get() == 2 }, func() {
			ui.Column().Style(
				s.Width(s.Fill),
				uikit.RevealPhases,
				ui.Animate(&uikit.RevealTransition),
			).Children(func() {
				uikit.SettingsDivider()
				ui.Column().Style(s.Width(s.Fill), s.Padding(12, theme.PadCard), s.Gap(10)).Children(func() {
					renderWattSliderRow(portHeading("C1"), c1Sig, 15, 140, 5, stacked, disabled, func() { customEdited = true })
					renderWattSliderRow(portHeading("C2"), c2Sig, 15, 140, 5, stacked, disabled, func() { customEdited = true })
					renderWattSliderRow(portHeading("C3"), c3Sig, 15, 140, 5, stacked, disabled, func() { customEdited = true })

					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.PaddingTop(2)).Children(func() {
						ui.Text(locales.DevAutoExit()).Style(uikit.StRowTitle)
						uikit.Toggle(autoExitSig, "", func(bool) { customEdited = true }).
							Label(locales.DevAutoExit()).
							Disabled(disabled)
					})

					sumWatts := func() int {
						return int(math.Round(c1Sig.Get())) + int(math.Round(c2Sig.Get())) + int(math.Round(c3Sig.Get()))
					}
					overBudget := func() bool { return sumWatts() > maxW }

					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.PaddingTop(4)).Children(func() {
						ui.Text(func() string {
							return locales.CustomTotal(sumWatts(), maxW)
						}).Style(
							theme.StMono,
							s.FontSize(12.5),
							s.FontWeight(theme.WeightMedium),
							s.TextColor(func() s.Color {
								if overBudget() {
									return theme.Ink.Danger
								}
								return theme.Ink.TextSecondary
							}),
							s.SingleLine(true),
						)
						ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Show(func() bool {
								d.st.Ver.Get()
								return d.charger().CustomModeSlot != nil
							}, func() {
								uikit.Button(locales.CustomDelete(), uikit.BtnDanger, nil, func() {
									slot := uint8(1)
									if s := d.charger().CustomModeSlot; s != nil && *s >= 1 && *s <= 254 {
										slot = uint8(*s)
									}
									modeHold = a.nowOf(c).Add(controlHold)
									modeSig.Set(0)
									customEdited = false
									if a.Dev != nil {
										a.Dev.DeleteChargerCustomMode(deviceID, slot)
									}
								}).Disabled(disabled)
							})
							uikit.Button(locales.CustomApply(), uikit.BtnPrimary, nil, func() {
								slot := uint8(1)
								if s := d.charger().CustomModeSlot; s != nil && *s >= 1 && *s <= 254 {
									slot = uint8(*s)
								}
								modeHold = a.nowOf(c).Add(controlHold)
								customEdited = false
								if a.Dev != nil {
									a.Dev.SetChargerMode(deviceID, ff09.ChargerModeCustom, &device.CustomModeParams{
										ProfileID: slot,
										AutoExit:  autoExitSig.Peek(),
										C1Watts:   uint8(math.Round(c1Sig.Peek())),
										C2Watts:   uint8(math.Round(c2Sig.Peek())),
										C3Watts:   uint8(math.Round(c3Sig.Peek())),
									})
								}
							}).Disabled(func() bool { return disabled() || overBudget() })
						})
					})
				})
			})
		})
	})
}

func (a *App) renderPowerBankChargingSection(c *ui.Context, d dev, stacked, disabled func() bool) {
	deviceID := d.ID()
	hasCustom := d.m.BidirectionalCustomMode

	wireToIdx := func(m int) int {
		switch m {
		case int(ff09.PowerBankModeLongevity):
			return 1
		case int(ff09.PowerBankModeCustom):
			if hasCustom {
				return 2
			}
			return 0
		default:
			return 0
		}
	}
	readModeIdx := func() int {
		if pb := d.bank(); pb.ChargingMode != nil {
			return wireToIdx(*pb.ChargingMode)
		}
		return 0
	}

	modeSig := ui.NewSignal(readModeIdx())
	var modeHold time.Time

	def := settings.PowerBankCustom{C1OutW: 100, C1InW: 60, C2OutW: 100, C2InW: 40, AOutW: 20}
	if d.set.CustomPowerBank != nil {
		def = *d.set.CustomPowerBank
	}
	c1Out := ui.NewSignal(float64(max(20, int(def.C1OutW))))
	c2Out := ui.NewSignal(float64(max(20, int(def.C2OutW))))
	aOut := ui.NewSignal(float64(max(18, int(def.AOutW))))
	c1In := ui.NewSignal(float64(max(20, int(def.C1InW))))
	c2In := ui.NewSignal(float64(max(20, int(def.C2InW))))

	ui.Watch(func() uint64 { return d.st.Ver.Get() }, func(_, _ uint64) {
		pb := d.bank()
		if pb.ChargingMode == nil {
			return
		}
		want := wireToIdx(*pb.ChargingMode)
		if modeSig.Peek() == want {
			modeHold = time.Time{}
			return
		}
		if !a.nowOf(c).Before(modeHold) && modeSig.Peek() != 2 {
			modeSig.Set(want)
		}
	})

	labels := []string{locales.ModeSmart(), locales.ModeLongevity()}
	if hasCustom {
		labels = append(labels, locales.ModeCustom())
	}

	uikit.SettingsSection(locales.DevCharging(), func() {
		uikit.SettingsRow(locales.DevChargingMode(), "", stacked, func() {
			uikit.SegmentedDisabled(modeSig, labels, locales.DevChargingMode(), disabled, func(idx int) {
				modeHold = a.nowOf(c).Add(controlHold)
				if a.Dev == nil {
					return
				}
				switch idx {
				case 0:
					a.Dev.SetPowerBankMode(deviceID, ff09.PowerBankModeSmart, nil)
				case 1:
					a.Dev.SetPowerBankMode(deviceID, ff09.PowerBankModeLongevity, nil)
				}
			})
		})

		if hasCustom {
			ui.Show(func() bool { return modeSig.Get() == 2 }, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					uikit.RevealPhases,
					ui.Animate(&uikit.RevealTransition),
				).Children(func() {
					uikit.SettingsDivider()
					ui.Column().Style(s.Width(s.Fill), s.Padding(12, theme.PadCard), s.Gap(10)).Children(func() {
						renderWattSliderRow(locales.PortOutputLabel(portHeading("C1")), c1Out, 20, 140, 5, stacked, disabled, nil)
						renderWattSliderRow(locales.PortOutputLabel(portHeading("C2")), c2Out, 20, 140, 5, stacked, disabled, nil)
						renderWattSliderRow(locales.PortOutputLabel(portHeading("A")), aOut, 18, 22, 1, stacked, disabled, nil)
						renderWattSliderRow(locales.PortInputLabel(portHeading("C1")), c1In, 20, 80, 5, stacked, disabled, nil)
						renderWattSliderRow(locales.PortInputLabel(portHeading("C2")), c2In, 20, 80, 5, stacked, disabled, nil)

						outSum := func() int {
							return int(math.Round(c1Out.Get())) + int(math.Round(c2Out.Get())) + int(math.Round(aOut.Get()))
						}
						inSum := func() int {
							return int(math.Round(c1In.Get())) + int(math.Round(c2In.Get()))
						}
						over := func() bool { return outSum() > 220 || inSum() > 100 }

						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.PaddingTop(4)).Children(func() {
							ui.Text(func() string {
								return locales.CustomOutputBudget(outSum(), 220) + "  ·  " + locales.CustomInputBudget(inSum(), 100)
							}).Style(
								theme.StMono,
								s.FontSize(12),
								s.FontWeight(theme.WeightMedium),
								s.TextColor(func() s.Color {
									if over() {
										return theme.Ink.Danger
									}
									return theme.Ink.TextSecondary
								}),
								s.SingleLine(true),
							)
							uikit.Button(locales.CustomApply(), uikit.BtnPrimary, nil, func() {
								cfg := settings.PowerBankCustom{
									C1OutW: uint8(math.Round(c1Out.Peek())),
									C1InW:  uint8(math.Round(c1In.Peek())),
									C2OutW: uint8(math.Round(c2Out.Peek())),
									C2InW:  uint8(math.Round(c2In.Peek())),
									AOutW:  uint8(math.Round(aOut.Peek())),
								}
								a.apply(func(n *settings.Settings) {
									if sd, ok := n.Device(deviceID); ok {
										cp := cfg
										sd.CustomPowerBank = &cp
									}
								})
								modeHold = a.nowOf(c).Add(controlHold)
								if a.Dev != nil {
									a.Dev.SetPowerBankMode(deviceID, ff09.PowerBankModeCustom, &device.PowerBankCustomModeParams{
										ProfileID: 1,
										C1OutW:    cfg.C1OutW,
										C1InW:     cfg.C1InW,
										C2OutW:    cfg.C2OutW,
										C2InW:     cfg.C2InW,
										AOutW:     cfg.AOutW,
									})
								}
							}).Disabled(func() bool { return disabled() || over() })
						})
					})
				})
			})
		}
	})
}

func renderWattSliderRow(
	label string,
	val *ui.Signal[float64],
	lo, hi, step float64,
	stacked, disabled func() bool,
	onEdit func(),
) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
		ui.Text(label).Style(
			uikit.StRowTitle,
			s.SingleLine(true),
			s.NoShrink(true),
		)
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			sl := ui.Slider(val, lo, hi).
				Label(label).
				Disabled(disabled).
				OnChange(func() {
					if step > 0 {
						snapped := lo + math.Round((val.Peek()-lo)/step)*step
						snapped = min(max(snapped, lo), hi)
						if math.Abs(val.Peek()-snapped) > 1e-6 {
							val.Set(snapped)
						}
					}
					if onEdit != nil {
						onEdit()
					}
				}).
				Style(s.Width(func() s.Length {
					if stacked() {
						return s.Px(140)
					}
					return s.Px(200)
				}))
			_ = sl
			ui.Text(func() string {
				return fmt.Sprintf("%d W", int(math.Round(val.Get())))
			}).Style(
				theme.StMono,
				s.FontSize(12.5),
				s.FontWeight(theme.WeightMedium),
				s.TextColor(theme.Ink.Text),
				s.TextAlign(s.End),
				s.Width(48),
				s.NoShrink(true),
			)
		})
	})
}

// --- Section: Display & Language -------------------------------------------

func (a *App) renderDisplaySection(c *ui.Context, d dev, stacked, disabled func() bool) {
	deviceID := d.ID()
	isBank := d.m.Family == model.FamilyPowerBank

	readBrightness := func() float64 {
		var p *int
		if isBank {
			p = d.bank().ScreenBrightness
		} else {
			p = d.charger().ScreenBrightness
		}
		if p != nil {
			return float64(min(max(*p, 0), 100))
		}
		return 100
	}
	readAutoLock := func() int {
		var p *int
		if isBank {
			p = d.bank().AutoLockIndex
		} else {
			p = d.charger().AutoLockIndex
		}
		if p != nil && *p >= 0 && *p < d.m.AutoLockCount {
			return *p
		}
		return 0
	}
	readLang := func() int {
		var p *int
		if isBank {
			p = d.bank().Language
		} else {
			p = d.charger().Language
		}
		if p != nil && *p >= 0 && *p < d.m.LanguageCount {
			return *p
		}
		return 0
	}
	readAlwaysOn := func() bool {
		if p := d.bank().AlwaysOnActive; p != nil {
			return *p
		}
		return true
	}
	readAutoRotate := func() bool {
		if p := d.charger().AutoRotate; p != nil {
			return *p
		}
		return true
	}
	readOrient := func() int {
		if p := d.charger().ScreenOrientation; p != nil && *p >= 0 && *p <= 3 {
			return *p
		}
		return 0
	}

	brightSig := ui.NewSignal(readBrightness())
	lockSig := ui.NewSignal(readAutoLock())
	lockStrSig := ui.NewSignal(fmt.Sprint(lockSig.Peek()))
	alwaysOnSig := ui.NewSignal(readAlwaysOn())
	autoRotSig := ui.NewSignal(readAutoRotate())
	orientSig := ui.NewSignal(readOrient())
	langSig := ui.NewSignal(readLang())

	var brightHold, lockHold, alwaysHold, rotHold, orientHold, langHold time.Time
	var brightDebounce func()
	ui.OnCleanup(func() {
		if brightDebounce != nil {
			brightDebounce()
			brightDebounce = nil
		}
	})

	ui.Watch(func() uint64 { return d.st.Ver.Get() }, func(_, _ uint64) {
		now := a.nowOf(c)
		if d.m.DisplayBrightness {
			want := readBrightness()
			if math.Abs(brightSig.Peek()-want) < 0.5 {
				brightHold = time.Time{}
			} else if !now.Before(brightHold) {
				brightSig.Set(want)
			}
		}
		if d.m.AutoLockCount > 0 {
			want := readAutoLock()
			if lockSig.Peek() == want {
				lockHold = time.Time{}
			} else if !now.Before(lockHold) {
				lockSig.Set(want)
				lockStrSig.Set(fmt.Sprint(want))
			}
		}
		if d.m.AlwaysOnActive && d.bank().AlwaysOnActive != nil {
			want := *d.bank().AlwaysOnActive
			if alwaysOnSig.Peek() == want {
				alwaysHold = time.Time{}
			} else if !now.Before(alwaysHold) {
				alwaysOnSig.Set(want)
			}
		}
		if d.m.ScreenRotation {
			if p := d.charger().AutoRotate; p != nil {
				if autoRotSig.Peek() == *p {
					rotHold = time.Time{}
				} else if !now.Before(rotHold) {
					autoRotSig.Set(*p)
				}
			}
			if p := d.charger().ScreenOrientation; p != nil && *p >= 0 && *p <= 3 {
				if orientSig.Peek() == *p {
					orientHold = time.Time{}
				} else if !now.Before(orientHold) {
					orientSig.Set(*p)
				}
			}
		}
		if d.m.LanguageCount > 0 {
			want := readLang()
			if langSig.Peek() == want {
				langHold = time.Time{}
			} else if !now.Before(langHold) {
				langSig.Set(want)
			}
		}
	})

	uikit.SettingsSection(locales.DevDisplay(), func() {
		first := true
		nextRow := func() {
			if !first {
				uikit.SettingsDivider()
			}
			first = false
		}

		if d.m.DisplayBrightness {
			nextRow()
			uikit.SettingsRow(locales.FactBrightness(), "", stacked, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Slider(brightSig, 0, 100).
						Label(locales.FactBrightness()).
						Disabled(disabled).
						OnChange(func() {
							pct := int(math.Round(brightSig.Peek()))
							if math.Abs(brightSig.Peek()-float64(pct)) > 1e-6 {
								brightSig.Set(float64(pct))
							}
							brightHold = a.nowOf(c).Add(controlHold)
							if brightDebounce != nil {
								brightDebounce()
								brightDebounce = nil
							}
							commit := func() {
								if a.Dev != nil {
									a.Dev.SetBrightness(deviceID, pct)
								}
							}
							if c != nil {
								brightDebounce = c.After(150*time.Millisecond, commit)
							} else {
								commit()
							}
						}).
						Style(s.Width(180))
					ui.Text(func() string {
						return fmt.Sprintf("%d%%", int(math.Round(brightSig.Get())))
					}).Style(
						theme.StMono,
						s.FontSize(12.5),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.Text),
						s.TextAlign(s.End),
						s.Width(42),
						s.NoShrink(true),
					)
				})
			})
		}

		if d.m.AutoLockCount > 0 {
			nextRow()
			labels := deviceAutoLockLabels(d.m.AutoLockCount)
			opts := make([]string, len(labels))
			for i := range labels {
				opts[i] = fmt.Sprint(i)
			}
			uikit.SettingsRow(locales.DevAutoLock(), "", stacked, func() {
				ui.Show(stacked, func() {
					ui.SelectNamed(lockStrSig, opts, func(v string) string {
						for i, o := range opts {
							if o == v {
								return labels[i]
							}
						}
						return v
					}).Label(locales.DevAutoLock()).Disabled(disabled).OnChange(func() {
						val := lockStrSig.Peek()
						for i, o := range opts {
							if o == val {
								lockSig.Set(i)
								lockHold = a.nowOf(c).Add(controlHold)
								if a.Dev != nil {
									a.Dev.SetAutoLock(deviceID, i)
								}
								break
							}
						}
					})
				}, func() {
					uikit.SegmentedDisabled(lockSig, labels, locales.DevAutoLock(), disabled, func(idx int) {
						lockStrSig.Set(fmt.Sprint(idx))
						lockHold = a.nowOf(c).Add(controlHold)
						if a.Dev != nil {
							a.Dev.SetAutoLock(deviceID, idx)
						}
					})
				})
			})
		}

		if d.m.AlwaysOnActive {
			nextRow()
			uikit.SettingsRow(locales.DevAlwaysOnActive(), "", stacked, func() {
				uikit.Toggle(alwaysOnSig, "", func(on bool) {
					alwaysHold = a.nowOf(c).Add(controlHold)
					if a.Dev != nil {
						a.Dev.SetAlwaysOnActive(deviceID, on)
					}
				}).Label(locales.DevAlwaysOnActive()).Disabled(disabled)
			})
		}

		if d.m.ScreenRotation {
			nextRow()
			uikit.SettingsRow(locales.DevAutoRotate(), "", stacked, func() {
				uikit.Toggle(autoRotSig, "", func(on bool) {
					rotHold = a.nowOf(c).Add(controlHold)
					if a.Dev != nil {
						a.Dev.SetAutoRotate(deviceID, on)
					}
				}).Label(locales.DevAutoRotate()).Disabled(disabled)
			})

			nextRow()
			uikit.SettingsRow(locales.DevOrientation(), "", stacked, func() {
				uikit.SegmentedDisabled(
					orientSig,
					[]string{locales.OrientUp(), locales.OrientLeft(), locales.OrientDown(), locales.OrientRight()},
					locales.DevOrientation(),
					disabled,
					func(idx int) {
						orientHold = a.nowOf(c).Add(controlHold)
						// Selecting a manual orientation turns auto-rotate off automatically (U-06).
						if autoRotSig.Peek() {
							autoRotSig.Set(false)
							rotHold = a.nowOf(c).Add(controlHold)
							if a.Dev != nil {
								a.Dev.SetAutoRotate(deviceID, false)
							}
						}
						if a.Dev != nil {
							a.Dev.SetScreenOrientation(deviceID, uint8(idx))
						}
					},
				)
			})
		}

		if d.m.LanguageCount > 0 {
			nextRow()
			uikit.SettingsRow(locales.DevLanguage(), "", stacked, func() {
				uikit.SegmentedDisabled(
					langSig,
					deviceLanguageLabels(d.m.LanguageCount),
					locales.DevLanguage(),
					disabled,
					func(idx int) {
						// ESP32 reloads language assets over ~4.5s on A2687 before echoing.
						langHold = a.nowOf(c).Add(6 * time.Second)
						if a.Dev != nil {
							a.Dev.SetLanguage(deviceID, idx)
						}
					},
				)
			})
		}
	})
}

// --- Section: Clock Screensaver & Pomodoro Timer (Power Bank) --------------

func (a *App) renderClockAndTimerSection(c *ui.Context, d dev, stacked, disabled func() bool) {
	uikit.SettingsSection(locales.DevClockTimer(), func() {
		if d.m.ClockScreensaver {
			a.renderClockRows(c, d, stacked, disabled)
		}
		if d.m.ClockScreensaver && d.m.Pomodoro {
			uikit.SettingsDivider()
		}
		if d.m.Pomodoro {
			a.renderPomodoroRows(c, d, stacked, disabled)
		}
	})
}

func (a *App) renderClockRows(c *ui.Context, d dev, stacked, disabled func() bool) {
	deviceID := d.ID()

	readOn := func() bool {
		if p := d.bank().ClockEnabled; p != nil {
			return *p
		}
		return true
	}
	readStyleIdx := func() int {
		pb := d.bank()
		if d.m.ClockCustomText && pb.ClockCustom != nil && *pb.ClockCustom {
			return 3
		}
		if pb.ClockStyle != nil && *pb.ClockStyle >= 0 && *pb.ClockStyle <= 2 {
			return *pb.ClockStyle
		}
		return 0
	}
	readFormatIdx := func() int {
		if p := d.bank().ClockFormat12h; p != nil && *p {
			return 1
		}
		return 0
	}
	readAlwaysIdx := func() int {
		if p := d.bank().ClockAlways; p != nil && *p {
			return 1
		}
		return 0
	}
	readCustomText := func() string {
		if p := d.bank().ClockCustomText; p != nil {
			return *p
		}
		return ""
	}

	onSig := ui.NewSignal(readOn())
	styleSig := ui.NewSignal(readStyleIdx())
	formatSig := ui.NewSignal(readFormatIdx())
	alwaysSig := ui.NewSignal(readAlwaysIdx())
	textDraft := ui.NewSignal(readCustomText())
	var onHold, styleHold, formatHold, alwaysHold time.Time
	textEdited := false

	ui.Watch(func() uint64 { return d.st.Ver.Get() }, func(_, _ uint64) {
		now := a.nowOf(c)
		pb := d.bank()
		if pb.ClockEnabled != nil {
			if onSig.Peek() == *pb.ClockEnabled {
				onHold = time.Time{}
			} else if !now.Before(onHold) {
				onSig.Set(*pb.ClockEnabled)
			}
		}
		if pb.ClockStyle != nil || pb.ClockCustom != nil {
			want := readStyleIdx()
			if styleSig.Peek() == want {
				styleHold = time.Time{}
			} else if !now.Before(styleHold) && styleSig.Peek() != 3 {
				styleSig.Set(want)
			}
		}
		if pb.ClockFormat12h != nil {
			want := readFormatIdx()
			if formatSig.Peek() == want {
				formatHold = time.Time{}
			} else if !now.Before(formatHold) {
				formatSig.Set(want)
			}
		}
		if pb.ClockAlways != nil {
			want := readAlwaysIdx()
			if alwaysSig.Peek() == want {
				alwaysHold = time.Time{}
			} else if !now.Before(alwaysHold) {
				alwaysSig.Set(want)
			}
		}
		if pb.ClockCustomText != nil && !textEdited && textDraft.Peek() != *pb.ClockCustomText {
			textDraft.Set(*pb.ClockCustomText)
		}
	})

	applyCustomText := func() {
		txt := textDraft.Peek()
		if !isValidClockCustomText(txt) || disabled() || a.Dev == nil {
			return
		}
		styleHold = a.nowOf(c).Add(controlHold)
		textEdited = false
		a.Dev.SetClockCustomText(deviceID, txt)
	}

	styleLabels := []string{locales.ClockTheme1(), locales.ClockTheme2(), locales.ClockTheme3()}
	if d.m.ClockCustomText {
		styleLabels = append(styleLabels, locales.ClockCustom())
	}

	uikit.SettingsRow(locales.DevClock(), "", stacked, func() {
		uikit.Toggle(onSig, "", func(on bool) {
			onHold = a.nowOf(c).Add(controlHold)
			if a.Dev != nil {
				a.Dev.SetClockEnabled(deviceID, on)
			}
		}).Label(locales.DevClock()).Disabled(disabled)
	})

	ui.Show(onSig.Get, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			uikit.RevealPhases,
			ui.Animate(&uikit.RevealTransition),
		).Children(func() {
			uikit.SettingsDivider()
			uikit.SettingsRow(locales.ClockStyle(), "", stacked, func() {
				uikit.SegmentedDisabled(styleSig, styleLabels, locales.ClockStyle(), disabled, func(idx int) {
					styleHold = a.nowOf(c).Add(controlHold)
					if a.Dev == nil {
						return
					}
					if idx <= 2 {
						a.Dev.SetClockStyle(deviceID, uint32(idx))
					} else if txt := textDraft.Peek(); isValidClockCustomText(txt) {
						a.Dev.SetClockCustomText(deviceID, txt)
					}
				})
			})

			if d.m.ClockCustomText {
				ui.Show(func() bool { return styleSig.Get() == 3 }, func() {
					ui.Column().Style(
						s.Width(s.Fill),
						uikit.RevealPhases,
						ui.Animate(&uikit.RevealTransition),
					).Children(func() {
						uikit.SettingsDivider()
						uikit.SettingsRow(locales.ClockCustomText(), locales.ClockCustomHelp(), stacked, func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
								in := uikit.TextField(
									textDraft,
									locales.ClockCustomPlaceholder(),
									applyCustomText,
									s.Width(150),
								)
								in.Label(locales.ClockCustomText()).Disabled(disabled)
								in.OnChange(func() {
									textEdited = true
									cur := textDraft.Peek()
									if len(cur) > 8 {
										textDraft.Set(cur[:8])
									}
								})
								uikit.Button(locales.CustomApply(), uikit.BtnPrimary, nil, applyCustomText).
									Disabled(func() bool {
										return disabled() || !isValidClockCustomText(textDraft.Get())
									}).
									Style(s.Height(34))
							})
						})
					})
				})
			}

			uikit.SettingsDivider()
			uikit.SettingsRow(locales.ClockFormat(), "", stacked, func() {
				uikit.SegmentedDisabled(
					formatSig,
					[]string{locales.Clock24h(), locales.Clock12h()},
					locales.ClockFormat(),
					disabled,
					func(idx int) {
						formatHold = a.nowOf(c).Add(controlHold)
						if a.Dev != nil {
							a.Dev.SetClockFormat12h(deviceID, idx == 1)
						}
					},
				)
			})

			uikit.SettingsDivider()
			uikit.SettingsRow(locales.ClockEffective(), "", stacked, func() {
				uikit.SegmentedDisabled(
					alwaysSig,
					[]string{locales.ClockSelfCharge(), locales.ClockAlways()},
					locales.ClockEffective(),
					disabled,
					func(idx int) {
						alwaysHold = a.nowOf(c).Add(controlHold)
						if a.Dev != nil {
							a.Dev.SetClockAlways(deviceID, idx == 1)
						}
					},
				)
			})
		})
	})
}

// --- Pomodoro Rows (Power Bank) --------------------------------------------

func (a *App) renderPomodoroRows(c *ui.Context, d dev, stacked, disabled func() bool) {
	deviceID := d.ID()

	readOn := func() bool {
		if p := d.bank().PomodoroEnabled; p != nil {
			return *p
		}
		return false
	}
	readMins := func() float64 {
		if p := d.bank().PomodoroSeconds; p != nil && *p >= 300 {
			m := float64(*p) / 60.0
			return min(max(math.Round(m/5)*5, 5), 120)
		}
		return 25
	}

	onSig := ui.NewSignal(readOn())
	minSig := ui.NewSignal(readMins())
	var onHold, minHold time.Time
	var minDebounce func()
	ui.OnCleanup(func() {
		if minDebounce != nil {
			minDebounce()
			minDebounce = nil
		}
	})

	ui.Watch(func() uint64 { return d.st.Ver.Get() }, func(_, _ uint64) {
		now := a.nowOf(c)
		pb := d.bank()
		if pb.PomodoroEnabled != nil {
			if onSig.Peek() == *pb.PomodoroEnabled {
				onHold = time.Time{}
			} else if !now.Before(onHold) {
				onSig.Set(*pb.PomodoroEnabled)
			}
		}
		if pb.PomodoroSeconds != nil {
			want := readMins()
			if math.Abs(minSig.Peek()-want) < 0.5 {
				minHold = time.Time{}
			} else if !now.Before(minHold) {
				minSig.Set(want)
			}
		}
	})

	uikit.SettingsRow(locales.DevPomodoro(), "", stacked, func() {
		uikit.Toggle(onSig, "", func(on bool) {
			onHold = a.nowOf(c).Add(controlHold)
			if a.Dev != nil {
				a.Dev.SetPomodoroEnabled(deviceID, on)
			}
		}).Label(locales.DevPomodoro()).Disabled(disabled)
	})

	ui.Show(onSig.Get, func() {
		ui.Column().Style(
			s.Width(s.Fill),
			uikit.RevealPhases,
			ui.Animate(&uikit.RevealTransition),
		).Children(func() {
			uikit.SettingsDivider()
			uikit.SettingsRow(locales.PomoDuration(), "", stacked, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Slider(minSig, 5, 120).
						Label(locales.PomoDuration()).
						Disabled(disabled).
						OnChange(func() {
							mins := int(min(max(math.Round(minSig.Peek()/5)*5, 5), 120))
							if math.Abs(minSig.Peek()-float64(mins)) > 1e-6 {
								minSig.Set(float64(mins))
							}
							minHold = a.nowOf(c).Add(controlHold)
							if minDebounce != nil {
								minDebounce()
								minDebounce = nil
							}
							commit := func() {
								if a.Dev != nil {
									a.Dev.SetPomodoroSeconds(deviceID, uint16(mins*60))
								}
							}
							if c != nil {
								minDebounce = c.After(150*time.Millisecond, commit)
							} else {
								commit()
							}
						}).
						Style(s.Width(180))
					ui.Text(func() string {
						return locales.PomoMinutes(int(math.Round(minSig.Get())))
					}).Style(
						theme.StMono,
						s.FontSize(12.5),
						s.FontWeight(theme.WeightMedium),
						s.TextColor(theme.Ink.Text),
						s.TextAlign(s.End),
						s.Width(64),
						s.NoShrink(true),
					)
				})
			})
		})
	})
}

// --- Section: Charging Protocols (0x021D) ----------------------------------

type protoItem struct {
	bit   uint16
	label func() string
}

func supportedProtocols(bitsMask uint16) []protoItem {
	all := []protoItem{
		{ff09.ProtoUFCS, func() string { return "UFCS" }},
		{ff09.ProtoSCP, func() string { return "SCP" }},
		{ff09.ProtoPD12V, locales.ProtoPD12V},
		{ff09.ProtoPPS5_11V, locales.ProtoPPS511},
		{ff09.ProtoPPS5_16V, locales.ProtoPPS516},
		{ff09.ProtoPPS4_5_21, locales.ProtoPPS4521},
	}
	out := make([]protoItem, 0, len(all))
	for _, it := range all {
		if bitsMask&it.bit != 0 {
			out = append(out, it)
		}
	}
	return out
}

const pdPPSGroupMask uint16 = ff09.ProtoPD12V | ff09.ProtoPPS5_11V | ff09.ProtoPPS5_16V | ff09.ProtoPPS4_5_21

func (a *App) renderProtocolSection(c *ui.Context, d dev, stacked, disabled func() bool) {
	deviceID := d.ID()
	nPorts := d.m.ProtocolPorts
	items := supportedProtocols(d.m.ProtocolBits)
	hasPPSCap := d.m.ProtocolBits&pdPPSGroupMask == pdPPSGroupMask

	savedMasks := func() []uint16 {
		out := make([]uint16, nPorts)
		for i := range nPorts {
			out[i] = d.m.DefaultProtocolMask
		}
		if cur, ok := a.device(deviceID); ok && len(cur.set.ProtocolMasks) == nPorts {
			for i := range nPorts {
				out[i] = cur.set.ProtocolMasks[i] & d.m.ProtocolBits
			}
		}
		return out
	}

	draft := savedMasks()
	draftVer := ui.NewSignal[uint64](0)
	portSig := ui.NewSignal(0)

	portLabels := make([]string, nPorts)
	for i := range nPorts {
		if i < len(d.m.Ports) {
			portLabels[i] = portHeading(d.m.Ports[i])
		} else {
			portLabels[i] = fmt.Sprintf("USB-C%d", i+1)
		}
	}

	isDirty := func() bool {
		a.Store.SettingsVer.Get()
		draftVer.Get()
		return !slices.Equal(draft, savedMasks())
	}

	// Keep per-protocol toggle signals synced to whichever port tab is selected.
	sigs := make([]*ui.Signal[bool], len(items))
	for i, it := range items {
		sigs[i] = ui.NewSignal(draft[0]&it.bit != 0)
	}
	syncToggles := func(portIdx int) {
		if portIdx < 0 || portIdx >= len(draft) {
			return
		}
		m := draft[portIdx]
		for i, it := range items {
			want := m&it.bit != 0
			if sigs[i].Peek() != want {
				sigs[i].Set(want)
			}
		}
	}

	uikit.SettingsSection(locales.DevProtocols(), func() {
		uikit.SettingsRow(locales.ProtoPort(), "", stacked, func() {
			uikit.SegmentedDisabled(portSig, portLabels, locales.ProtoPort(), disabled, func(idx int) {
				syncToggles(idx)
			})
		})

		uikit.SettingsDivider()

		// Compact 2-column grid of protocol toggles (1-column on stacked narrow viewports).
		ui.Box().Style(
			s.Width(s.Fill),
			s.Padding(12, theme.PadCard),
			s.Columns(func() s.TrackList {
				if stacked() {
					return s.Repeat(1, s.Fr(1))
				}
				return s.Repeat(2, s.Fr(1))
			}),
			s.GapX(40),
			s.GapY(8),
		).Children(func() {
			for i, it := range items {
				idx := i
				bit := it.bit
				name := it.label()
				bitDisabled := func() bool {
					if disabled() {
						return true
					}
					if !hasPPSCap || bit&pdPPSGroupMask == 0 {
						return false
					}
					draftVer.Get()
					p := portSig.Get()
					if p < 0 || p >= len(draft) {
						return false
					}
					// Firmware allows at most 3 of the 4 {PD 12V, 3x PPS} bits enabled at once.
					if draft[p]&bit != 0 {
						return false
					}
					return bits.OnesCount16(draft[p]&pdPPSGroupMask) >= 3
				}

				ui.Row().Style(
					s.Width(s.Fill),
					s.Height(34),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.Gap(10),
				).Children(func() {
					ui.Text(name).Style(
						uikit.StRowTitle,
						s.SingleLine(true),
						s.Opacity(func() float32 {
							if bitDisabled() {
								return 0.48
							}
							return 1
						}),
					)
					uikit.Toggle(sigs[idx], "", func(on bool) {
						p := portSig.Peek()
						if p < 0 || p >= len(draft) {
							return
						}
						if on {
							if hasPPSCap && bit&pdPPSGroupMask != 0 && bits.OnesCount16(draft[p]&pdPPSGroupMask) >= 3 {
								sigs[idx].Set(false)
								return
							}
							draft[p] |= bit
						} else {
							draft[p] &^= bit
						}
						draftVer.Set(draftVer.Peek() + 1)
					}).Label(func() string {
						p := portSig.Get()
						if p >= 0 && p < len(portLabels) {
							return portLabels[p] + " " + name
						}
						return name
					}).Disabled(bitDisabled)
				})
			}
		})

		uikit.SettingsDivider()
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(12, theme.PadCard),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Gap(12),
		).Children(func() {
			if hasPPSCap {
				ui.Text(locales.ProtoPPSLimit()).Style(
					uikit.StHelpText,
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.Grow(1),
					s.Shrink(1),
					s.MinWidth(0),
				)
			} else {
				ui.Box().Style(s.Grow(1))
			}
			uikit.Button(locales.ProtoApply(), uikit.BtnPrimary, nil, func() {
				out := slices.Clone(draft)
				a.apply(func(n *settings.Settings) {
					if sd, ok := n.Device(deviceID); ok {
						sd.ProtocolMasks = slices.Clone(out)
					}
				})
				draftVer.Set(draftVer.Peek() + 1)
				if a.Dev != nil {
					a.Dev.SetProtocolMask(deviceID, out)
				}
			}).Disabled(func() bool { return disabled() || !isDirty() })
		})
	})
}

func aboutFirmwareRows(d dev) (esp32, mcu string) {
	if d.m.Family == model.FamilyPowerBank {
		pb := d.bank()
		return cleanStr(pb.ESP32Firmware), cleanStr(pb.Firmware)
	}
	ch := d.charger()
	return cleanStr(ch.ESP32Firmware), cleanStr(ch.Firmware)
}

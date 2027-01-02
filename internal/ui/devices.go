package ui

import (
	"fmt"
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/cover"
	"github.com/LYJW131/anker-prime-desktop/internal/device"
	"github.com/LYJW131/anker-prime-desktop/internal/model"
	"github.com/LYJW131/anker-prime-desktop/internal/settings"
	"github.com/LYJW131/anker-prime-desktop/internal/store"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
	"github.com/LYJW131/anker-prime-desktop/internal/ui/uikit"
	"github.com/LYJW131/anker-prime-desktop/locales"
)

// dev is an added device as the views use it: its settings, its model, and
// its live reactive state.
type dev struct {
	set settings.Device
	m   model.Model
	st  *store.Device
}

func (d dev) ID() string { return d.set.ID }

func (a *App) devices() []dev {
	out := make([]dev, 0, len(a.Store.Settings.Devices))
	for _, sd := range a.Store.Settings.Devices {
		m, ok := model.ByID(model.ID(sd.Model))
		if !ok {
			continue
		}
		out = append(out, dev{set: sd, m: m, st: a.Store.Device(sd.ID)})
	}
	return out
}

func (a *App) device(id string) (dev, bool) {
	sd, ok := a.Store.Settings.Device(id)
	if !ok {
		return dev{}, false
	}
	m, ok := model.ByID(model.ID(sd.Model))
	if !ok {
		return dev{}, false
	}
	return dev{set: *sd, m: m, st: a.Store.Device(id)}, true
}

func (d dev) name() string {
	if d.set.Nickname != "" {
		return d.set.Nickname
	}
	return ModelName(d.m.ID)
}

func (d dev) shortName() string {
	if d.set.Nickname != "" {
		return d.set.Nickname
	}
	return ModelShort(d.m.ID)
}

func (d dev) charger() *device.Charger {
	if d.st != nil && d.st.Charger != nil {
		return d.st.Charger
	}
	return &device.Charger{}
}

func (d dev) bank() *device.PowerBank {
	if d.st != nil && d.st.PowerBank != nil {
		return d.st.PowerBank
	}
	return &device.PowerBank{}
}

// ports returns a device's ports in its model's canonical order.
func (d dev) ports() []device.Port {
	out := make([]device.Port, len(d.m.Ports))
	for i, name := range d.m.Ports {
		out[i] = device.Port{Name: name}
	}
	switch d.m.Family {
	case model.FamilyPowerBank:
		pb := d.bank()
		for i := range out {
			if out[i].Name == "DOCK" {
				if pb.Dock != nil {
					out[i] = *pb.Dock
					out[i].Name = "DOCK"
				}
			} else if p := portByName(pb.Ports, out[i].Name); p != nil {
				out[i] = *p
			}
		}
	default:
		ch := d.charger()
		for i := range out {
			if p := portByName(ch.Ports, out[i].Name); p != nil {
				out[i] = *p
			}
		}
	}
	return out
}

// headline returns the compact sidebar telemetry readout and semantic tint.
func (a *App) headline(d dev, v uikit.DevicePhaseView) (string, s.Color) {
	if !v.Live {
		return "", theme.Ink.TextMuted
	}
	switch d.m.Family {
	case model.FamilyPowerBank:
		pb := d.bank()
		if pb.BatteryPercent == nil {
			return "", theme.Ink.TextMuted
		}
		col := theme.Ink.TextSecondary
		if pb.Charging {
			col = theme.Ink.Success
		}
		return fmt.Sprintf("%.0f%%", math.Round(*pb.BatteryPercent)), col
	default:
		return fmt.Sprintf("%.0f W", math.Round(deref(d.charger().TotalOutputPowerW))), theme.Ink.TextSecondary
	}
}

// currentCover returns the cover item currently shown on a charger.
func (a *App) currentCover(d dev) (cover.Item, bool) {
	ch := d.charger()
	if ch.ScreensaverID == nil {
		return cover.Item{}, false
	}
	want := *ch.ScreensaverID & 0xffff
	for _, it := range a.Store.Covers {
		if it.ID&0xffff == want {
			return it, true
		}
	}
	return cover.Item{}, false
}

// chargerSummary returns a concise one-line active port summary for a charger.
func (a *App) chargerSummary(d dev) string {
	ports := d.ports()
	var active []device.Port
	var busiest device.Port
	for _, p := range ports {
		if p.Active {
			active = append(active, p)
			if p.PowerW >= busiest.PowerW {
				busiest = p
			}
		}
	}
	if len(active) == 0 {
		return locales.ChargerNothing()
	}
	line := busiest.Name
	if dn := cleanStr(busiest.DeviceName); dn != "" {
		line += " · " + dn
	} else if prot := cleanStr(busiest.ChargingInfo); prot != "" {
		line += " · " + prot
	}
	if len(active) > 1 {
		return locales.ChargerMore(line, len(active)-1)
	}
	return line
}

// bankFlow returns a power bank's net flow badge text, tone, and icon.
func (a *App) bankFlow(pb *device.PowerBank) (string, uikit.Tone, *ui.SVG) {
	in, out := deref(pb.InputPowerW), deref(pb.OutputPowerW)
	if pb.ThermalState != nil && *pb.ThermalState > 1 {
		return locales.FlowThermal(), uikit.ToneDanger, theme.IcWarn
	}
	switch {
	case in > 0.5 && out > 0.5:
		return locales.FlowBoth(), uikit.ToneSuccess, theme.IcBolt
	case in > 0.5:
		return locales.FlowCharging(), uikit.ToneSuccess, theme.IcBolt
	case out > 0.5:
		return locales.FlowDischarging(), uikit.ToneAccent, theme.IcArrowOut
	default:
		return locales.PortIdle(), uikit.ToneMuted, nil
	}
}

// portShortLabel returns the compact port name ("C1", "A", "Dock").
func portShortLabel(name string) string {
	if strings.EqualFold(name, "DOCK") {
		return locales.PortDock()
	}
	return name
}

// portHeading returns the full port card heading ("USB-C1", "USB-A", "Dock").
func portHeading(name string) string {
	switch strings.ToUpper(name) {
	case "DOCK":
		return locales.PortDock()
	case "C1", "C2", "C3":
		return "USB-" + strings.ToUpper(name)
	case "A":
		return "USB-A"
	default:
		return name
	}
}

// removeDevice drops a device and any menu bar / panel references to it.
func removeDevice(st *settings.Settings, id string) {
	out := make([]settings.Device, 0, len(st.Devices))
	for _, d := range st.Devices {
		if d.ID != id {
			out = append(out, d)
		}
	}
	st.Devices = out
	st.MenuBar.Fields = dropRefs(st.MenuBar.Fields, id)
	st.Panel.Cards = dropRefs(st.Panel.Cards, id)
}

func dropRefs(refs []string, id string) []string {
	if refs == nil {
		return nil
	}
	out := make([]string, 0, len(refs))
	for _, r := range refs {
		if rid, _ := splitRef(r); rid != id {
			out = append(out, r)
		}
	}
	if len(out) == 0 && len(refs) > 0 {
		return nil
	}
	return out
}

// ModelName is a model's full localized name.
func ModelName(id model.ID) string {
	switch id {
	case model.A2687:
		return locales.ModelA2687()
	case model.A110G, model.A110B:
		return locales.ModelA110G()
	}
	return string(id)
}

// ModelShort is a model's short localized name for narrow surfaces.
func ModelShort(id model.ID) string {
	switch id {
	case model.A2687:
		return locales.ModelShortA2687()
	case model.A110G, model.A110B:
		return locales.ModelShortA110G()
	}
	return string(id)
}

const dashNone = "—"

func fmtWatts(v float64) string { return fmt.Sprintf("%.1f", math.Abs(v)) }

func fmtSignedWatts(v float64) string {
	if math.Abs(v) < 0.05 {
		return "0.0 W"
	}
	if v > 0 {
		return fmt.Sprintf("+%.1f W", v)
	}
	return fmt.Sprintf("−%.1f W", math.Abs(v))
}

func fmtFixed(v *float64, decimals int) string {
	if v == nil {
		return dashNone
	}
	return fmt.Sprintf("%.*f", decimals, *v)
}

func cleanStr(p *string) string {
	if p == nil {
		return ""
	}
	t := strings.TrimSpace(*p)
	if t == "" || strings.EqualFold(t, "N/A") {
		return ""
	}
	return t
}

func orDash(v string) string {
	if v == "" {
		return dashNone
	}
	return v
}

func fmtInt(v *int, unit string) string {
	if v == nil {
		return dashNone
	}
	return fmt.Sprintf("%d%s", *v, unit)
}

func fmtHM(h, m *int) string {
	if h == nil || m == nil {
		return dashNone
	}
	return fmt.Sprintf("%d:%02d", *h, *m)
}

// Package settings is the app's saved configuration, one JSON file in the
// user data directory. The Anker account ID is not here: it has a file of
// its own (internal/backend#userIDFile).
package settings

// Settings is everything the user can change.
type Settings struct {
	Theme    string   `json:"theme"`    // "system", "light" or "dark"
	Language string   `json:"language"` // "" follows the system; else "en", "zh-Hans" or "ja"
	ShowDock bool     `json:"show_dock"`
	Devices  []Device `json:"devices"` // in the order the sidebar lists them
	MenuBar  MenuBar  `json:"menu_bar"`
	Panel    Panel    `json:"panel"`
}

// PowerBankCustom remembers the last-applied bidirectional custom budget for a
// power bank (the firmware echoes the active slot in 0xB1 but not per-port watts).
type PowerBankCustom struct {
	C1OutW uint8 `json:"c1_out_w"`
	C1InW  uint8 `json:"c1_in_w"`
	C2OutW uint8 `json:"c2_out_w"`
	C2InW  uint8 `json:"c2_in_w"`
	AOutW  uint8 `json:"a_out_w"`
}

// Device is one added device.
type Device struct {
	ID              string           `json:"id"`                       // the ble ID: the CoreBluetooth identifier on macOS, the address elsewhere
	Model           string           `json:"model"`                    // a model.ID
	Name            string           `json:"name"`                     // advertised name, which is the serial number
	Nickname        string           `json:"nickname"`                 // the user's name for it; "" shows the model's name
	Enabled         bool             `json:"enabled"`                  // keep it connected
	IdleSleep       bool             `json:"idle_sleep"`               // release it while idle so it can sleep, where the model allows
	ProtocolMasks   []uint16         `json:"protocol_masks,omitempty"` // last-applied 0x021D masks (not echoed in telemetry)
	CustomPowerBank *PowerBankCustom `json:"custom_powerbank,omitempty"`
}

// MenuBar is what the menu bar item shows.
type MenuBar struct {
	// Fields are "<device id>/<field id>", in order, joined into the
	// title. Nil shows each device's headline field.
	Fields   []string `json:"fields"`
	ShowIcon bool     `json:"show_icon"` // the template icon before the title
}

// Panel is what the menu bar panel shows.
type Panel struct {
	// Cards are "<device id>/<card id>", in order. Nil shows each
	// device's main card.
	Cards []string `json:"cards"`
}

// Default is the configuration of a first launch: no devices yet.
func Default() Settings {
	return Settings{Theme: "system", MenuBar: MenuBar{ShowIcon: true}}
}

// Device returns the added device with id.
func (s *Settings) Device(id string) (*Device, bool) {
	for i := range s.Devices {
		if s.Devices[i].ID == id {
			return &s.Devices[i], true
		}
	}
	return nil, false
}

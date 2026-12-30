package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
)

// mountWindowShell mounts the main desktop window layout (sidebar + page container + shortcuts + toast).
// Implemented by Worker 1.
func (a *App) mountWindowShell(c *ui.Context) {
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Ink.Ground)).Children(func() {
		a.mountSidebar(c)
		ui.Box().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				p := a.PageSig.Get()
				switch p.Kind {
				case PageDevice:
					a.renderDevicePage(c, p.Device)
				case PageAddDevice:
					a.renderAddDevicePage(c)
				case PageSettings:
					a.renderSettingsPage(c)
				default:
					a.renderOverviewPage(c)
				}
			})
		})
	})
	a.mountToast(c)
}

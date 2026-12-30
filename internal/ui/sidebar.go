package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/LYJW131/anker-prime-desktop/internal/ui/theme"
)

// mountSidebar renders the desktop navigation sidebar.
// Implemented by Worker 1.
func (a *App) mountSidebar(c *ui.Context) {
	ui.Column().Style(s.Width(theme.SidebarWidth), s.Height(s.Fill), s.Background(theme.Ink.Sidebar))
}

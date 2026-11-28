package ui

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/tallica/wklejam/internal/cursor"
)

// Shortcut opens and closes the panel from any app.
const Shortcut = "Cmd+Shift+V"

const panelHeight = 280

// Panel is the window of cards along the bottom of the screen. It is a
// non-activating panel, so the app in front stays in front while it shows.
type Panel struct {
	app *application.App
	win *application.WebviewWindow
}

func NewPanel(app *application.App) *Panel {
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "panel",
		Hidden:           true,
		Frameless:        true,
		DisableResize:    true,
		Height:           panelHeight,
		BackgroundType:   application.BackgroundTypeTransparent,
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		Mac: application.MacWindow{
			WindowClass:      application.MacWindowClassPanel,
			PanelPreferences: application.MacPanelPreferences{NonActivating: true, FloatingPanel: true},
			Backdrop:         application.MacBackdropTransparent,
			CornerType:       application.MacWindowCornerTypeSquare,
			DisableShadow:    true,
			CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces |
				application.MacWindowCollectionBehaviorFullScreenAuxiliary,
		},
	})
	p := &Panel{app: app, win: win}
	win.OnWindowEvent(events.Mac.WindowDidResignKey, func(*application.WindowEvent) { p.Hide() })
	return p
}

// Toggle shows the panel, or hides it when it is showing.
func (p *Panel) Toggle() {
	if p.win.IsVisible() {
		p.Hide()
		return
	}
	p.Show()
}

// Show places the panel on the screen under the pointer, gives it the
// keyboard and tells the frontend to start afresh.
func (p *Panel) Show() {
	x, y := cursor.Location()
	if s := p.app.Screen.ScreenNearestDipPoint(application.Point{X: x, Y: y}); s != nil {
		b := bounds(s.WorkArea)
		// Size first: a resize keeps the bottom edge where it was, and the
		// position is counted from the top.
		p.win.SetSize(b.Width, b.Height)
		p.win.SetPosition(b.X, b.Y)
	}
	p.app.Event.Emit("panel:shown")
	p.win.Show()
	p.win.Focus()
}

func (p *Panel) Hide() { p.win.Hide() }

// bounds is the panel's frame in a screen's work area: its full width, along
// its bottom edge.
func bounds(work application.Rect) application.Rect {
	h := min(panelHeight, work.Height)
	return application.Rect{X: work.X, Y: work.Y + work.Height - h, Width: work.Width, Height: h}
}

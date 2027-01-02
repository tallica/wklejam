package ui

import (
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/tallica/wklejam/internal/corners"
	"github.com/tallica/wklejam/internal/cursor"
	"github.com/tallica/wklejam/internal/opacity"
)

// Shortcut opens and closes the panel from any app.
const Shortcut = "Cmd+Shift+V"

const (
	// SettingMenuBarIcon shows or hides the menu bar icon.
	SettingMenuBarIcon = "menubar.icon"
	// PanelMenu names the menu OpenMenu opens, as registered with the app.
	PanelMenu = "panel"
	// ShowPanelLabel is that menu's item left out while the panel shows it.
	ShowPanelLabel = "Show panel"
)

const (
	panelHeight = 280
	tallHeight  = 480 // while the snippet form is open
	panelRadius = 14
)

// revealAfter is the longest an open waits for the frontend to paint.
const revealAfter = 250 * time.Millisecond

// Panel is the window of cards along the bottom of the screen. It is a
// non-activating panel, so the app in front stays in front while it shows.
type Panel struct {
	app   *application.App
	win   *application.WebviewWindow
	front Front

	cardMenu  *application.ContextMenu
	labelMenu *application.ContextMenu
	menuMu    sync.Mutex // held while either menu is open; not mu, which Hide takes

	mu     sync.Mutex
	notice string
	shows  int
	work   application.Rect // the showing panel's screen's work area; zero while hidden
}

// Front is the app in front of the panel, as *paste.Paster tracks it.
type Front interface {
	Remember()
	Trusted() bool
}

// NewPanel makes the panel, which shows notice the first time it opens.
func NewPanel(app *application.App, front Front, notice string) *Panel {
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
			Backdrop:         application.MacBackdropTranslucent,
			CornerType:       application.MacWindowCornerTypeRounded,
			CornerRadius:     panelRadius, // matches the frontend's, or the blur shows past its corners
			DisableShadow:    true,
			CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces |
				application.MacWindowCollectionBehaviorFullScreenAuxiliary,
		},
	})
	p := &Panel{app: app, win: win, front: front, notice: notice}
	p.cardMenu = application.NewContextMenu(cardMenuName)
	p.labelMenu = application.NewContextMenu(labelMenuName)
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

// Show remembers the app in front to paste into, places the panel on the
// screen under the pointer, gives it the keyboard and tells the frontend to
// start afresh. The panel stays transparent until Painted or revealAfter.
func (p *Panel) Show() {
	show := p.shown()
	application.InvokeSync(func() {
		win := p.win.NativeWindow()
		opacity.Set(win, 0)
		corners.RoundTop(win) // rounded bottom ones would show what is behind at the screen's edge
	})
	p.front.Remember()
	x, y := cursor.Location()
	if s := p.app.Screen.ScreenNearestDipPoint(application.Point{X: x, Y: y}); s != nil {
		p.setWork(s.WorkArea)
		p.place(bounds(s.WorkArea, panelHeight))
	}
	p.app.Event.Emit("panel:shown", show)
	p.win.Show()
	p.win.Focus()
	time.AfterFunc(revealAfter, func() { p.Painted(show) })
}

// Painted reveals the panel once the frontend has painted the view for the
// given show, the number panel:shown carried; a late call for an earlier one
// does nothing.
func (p *Panel) Painted(show int) {
	application.InvokeSync(func() {
		if p.current(show) {
			opacity.Set(p.win.NativeWindow(), 1)
		}
	})
}

func (p *Panel) current(show int) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return show == p.shows
}

// Hide hides the panel, and panel:hidden lets the frontend reset its view
// before the next open rather than while it shows.
func (p *Panel) Hide() {
	p.setWork(application.Rect{})
	p.win.Hide()
	p.app.Event.Emit("panel:hidden")
}

// SetTall makes the showing panel tall, to give the snippet form's text room,
// or brings it back to its usual height, on the screen it was shown on.
// Before the first Show and after Hide it does nothing; Show sets the height.
func (p *Panel) SetTall(tall bool) {
	p.mu.Lock()
	work := p.work
	p.mu.Unlock()
	if work.Width == 0 {
		return
	}
	h := panelHeight
	if tall {
		h = tallHeight
	}
	p.place(bounds(work, h))
}

// OpenMenu opens the app's menu over the panel with its top left corner at x, y
// in the page, and returns once it closes.
func (p *Panel) OpenMenu(x, y int) {
	menu, ok := p.app.ContextMenu.Get(PanelMenu)
	if !ok {
		return
	}
	if item := menu.FindByLabel(ShowPanelLabel); item != nil {
		item.SetHidden(true)
		defer item.SetHidden(false)
	}
	p.win.OpenContextMenu(&application.ContextMenuData{Id: PanelMenu, X: x, Y: y})
}

func (p *Panel) setWork(work application.Rect) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.work = work
}

func (p *Panel) place(b application.Rect) {
	// Size first: a resize keeps the bottom edge where it was, and the
	// position is counted from the top.
	p.win.SetSize(b.Width, b.Height)
	p.win.SetPosition(b.X, b.Y)
}

// PasteAllowed reports whether choosing a card can paste it, or only copy it
// for want of the Accessibility grant.
func (p *Panel) PasteAllowed() bool { return p.front.Trusted() }

// Notice returns the startup notice until the panel has opened once, then empty.
func (p *Panel) Notice() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.shows > 1 {
		return ""
	}
	return p.notice
}

// shown counts an open and returns its number.
func (p *Panel) shown() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.shows++
	return p.shows
}

// bounds is the panel's frame in a screen's work area: its full width, height
// high (or the work area's, if shorter), along its bottom edge.
func bounds(work application.Rect, height int) application.Rect {
	h := min(height, work.Height)
	return application.Rect{X: work.X, Y: work.Y + work.Height - h, Width: work.Width, Height: h}
}

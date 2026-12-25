// gui is a package to maintain and coordinate the overall gui window(s)
package gui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/bensoncarlb/GoScan-ui/internal/client"
	"github.com/bensoncarlb/GoScan-ui/internal/config"
	"github.com/bensoncarlb/GoScan-ui/internal/items"
	"github.com/bensoncarlb/GoScan-ui/internal/manage"
	"github.com/bensoncarlb/GoScan-ui/internal/notify"
	"github.com/bensoncarlb/GoScan-ui/internal/viewmodel"
)

// App coordinates the top-level window, navigation, and shared state.
type App struct {
	app     fyne.App
	client  *client.Client
	config  config.Config
	toaster *notify.Toaster
	win     fyne.Window

	statusVM *viewmodel.Status
}

// New builds an App from the given configuration and API client.
func New(app fyne.App, cfg config.Config, c *client.Client) *App {
	return &App{app: app, client: c, config: cfg}
}

// Run builds the main window and starts the event loop.
func (a *App) Run() {
	a.win = a.app.NewWindow("GoScan UI")
	a.toaster = notify.NewToaster(a.win)
	a.statusVM = viewmodel.NewStatus(a.client)

	manager := manage.New(a.app, a.client, a.win, a.toaster)
	itemsUI := items.New(a.app, a.client)

	panes := []fyne.CanvasObject{
		a.buildStatusPane(),
		itemsUI.BuildDocumentsTab(),
		manager.BuildTypesTab(),
		a.buildSettingsPane(),
	}

	refreshFns := []func(){
		a.statusVM.Refresh,
		itemsUI.Refresh,
		manager.Refresh,
		nil, // settings
	}

	content := container.NewStack(panes...)

	currentIdx := 0
	selectPane := func(idx int) {
		currentIdx = idx
		for i, p := range panes {
			if i == idx {
				p.Show()
			} else {
				p.Hide()
			}
		}
	}
	selectPane(0)

	sidebar := a.buildSidebar(selectPane)
	toolbar := a.buildToolbar(func() {
		if currentIdx < len(refreshFns) && refreshFns[currentIdx] != nil {
			refreshFns[currentIdx]()
		}
	})
	statusBar := a.buildStatusBar()

	root := container.NewBorder(toolbar, statusBar, sidebar, nil, content)

	a.win.SetOnDropped(func(p fyne.Position, u []fyne.URI) {
		manager.AddDocumentType(u)
	})
	a.win.SetContent(root)

	prefs := a.app.Preferences()
	width := prefs.FloatWithFallback("window.width", 1100)
	height := prefs.FloatWithFallback("window.height", 700)
	a.win.Resize(fyne.NewSize(float32(width), float32(height)))

	a.win.SetOnClosed(func() {
		sz := a.win.Canvas().Size()
		prefs.SetFloat("window.width", float64(sz.Width))
		prefs.SetFloat("window.height", float64(sz.Height))
	})

	a.win.Canvas().AddShortcut(
		&desktop.CustomShortcut{KeyName: fyne.KeyR, Modifier: fyne.KeyModifierControl},
		func(shortcut fyne.Shortcut) {
			if currentIdx < len(refreshFns) && refreshFns[currentIdx] != nil {
				refreshFns[currentIdx]()
			}
		})
	a.win.Canvas().AddShortcut(
		&desktop.CustomShortcut{KeyName: fyne.KeyN, Modifier: fyne.KeyModifierControl},
		func(shortcut fyne.Shortcut) {
			manager.AddType()
		})

	a.statusVM.Refresh()
	go a.pollStatus()

	a.win.ShowAndRun()
}

func (a *App) pollStatus() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		a.statusVM.Refresh()
	}
}

func (a *App) buildSidebar(onSelect func(int)) fyne.CanvasObject {
	nav := []struct {
		title string
		icon  fyne.Resource
	}{
		{"Status", theme.HomeIcon()},
		{"Documents", theme.DocumentIcon()},
		{"Types", theme.ListIcon()},
		{"Settings", theme.SettingsIcon()},
	}

	var buttons []fyne.CanvasObject
	for i, n := range nav {
		idx := i
		btn := widget.NewButtonWithIcon(n.title, n.icon, func() {
			onSelect(idx)
		})
		btn.Alignment = widget.ButtonAlignLeading
		btn.Importance = widget.LowImportance
		buttons = append(buttons, btn)
	}

	return container.NewVBox(buttons...)
}

func (a *App) buildToolbar(refresh func()) fyne.CanvasObject {
	title := widget.NewLabelWithStyle("GoScan UI", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	btn := widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), refresh)

	return container.NewBorder(nil, nil, title, btn)
}

func (a *App) buildStatusBar() fyne.CanvasObject {
	dot := canvas.NewCircle(color.RGBA{G: 200, A: 255})
	dot.Resize(fyne.NewSize(12, 12))

	message := widget.NewLabelWithData(a.statusVM.Message)
	lastCheck := widget.NewLabelWithData(a.statusVM.LastCheck)

	a.statusVM.Connected.AddListener(binding.NewDataListener(func() {
		connected, _ := a.statusVM.Connected.Get()
		if connected {
			dot.FillColor = color.RGBA{G: 200, A: 255}
		} else {
			dot.FillColor = color.RGBA{R: 200, A: 255}
		}
		dot.Refresh()
	}))

	left := container.NewHBox(dot, message)
	return container.NewBorder(nil, nil, left, lastCheck)
}

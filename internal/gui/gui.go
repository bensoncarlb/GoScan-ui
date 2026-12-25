// gui is a package to maintain and coordinate the overall gui window(s)
package gui

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/bensoncarlb/GoScan-ui/internal/client"
	"github.com/bensoncarlb/GoScan-ui/internal/config"
	"github.com/bensoncarlb/GoScan-ui/internal/items"
	"github.com/bensoncarlb/GoScan-ui/internal/manage"
)

// App coordinates the top-level window and tabs of the UI.
type App struct {
	app    fyne.App
	client client.GoScanClient
	config config.Config
}

// New builds an App from the given configuration and API client.
func New(app fyne.App, cfg config.Config, c client.GoScanClient) *App {
	return &App{
		app:    app,
		client: c,
		config: cfg,
	}
}

// Run builds the main window and starts the event loop.
func (a *App) Run() {
	winMain := a.app.NewWindow("TabContainer Widget")

	manager := manage.New(a.app, a.client, winMain)
	itemsUI := items.New(a.app, a.client)

	tabs := container.NewAppTabs(
		container.NewTabItem("Status", a.buildStatus()),
		container.NewTabItem("Documents", itemsUI.BuildDocumentsTab()),
		container.NewTabItem("Types", manager.BuildTypesTab()),
	)

	tabs.SetTabLocation(container.TabLocationLeading)

	winMain.SetOnDropped(func(p fyne.Position, u []fyne.URI) {
		manager.AddDocumentTypeWindow(u)
	})
	winMain.SetContent(tabs)
	winMain.ShowAndRun()
}

func (a *App) buildStatus() fyne.CanvasObject {
	statusIcon := widget.NewIcon(theme.ConfirmIcon())
	statusMessage := widget.NewLabel("Successfully connected.")

	if err := a.client.Ping(); err != nil {
		var se *client.StatusError
		if errors.As(err, &se) {
			statusIcon = widget.NewIcon(theme.WarningIcon())
			statusMessage = widget.NewLabel(se.Error())
		} else {
			statusIcon = widget.NewIcon(theme.CancelIcon())
			statusMessage = widget.NewLabel("Failed to connect")
		}
	}

	return container.NewPadded(statusIcon, statusMessage)
}

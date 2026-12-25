// items is a package for displaying and handling interactions with a list of processed items
package items

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/bensoncarlb/GoScan-ui/internal/client"
	"github.com/bensoncarlb/GoScan-ui/internal/helpers/record"
)

// Items builds and controls the processed-items UI.
type Items struct {
	app    fyne.App
	client client.GoScanClient
}

// New returns an Items bound to the given app and API client.
func New(app fyne.App, c client.GoScanClient) *Items {
	return &Items{app: app, client: c}
}

// BuildDocumentsTab returns the canvas object for the Documents tab.
func (i *Items) BuildDocumentsTab() fyne.CanvasObject {
	names, err := i.client.GetItems()
	if err != nil {
		return container.NewHBox(widget.NewLabel("Failed to connect: " + err.Error()))
	}

	list := widget.NewList(
		func() int { return len(names) },
		func() fyne.CanvasObject { return widget.NewLabel("template") },
		func(id widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(names[id])
		})

	list.OnSelected = func(id widget.ListItemID) {
		i.ViewItem(names[id])
	}

	return list
}

// ViewItem opens the windows for a processed item.
func (i *Items) ViewItem(name string) {
	record.View(i.app, i.client, name)
}

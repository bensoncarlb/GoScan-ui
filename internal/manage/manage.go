// manage is a package to build and control a window for managing aspects of the server
// primarily Document Types
package manage

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/bensoncarlb/GoScan-ui/internal/client"
	"github.com/bensoncarlb/GoScan-ui/internal/helpers/dialog"
	"github.com/bensoncarlb/GoScan-ui/internal/helpers/document"
)

// Manager builds and controls the Document Type management UI.
type Manager struct {
	app    fyne.App
	client client.GoScanClient
	parent fyne.Window
}

// New returns a Manager bound to the given app, API client, and parent window.
func New(app fyne.App, c client.GoScanClient, parent fyne.Window) *Manager {
	return &Manager{app: app, client: c, parent: parent}
}

// BuildTypesTab returns the canvas object for the Document Types tab.
func (m *Manager) BuildTypesTab() fyne.CanvasObject {
	rsp, err := m.client.GetDocumentTypes()
	if err != nil {
		return container.NewHBox(widget.NewLabel("Failed to connect: " + err.Error()))
	}

	docTypes := rsp.DocumentTypes

	list := widget.NewList(
		func() int { return len(docTypes) },
		func() fyne.CanvasObject { return widget.NewLabel("template") },
		func(id widget.ListItemID, o fyne.CanvasObject) {
			o.(*widget.Label).SetText(docTypes[id].Title)
		})

	list.OnSelected = func(id widget.ListItemID) {
		identifier := docTypes[id].Identifier
		title := docTypes[id].Title

		dialog.Confirm(m.parent, "Delete Document Type", "Delete \""+title+"\"?", func() {
			if err := m.client.DeleteDocumentType(identifier); err != nil {
				dialog.Error(m.parent, "Failed to delete: "+err.Error())
				return
			}

			updated, err := m.client.GetDocumentTypes()
			if err == nil {
				docTypes = updated.DocumentTypes
				list.Refresh()
			}
		})
	}

	return container.NewPadded(list)
}

// AddDocumentTypeWindow opens the window for configuring a new Document Type
// from a dropped image.
func (m *Manager) AddDocumentTypeWindow(uris []fyne.URI) {
	if len(uris) == 0 {
		return
	}

	doc := document.New(m.app, m.client)
	doc.Show(uris[0])
}

// manage is a package to build and control a window for managing aspects of the server
// primarily Document Types
package manage

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	fynedialog "fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/bensoncarlb/GoScan-ui/internal/client"
	"github.com/bensoncarlb/GoScan-ui/internal/editor"
	"github.com/bensoncarlb/GoScan-ui/internal/helpers/dialog"
	"github.com/bensoncarlb/GoScan-ui/internal/notify"
	"github.com/bensoncarlb/GoScan-ui/internal/viewmodel"
)

// Manager builds and controls the Document Type management UI.
type Manager struct {
	app     fyne.App
	client  client.GoScanClient
	parent  fyne.Window
	toaster *notify.Toaster
	editor  *editor.Editor
	vm      *viewmodel.Types
}

// New returns a Manager bound to the given app, API client, and parent window.
func New(app fyne.App, c client.GoScanClient, parent fyne.Window, toaster *notify.Toaster) *Manager {
	return &Manager{
		app:     app,
		client:  c,
		parent:  parent,
		toaster: toaster,
		editor:  editor.New(app, c, parent, toaster),
		vm:      viewmodel.NewTypes(c),
	}
}

// Refresh reloads the Document Type list.
func (m *Manager) Refresh() {
	m.vm.Refresh()
}

// BuildTypesTab returns the canvas object for the Types pane.
func (m *Manager) BuildTypesTab() fyne.CanvasObject {
	search := widget.NewEntry()
	search.SetPlaceHolder("Search types...")
	search.OnChanged = m.vm.SetQuery

	list := widget.NewListWithData(m.vm.List,
		func() fyne.CanvasObject { return widget.NewLabel("template") },
		func(item binding.DataItem, o fyne.CanvasObject) {
			o.(*widget.Label).Bind(item.(binding.String))
		})

	list.OnSelected = func(id widget.ListItemID) {
		doc, ok := m.vm.DocumentTypeAt(id)
		if !ok {
			return
		}

		dialog.Confirm(m.parent, "Delete Document Type", "Delete \""+doc.Title+"\"?", func() {
			if err := m.client.DeleteDocumentType(doc.Identifier); err != nil {
				dialog.Error(m.parent, "Failed to delete: "+err.Error())
				return
			}
			m.toaster.Show("Document type deleted")
			m.vm.Refresh()
		})
	}

	add := widget.NewButtonWithIcon("Add Type", theme.ContentAddIcon(), m.AddType)
	refresh := widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), m.vm.Refresh)
	header := container.NewBorder(nil, nil, search, container.NewHBox(add, refresh))

	loading := widget.NewProgressBarInfinite()
	errorLabel := widget.NewLabel("")
	errorLabel.Wrapping = fyne.TextWrapWord
	empty := widget.NewLabel("No document types yet")

	body := container.NewStack(empty, errorLabel, loading, list)

	updateState := func() {
		l, _ := m.vm.Loading.Get()
		e, _ := m.vm.Error.Get()
		n := m.vm.List.Length()

		switch {
		case l:
			loading.Show()
			list.Hide()
			empty.Hide()
			errorLabel.Hide()
		case e != "":
			loading.Hide()
			list.Hide()
			empty.Hide()
			errorLabel.SetText("Failed to load: " + e)
			errorLabel.Show()
		case n == 0:
			loading.Hide()
			list.Hide()
			empty.Show()
			errorLabel.Hide()
		default:
			loading.Hide()
			list.Show()
			empty.Hide()
			errorLabel.Hide()
		}
	}

	m.vm.Loading.AddListener(binding.NewDataListener(updateState))
	m.vm.Error.AddListener(binding.NewDataListener(updateState))
	m.vm.List.AddListener(binding.NewDataListener(updateState))
	updateState()

	m.vm.Refresh()

	return container.NewBorder(header, nil, nil, nil, body)
}

// AddDocumentType opens the editor for a dropped image.
func (m *Manager) AddDocumentType(uris []fyne.URI) {
	if len(uris) == 0 {
		return
	}
	m.editor.Show(uris[0], m.vm.Refresh)
}

// AddType opens a file picker to choose an image for a new Document Type.
func (m *Manager) AddType() {
	fd := fynedialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			m.toaster.Show("Failed to open file: " + err.Error())
			return
		}
		if reader == nil {
			return
		}
		uri := reader.URI()
		reader.Close()
		m.editor.Show(uri, m.vm.Refresh)
	}, m.parent)
	fd.SetFilter(storage.NewExtensionFileFilter([]string{".png"}))
	fd.Show()
}

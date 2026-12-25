// items is a package for displaying and handling interactions with a list of processed items
package items

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/bensoncarlb/GoScan-ui/internal/client"
	"github.com/bensoncarlb/GoScan-ui/internal/helpers/record"
	"github.com/bensoncarlb/GoScan-ui/internal/viewmodel"
)

// Items builds and controls the processed-items UI.
type Items struct {
	app    fyne.App
	client client.GoScanClient
	vm     *viewmodel.Items
}

// New returns an Items bound to the given app and API client.
func New(app fyne.App, c client.GoScanClient) *Items {
	return &Items{app: app, client: c, vm: viewmodel.NewItems(c)}
}

// Refresh reloads the item list.
func (i *Items) Refresh() {
	i.vm.Refresh()
}

// BuildDocumentsTab returns the canvas object for the Documents pane.
func (i *Items) BuildDocumentsTab() fyne.CanvasObject {
	search := widget.NewEntry()
	search.SetPlaceHolder("Search documents...")
	search.OnChanged = i.vm.SetQuery

	list := widget.NewListWithData(i.vm.List,
		func() fyne.CanvasObject { return widget.NewLabel("template") },
		func(item binding.DataItem, o fyne.CanvasObject) {
			o.(*widget.Label).Bind(item.(binding.String))
		})

	refresh := widget.NewButtonWithIcon("Refresh", theme.ViewRefreshIcon(), i.vm.Refresh)
	header := container.NewBorder(nil, nil, search, refresh)

	loading := widget.NewProgressBarInfinite()
	errorLabel := widget.NewLabel("")
	errorLabel.Wrapping = fyne.TextWrapWord
	empty := widget.NewLabel("No processed items yet")

	body := container.NewStack(empty, errorLabel, loading, list)

	updateState := func() {
		l, _ := i.vm.Loading.Get()
		e, _ := i.vm.Error.Get()
		n := i.vm.List.Length()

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

	i.vm.Loading.AddListener(binding.NewDataListener(updateState))
	i.vm.Error.AddListener(binding.NewDataListener(updateState))
	i.vm.List.AddListener(binding.NewDataListener(updateState))
	updateState()

	listArea := container.NewBorder(header, nil, nil, nil, body)

	detail := container.NewStack(widget.NewLabel("Select a document to view"))

	list.OnSelected = func(id widget.ListItemID) {
		if name, ok := i.vm.ItemAt(id); ok {
			detail.Objects[0] = record.Detail(i.client, name)
			detail.Refresh()
		}
	}

	split := container.NewHSplit(listArea, detail)
	split.SetOffset(0.35)

	i.vm.Refresh()

	return split
}

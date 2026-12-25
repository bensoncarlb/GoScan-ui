// record is a package to build and control displaying the content for a processed record
package record

import (
	"fmt"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/bensoncarlb/GoScan-ui/internal/async"
	"github.com/bensoncarlb/GoScan-ui/internal/client"
	imgutil "github.com/bensoncarlb/GoScan-ui/internal/helpers/image"
	"github.com/bensoncarlb/GoScan/structs"
)

// Detail builds the in-window detail view for a processed item, fetching its
// fields and image off-thread.
func Detail(c client.GoScanClient, name string) fyne.CanvasObject {
	loading := widget.NewProgressBarInfinite()
	errorLabel := widget.NewLabel("")
	errorLabel.Wrapping = fyne.TextWrapWord

	content := container.NewStack(loading)

	async.Do(func() (structs.RspRetrieveItem, error) {
		return c.RetrieveItem(name)
	}, func(doc structs.RspRetrieveItem, err error) {
		if err != nil {
			errorLabel.SetText("Failed to retrieve item: " + err.Error())
			content.Objects[0] = errorLabel
			content.Refresh()
			return
		}

		fields := buildFields(doc.Fields)

		var imagePane fyne.CanvasObject
		img, err := imgutil.Decode(doc.ImgData)
		if err != nil {
			imagePane = widget.NewLabel("Failed to open image: " + err.Error())
		} else {
			ci := canvas.NewImageFromImage(img)
			ci.FillMode = canvas.ImageFillContain
			imagePane = container.NewScroll(ci)
		}

		split := container.NewHSplit(fields, imagePane)
		split.SetOffset(0.4)

		content.Objects[0] = split
		content.Refresh()
	})

	return content
}

func buildFields(fields map[string]string) fyne.CanvasObject {
	title := widget.NewLabelWithStyle("Fields", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	if len(fields) == 0 {
		return container.NewVBox(title, widget.NewLabel("No fields"))
	}

	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	rows := make([]fyne.CanvasObject, 0, len(keys)+1)
	rows = append(rows, title)
	for _, k := range keys {
		rows = append(rows, widget.NewLabel(fmt.Sprintf("%s: %s", k, fields[k])))
	}

	return container.NewVScroll(container.NewVBox(rows...))
}

// record is a package to build and control displaying the content for a processed record
package record

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"github.com/bensoncarlb/GoScan-ui/internal/client"
	imgutil "github.com/bensoncarlb/GoScan-ui/internal/helpers/image"
)

// View opens the fields and image windows for a processed item.
func View(app fyne.App, c client.GoScanClient, name string) {
	doc, err := c.RetrieveItem(name)
	if err != nil {
		win := app.NewWindow("Error")
		win.SetContent(widget.NewLabel("Failed to retrieve item: " + err.Error()))
		win.Show()
		return
	}

	winFields := app.NewWindow("Document: " + name)
	winFields.SetContent(widget.NewLabel(fmt.Sprintf("%v", doc.Fields)))
	winFields.Show()

	winImage := app.NewWindow("Image: " + name)
	img, err := imgutil.Decode(doc.ImgData)
	if err != nil {
		winImage.SetContent(widget.NewLabel("Failed to open image: " + err.Error()))
	} else {
		contentImage := canvas.NewImageFromImage(img)
		contentImage.FillMode = canvas.ImageFillOriginal
		winImage.SetContent(contentImage)
	}
	winImage.Show()
}

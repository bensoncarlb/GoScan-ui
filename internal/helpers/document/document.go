// document is a package for building and controlling a DocumentType window
package document

import (
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/wrapper"

	"github.com/bensoncarlb/GoScan-ui/internal/client"
	"github.com/bensoncarlb/GoScan-ui/internal/helpers/field"
	imgutil "github.com/bensoncarlb/GoScan-ui/internal/helpers/image"
	"github.com/bensoncarlb/GoScan/structs"
)

// Window builds and controls the Document Type add/edit window.
type Window struct {
	app    fyne.App
	client client.GoScanClient
}

// New returns a Window bound to the given app and API client.
func New(app fyne.App, c client.GoScanClient) *Window {
	return &Window{app: app, client: c}
}

// Show opens the Document Type window for the given image.
func (w *Window) Show(uri fyne.URI) {
	win := w.app.NewWindow("Add a Document Type")

	var clickRegions []field.RegionRow
	regRow := 0
	var imgScale float32 = 1.0

	fieldSize := fyne.NewSize(300, 45)
	title := widget.NewEntry()
	ident := widget.NewEntry()
	title.Resize(fieldSize)
	ident.Resize(fieldSize)

	lstRegions := widget.NewList(
		func() int {
			if clickRegions == nil {
				return 0
			}
			return regRow
		},
		func() fyne.CanvasObject { return widget.NewEntry() },
		func(i widget.ListItemID, o fyne.CanvasObject) {
			clickRegions[i].Name = o.(*widget.Entry).Text
		})

	lstRegions.OnSelected = func(id widget.ListItemID) {
		clickRegions = field.DeleteRegion(clickRegions, id)
		regRow -= 1
		lstRegions.Refresh()
	}

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Title", Widget: title},
			{Text: "Identifier", Widget: ident},
		},
		OnSubmit: func() {
			lstRegions.Refresh()

			docRegions := make([]structs.DocumentRegion, len(clickRegions))
			actualRegions := 0
			for _, newReg := range clickRegions {
				if newReg.X1 > 0 && newReg.X2 > 0 {
					docRegions[actualRegions] = structs.DocumentRegion{
						FieldName:   newReg.Name,
						RegionTitle: newReg.Name,
						Region: image.Rect(
							int(newReg.X1/imgScale),
							int(newReg.Y1/imgScale),
							int(newReg.X2/imgScale),
							int(newReg.Y2/imgScale))}
					actualRegions += 1
				}
			}

			docNew := structs.DocumentType{
				Title:      title.Text,
				Identifier: ident.Text,
				Regions:    docRegions[:actualRegions]}

			if w.client.AddDocumentType(docNew) == nil {
				win.Close()
				return
			}
			println("Add failed.")
		},
	}

	form.Resize(fyne.NewSize(300, 200))

	imgContainer := container.NewWithoutLayout()

	img := canvas.NewImageFromURI(uri)
	img.FillMode = canvas.ImageFillOriginal
	clicks := 0
	imgTap := wrapper.MakeTappable(img, func(pe *fyne.PointEvent) {
		clicks += 1
		if clickRegions == nil {
			clickRegions = make([]field.RegionRow, 50) // TODO handle expansion
		}

		switch clicks % 2 {
		case 1:
			clickRegions[regRow] = field.RegionRow{X1: pe.Position.X, Y1: pe.Position.Y}
		case 0:
			field.StandardizeRegion(&clickRegions[regRow], pe.Position.X, pe.Position.Y)

			rect := canvas.NewRectangle(color.Black)
			rect.FillColor = color.Transparent
			rect.StrokeWidth = 1
			rect.StrokeColor = color.RGBA{R: 255, A: 255}
			rect.Resize(fyne.NewSize(
				clickRegions[regRow].X2-clickRegions[regRow].X1,
				clickRegions[regRow].Y2-clickRegions[regRow].Y1))
			rect.Move(fyne.NewPos(clickRegions[regRow].X1, clickRegions[regRow].Y1))

			imgContainer.Add(rect)
			imgContainer.Refresh()

			lstRegions.Resize(fyne.NewSize(300, float32(regRow+1)*40))
			lstRegions.Refresh()

			regRow += 1
		}
	})

	imgSize := imgutil.Size(uri.Path())
	imgSize, imgScale = imgutil.Fit(imgSize, 1000, 800)

	imgTap.Resize(imgSize)
	imgContainer.Add(imgTap)

	fieldContainer := container.NewVBox(form, lstRegions)
	fieldContainer.Resize(fyne.NewSize(300, 800))

	win.SetContent(container.NewHBox(fieldContainer, imgContainer))
	win.Show()
}

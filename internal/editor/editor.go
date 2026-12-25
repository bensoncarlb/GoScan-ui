// editor is a package for building and controlling the Document Type editor
package editor

import (
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/bensoncarlb/GoScan-ui/internal/client"
	imgutil "github.com/bensoncarlb/GoScan-ui/internal/helpers/image"
	"github.com/bensoncarlb/GoScan-ui/internal/notify"
	"github.com/bensoncarlb/GoScan/structs"
)

// region is a named rectangular field on the document, in image coordinates.
type region struct {
	name string
	rect image.Rectangle
}

// minRegionDisplaySize is the smallest region (in display pixels) that is
// kept; anything smaller is treated as an accidental click and discarded.
const minRegionDisplaySize float32 = 8

// Editor builds and controls the Document Type add/edit window.
type Editor struct {
	app     fyne.App
	client  client.GoScanClient
	parent  fyne.Window
	toaster *notify.Toaster
}

// New returns an Editor bound to the given app, API client, and parent window.
func New(app fyne.App, c client.GoScanClient, parent fyne.Window, toaster *notify.Toaster) *Editor {
	return &Editor{app: app, client: c, parent: parent, toaster: toaster}
}

// Show opens the editor window for the given image, invoking onSaved after a
// successful save.
func (e *Editor) Show(uri fyne.URI, onSaved func()) {
	img, err := imgutil.Load(uri.Path())
	if err != nil {
		e.toaster.Show("Failed to load image: " + err.Error())
		return
	}

	win := e.app.NewWindow("Add a Document Type")

	imgSize := fyne.NewSize(float32(img.Bounds().Dx()), float32(img.Bounds().Dy()))
	displaySize, scale := imgutil.Fit(imgSize, 1000, 800)

	var regions []region
	selected := -1

	title := widget.NewEntry()
	title.SetPlaceHolder("Title")
	ident := widget.NewEntry()
	ident.SetPlaceHolder("Identifier")

	canvasImg := canvas.NewImageFromImage(img)
	canvasImg.FillMode = canvas.ImageFillOriginal
	canvasImg.Resize(displaySize)
	canvasImg.SetMinSize(displaySize)

	overlayContainer := container.NewWithoutLayout()

	redraw := func() {
		objs := make([]fyne.CanvasObject, 0, len(regions)*3)
		for i, r := range regions {
			stroke := color.RGBA{R: 255, A: 255}
			if i == selected {
				stroke = color.RGBA{B: 255, A: 255}
			}

			rect := canvas.NewRectangle(color.Transparent)
			rect.StrokeWidth = 1
			rect.StrokeColor = stroke
			rect.Resize(fyne.NewSize(
				float32(r.rect.Dx())*scale,
				float32(r.rect.Dy())*scale))
			rect.Move(fyne.NewPos(
				float32(r.rect.Min.X)*scale,
				float32(r.rect.Min.Y)*scale))
			objs = append(objs, rect)

			if r.name != "" {
				label := canvas.NewText(r.name, color.White)
				label.TextSize = 12
				label.TextStyle = fyne.TextStyle{Bold: true}

				labelSize := label.MinSize()

				bg := canvas.NewRectangle(color.RGBA{0, 0, 0, 180})
				bg.Resize(fyne.NewSize(labelSize.Width+6, labelSize.Height+4))
				bg.Move(fyne.NewPos(
					float32(r.rect.Min.X)*scale,
					float32(r.rect.Min.Y)*scale))
				objs = append(objs, bg)

				label.Move(fyne.NewPos(
					float32(r.rect.Min.X)*scale+3,
					float32(r.rect.Min.Y)*scale+2))
				objs = append(objs, label)
			}
		}
		overlayContainer.Objects = objs
		overlayContainer.Refresh()
	}

	var deleteRegion func(int)

	regionList := widget.NewList(
		func() int { return len(regions) },
		func() fyne.CanvasObject {
			entry := widget.NewEntry()
			entry.SetPlaceHolder("Field name")
			del := widget.NewButtonWithIcon("", theme.DeleteIcon(), nil)
			return container.NewBorder(nil, nil, nil, del, entry)
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			border := o.(*fyne.Container)
			entry := border.Objects[0].(*widget.Entry)
			del := border.Objects[1].(*widget.Button)

			entry.SetText(regions[id].name)
			entry.OnChanged = func(s string) {
				regions[id].name = s
				redraw()
			}

			del.OnTapped = func() {
				deleteRegion(id)
			}
		})

	toImage := func(p fyne.Position) image.Point {
		return image.Pt(int(p.X/scale), int(p.Y/scale))
	}

	var dragStart fyne.Position
	var dragOrig image.Rectangle
	var dragging, moving bool

	layer := newInteractionLayer(
		func(p fyne.Position) {
			pt := toImage(p)
			selected = -1
			for i := len(regions) - 1; i >= 0; i-- {
				if pt.In(regions[i].rect) {
					selected = i
					break
				}
			}

			if selected >= 0 {
				moving = true
				dragStart = p
				dragOrig = regions[selected].rect
			} else {
				dragging = true
				dragStart = p
				regions = append(regions, region{rect: image.Rect(pt.X, pt.Y, pt.X, pt.Y)})
				selected = len(regions) - 1
			}
			redraw()
			regionList.Refresh()
		},
		func(p fyne.Position) {
			if dragging {
				start := toImage(dragStart)
				cur := toImage(p)
				regions[selected].rect = image.Rect(
					min(start.X, cur.X), min(start.Y, cur.Y),
					max(start.X, cur.X), max(start.Y, cur.Y))
				redraw()
			} else if moving {
				delta := image.Pt(
					int((p.X-dragStart.X)/scale),
					int((p.Y-dragStart.Y)/scale))
				regions[selected].rect = dragOrig.Add(delta)
				redraw()
			}
		},
		func(p fyne.Position) {
			if dragging {
				minPx := int(minRegionDisplaySize / scale)
				if minPx < 1 {
					minPx = 1
				}
				if regions[selected].rect.Dx() < minPx || regions[selected].rect.Dy() < minPx {
					regions = append(regions[:selected], regions[selected+1:]...)
					selected = -1
					redraw()
					regionList.Refresh()
				}
			}
			dragging = false
			moving = false
		},
	)

	canvasArea := container.NewStack(canvasImg, overlayContainer, layer)

	undoStack := [][]region{}
	redoStack := [][]region{}

	snapshot := func() {
		undoStack = append(undoStack, cloneRegions(regions))
		redoStack = nil
	}

	deleteRegion = func(id int) {
		if id < 0 || id >= len(regions) {
			return
		}
		snapshot()
		regions = append(regions[:id], regions[id+1:]...)
		if selected == id {
			selected = -1
		} else if selected > id {
			selected--
		}
		redraw()
		regionList.Refresh()
	}

	undo := func() {
		if len(undoStack) == 0 {
			return
		}
		redoStack = append(redoStack, cloneRegions(regions))
		regions = cloneRegions(undoStack[len(undoStack)-1])
		undoStack = undoStack[:len(undoStack)-1]
		selected = -1
		redraw()
		regionList.Refresh()
	}

	redo := func() {
		if len(redoStack) == 0 {
			return
		}
		undoStack = append(undoStack, cloneRegions(regions))
		regions = cloneRegions(redoStack[len(redoStack)-1])
		redoStack = redoStack[:len(redoStack)-1]
		selected = -1
		redraw()
		regionList.Refresh()
	}

	deleteSelected := func() {
		deleteRegion(selected)
	}

	submit := widget.NewButtonWithIcon("Submit", theme.ConfirmIcon(), func() {
		docRegions := make([]structs.DocumentRegion, 0, len(regions))
		for _, r := range regions {
			if r.rect.Empty() {
				continue
			}
			docRegions = append(docRegions, structs.DocumentRegion{
				FieldName:   r.name,
				RegionTitle: r.name,
				Region:      r.rect,
			})
		}

		doc := structs.DocumentType{
			Title:      title.Text,
			Identifier: ident.Text,
			Regions:    docRegions,
		}

		if !doc.IsValid() {
			e.toaster.Show("Title, identifier, and at least one named region are required")
			return
		}

		if err := e.client.AddDocumentType(doc); err != nil {
			e.toaster.Show("Failed to add type: " + err.Error())
			return
		}

		e.toaster.Show("Document type added")
		win.Close()
		if onSaved != nil {
			onSaved()
		}
	})

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Title", Widget: title},
			{Text: "Identifier", Widget: ident},
		},
	}

	buttons := container.NewHBox(
		widget.NewButtonWithIcon("Undo", theme.ContentUndoIcon(), undo),
		widget.NewButtonWithIcon("Redo", theme.ContentRedoIcon(), redo),
		widget.NewButtonWithIcon("Delete", theme.DeleteIcon(), deleteSelected),
	)

	fieldPanel := container.NewBorder(
		container.NewVBox(form, buttons),
		submit,
		nil,
		nil,
		regionList,
	)

	win.SetContent(container.NewHSplit(fieldPanel, canvasArea))
	win.Resize(fyne.NewSize(1200, 800))

	win.Canvas().SetOnTypedKey(func(e *fyne.KeyEvent) {
		if e.Name == fyne.KeyDelete {
			deleteSelected()
		}
	})

	win.Show()
}

func cloneRegions(src []region) []region {
	dst := make([]region, len(src))
	copy(dst, src)
	return dst
}

// interactionLayer is a transparent widget that captures mouse and drag events.
type interactionLayer struct {
	widget.BaseWidget
	onDown func(fyne.Position)
	onDrag func(fyne.Position)
	onUp   func(fyne.Position)
}

func newInteractionLayer(onDown, onDrag, onUp func(fyne.Position)) *interactionLayer {
	l := &interactionLayer{onDown: onDown, onDrag: onDrag, onUp: onUp}
	l.ExtendBaseWidget(l)
	return l
}

func (l *interactionLayer) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

func (l *interactionLayer) MouseDown(e *desktop.MouseEvent) {
	if l.onDown != nil {
		l.onDown(e.Position)
	}
}

func (l *interactionLayer) MouseUp(e *desktop.MouseEvent) {
	if l.onUp != nil {
		l.onUp(e.Position)
	}
}

func (l *interactionLayer) Dragged(e *fyne.DragEvent) {
	if l.onDrag != nil {
		l.onDrag(e.Position)
	}
}

func (l *interactionLayer) DragEnd() {}

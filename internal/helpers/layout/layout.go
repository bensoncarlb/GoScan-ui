// layout is a package to structure content into pre-defined layouts
package layout

import (
	"fyne.io/fyne/v2"
)

const defaultDividerWidth = 200

// OneByThree is a three-pane layout with a header.
type OneByThree struct {
	left   fyne.CanvasObject
	center fyne.CanvasObject
	right  fyne.CanvasObject
	header fyne.CanvasObject
}

// NewOneByThree returns a OneByThree layout with the given panes.
func NewOneByThree(left, center, right, header fyne.CanvasObject) *OneByThree {
	return &OneByThree{left: left, center: center, right: right, header: header}
}

// Layout positions the header across the top and the three panes in columns.
func (l *OneByThree) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	headerHeight := float32(0)
	if l.header != nil {
		headerHeight = l.header.MinSize().Height
		l.header.Resize(fyne.NewSize(size.Width, headerHeight))
		l.header.Move(fyne.NewPos(0, 0))
	}

	bodyHeight := size.Height - headerHeight
	bodyY := headerHeight

	colWidth := (size.Width - 2*defaultDividerWidth) / 3
	if colWidth < 0 {
		colWidth = 0
	}

	if l.left != nil {
		l.left.Resize(fyne.NewSize(colWidth, bodyHeight))
		l.left.Move(fyne.NewPos(0, bodyY))
	}
	if l.center != nil {
		l.center.Resize(fyne.NewSize(colWidth, bodyHeight))
		l.center.Move(fyne.NewPos(colWidth+defaultDividerWidth, bodyY))
	}
	if l.right != nil {
		l.right.Resize(fyne.NewSize(colWidth, bodyHeight))
		l.right.Move(fyne.NewPos(2*(colWidth+defaultDividerWidth), bodyY))
	}
}

// MinSize returns the minimum size required to lay out the panes.
func (l *OneByThree) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w := float32(0)
	h := float32(0)
	if l.header != nil {
		s := l.header.MinSize()
		w = s.Width
		h = s.Height
	}

	bodyW := float32(0)
	bodyH := float32(0)
	for _, o := range []fyne.CanvasObject{l.left, l.center, l.right} {
		if o != nil {
			s := o.MinSize()
			bodyW += s.Width
			if s.Height > bodyH {
				bodyH = s.Height
			}
		}
	}
	bodyW += 2 * defaultDividerWidth
	if bodyW > w {
		w = bodyW
	}

	return fyne.NewSize(w, h+bodyH)
}

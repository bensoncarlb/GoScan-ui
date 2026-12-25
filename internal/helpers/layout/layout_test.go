package layout

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

func rect(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func TestMinSize_Empty(t *testing.T) {
	l := NewOneByThree(nil, nil, nil, nil)
	got := l.MinSize(nil)
	want := fyne.NewSize(400, 0) // 2 * defaultDividerWidth
	if got != want {
		t.Fatalf("MinSize() = %v, want %v", got, want)
	}
}

func TestMinSize_WithPanes(t *testing.T) {
	l := NewOneByThree(rect(100, 50), rect(200, 80), rect(300, 60), rect(500, 20))
	got := l.MinSize(nil)
	// bodyW = 100+200+300 + 2*200 = 1000; header w = 500; max = 1000
	// bodyH = max(50,80,60) = 80; header h = 20; total h = 100
	want := fyne.NewSize(1000, 100)
	if got != want {
		t.Fatalf("MinSize() = %v, want %v", got, want)
	}
}

func TestLayout_Positions(t *testing.T) {
	left := rect(100, 50)
	center := rect(100, 50)
	right := rect(100, 50)
	header := rect(100, 20)

	l := NewOneByThree(left, center, right, header)
	l.Layout(nil, fyne.NewSize(1000, 500))

	if header.Position() != fyne.NewPos(0, 0) {
		t.Fatalf("header position = %v, want (0,0)", header.Position())
	}
	if header.Size() != fyne.NewSize(1000, 20) {
		t.Fatalf("header size = %v, want (1000,20)", header.Size())
	}

	// colWidth = (1000 - 400) / 3 = 200; bodyHeight = 500 - 20 = 480
	if left.Position() != fyne.NewPos(0, 20) {
		t.Fatalf("left position = %v, want (0,20)", left.Position())
	}
	if left.Size() != fyne.NewSize(200, 480) {
		t.Fatalf("left size = %v, want (200,480)", left.Size())
	}

	if center.Position() != fyne.NewPos(400, 20) {
		t.Fatalf("center position = %v, want (400,20)", center.Position())
	}
	if center.Size() != fyne.NewSize(200, 480) {
		t.Fatalf("center size = %v, want (200,480)", center.Size())
	}

	if right.Position() != fyne.NewPos(800, 20) {
		t.Fatalf("right position = %v, want (800,20)", right.Position())
	}
	if right.Size() != fyne.NewSize(200, 480) {
		t.Fatalf("right size = %v, want (200,480)", right.Size())
	}
}

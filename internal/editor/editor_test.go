package editor

import (
	"image"
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	imgutil "github.com/bensoncarlb/GoScan-ui/internal/helpers/image"
)

func TestMain(m *testing.M) {
	test.NewApp()
	os.Exit(m.Run())
}

func TestCloneRegions(t *testing.T) {
	src := []region{
		{name: "a", rect: image.Rect(0, 0, 10, 10)},
		{name: "b", rect: image.Rect(5, 5, 20, 20)},
	}

	dst := cloneRegions(src)

	if len(dst) != len(src) {
		t.Fatalf("len = %d, want %d", len(dst), len(src))
	}
	for i := range src {
		if dst[i] != src[i] {
			t.Fatalf("dst[%d] = %+v, want %+v", i, dst[i], src[i])
		}
	}

	// Mutating the clone must not affect the source.
	dst[0].name = "changed"
	dst[0].rect = image.Rect(0, 0, 1, 1)
	if src[0].name != "a" {
		t.Fatalf("src[0].name = %q, want a (clone must be independent)", src[0].name)
	}
	if src[0].rect != image.Rect(0, 0, 10, 10) {
		t.Fatalf("src[0].rect = %v, want original", src[0].rect)
	}
}

func TestCloneRegions_Empty(t *testing.T) {
	dst := cloneRegions(nil)
	if dst == nil {
		t.Fatal("cloneRegions(nil) = nil, want non-nil empty slice")
	}
	if len(dst) != 0 {
		t.Fatalf("len = %d, want 0", len(dst))
	}
}

// TestRegionListItemStructure guards the object ordering that the region list
// updateItem closure depends on. container.NewBorder stores center objects
// first, then top/bottom/left/right, so the entry is Objects[0] and the
// delete button is Objects[1].
func TestRegionListItemStructure(t *testing.T) {
	entry := widget.NewEntry()
	entry.SetPlaceHolder("Field name")
	del := widget.NewButtonWithIcon("", theme.DeleteIcon(), nil)
	border := container.NewBorder(nil, nil, nil, del, entry)

	if len(border.Objects) != 2 {
		t.Fatalf("len(Objects) = %d, want 2", len(border.Objects))
	}
	if _, ok := border.Objects[0].(*widget.Entry); !ok {
		t.Fatalf("Objects[0] = %T, want *widget.Entry", border.Objects[0])
	}
	if _, ok := border.Objects[1].(*widget.Button); !ok {
		t.Fatalf("Objects[1] = %T, want *widget.Button", border.Objects[1])
	}
}

// TestSampleImageLoadAndScale verifies the editor can load the bundled sample
// image and computes a sane display scale for it.
func TestSampleImageLoadAndScale(t *testing.T) {
	img, err := imgutil.Load("../../test/sample.png")
	if err != nil {
		t.Fatalf("Load(sample.png) error: %v", err)
	}

	b := img.Bounds()
	if b.Dx() != 1275 || b.Dy() != 1650 {
		t.Fatalf("sample.png size = %dx%d, want 1275x1650", b.Dx(), b.Dy())
	}

	size := fyne.NewSize(float32(b.Dx()), float32(b.Dy()))
	displaySize, scale := imgutil.Fit(size, 1000, 800)

	if scale <= 0 || scale >= 1 {
		t.Fatalf("scale = %v, want value in (0,1)", scale)
	}
	if displaySize.Height != 800 {
		t.Fatalf("displaySize.Height = %v, want 800", displaySize.Height)
	}
}

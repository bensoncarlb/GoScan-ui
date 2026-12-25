// field is a package for drawing and managing meta data of a data field from a Document Type
package field

import (
	"image"

	"github.com/bensoncarlb/GoScan/structs"
)

// Field represents a data field and its overlay region on a document.
type Field struct {
	DocType       structs.DocumentType
	OverlayRegion image.Rectangle
}

// RegionRow tracks a region being defined by a pair of clicks.
type RegionRow struct {
	Name string
	X1   float32
	Y1   float32
	X2   float32
	Y2   float32
}

// StandardizeRegion normalizes a region so the second point is always
// further down/right than the first.
func StandardizeRegion(r *RegionRow, x, y float32) {
	if r.X1 > x {
		r.X1, r.X2 = x, r.X1
	} else {
		r.X2 = x
	}

	if r.Y1 > y {
		r.Y1, r.Y2 = y, r.Y1
	} else {
		r.Y2 = y
	}
}

// DeleteRegion removes the region at index i from the slice, shifting the
// remaining elements left and zeroing the trailing slot.
func DeleteRegion(s []RegionRow, i int) []RegionRow {
	if i < 0 || i >= len(s) {
		return s
	}

	copy(s[i:], s[i+1:])
	s[len(s)-1] = RegionRow{}
	return s
}

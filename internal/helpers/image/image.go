// image is a package for loading, decoding, and scaling images
package image

import (
	"bytes"
	stdimage "image"
	_ "image/png"
	"os"
	"strings"

	"fyne.io/fyne/v2"
)

// Load decodes an image from the given file path.
func Load(path string) (stdimage.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := stdimage.Decode(f)
	if err != nil {
		return nil, err
	}
	return img, nil
}

// Decode decodes an image from raw bytes.
func Decode(data []byte) (stdimage.Image, error) {
	img, _, err := stdimage.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return img, nil
}

// Size returns the pixel dimensions of the image at the given path.
func Size(path string) fyne.Size {
	if strings.TrimSpace(path) == "" {
		return fyne.NewSize(100, 100)
	}

	img, err := Load(path)
	if err != nil {
		return fyne.NewSize(100, 100)
	}

	b := img.Bounds()
	return fyne.NewSize(float32(b.Dx()), float32(b.Dy()))
}

// Fit returns the size scaled to fit within the given maximum dimensions,
// along with the scale factor applied.
func Fit(size fyne.Size, maxWidth, maxHeight float32) (fyne.Size, float32) {
	scale := float32(1.0)
	if size.Height > maxHeight || size.Width > maxWidth {
		scale = maxHeight / size.Height
	}
	return fyne.NewSize(size.Width*scale, size.Height*scale), scale
}

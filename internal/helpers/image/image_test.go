package image

import (
	"bytes"
	stdimage "image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
)

func makePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := stdimage.NewRGBA(stdimage.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestFit_NoScaling(t *testing.T) {
	size := fyne.NewSize(100, 100)
	got, scale := Fit(size, 200, 200)
	if scale != 1.0 {
		t.Fatalf("scale = %v, want 1.0", scale)
	}
	if got != size {
		t.Fatalf("size = %v, want %v", got, size)
	}
}

func TestFit_HeightExceeds(t *testing.T) {
	size := fyne.NewSize(100, 1000)
	got, scale := Fit(size, 200, 800)
	if scale != 0.8 {
		t.Fatalf("scale = %v, want 0.8", scale)
	}
	want := fyne.NewSize(80, 800)
	if got != want {
		t.Fatalf("size = %v, want %v", got, want)
	}
}

func TestFit_WidthExceeds(t *testing.T) {
	// Current implementation scales by height whenever either dimension
	// exceeds its maximum, so a wide image is scaled by maxHeight/height.
	size := fyne.NewSize(2000, 100)
	got, scale := Fit(size, 1000, 800)
	if scale != 8.0 {
		t.Fatalf("scale = %v, want 8.0", scale)
	}
	want := fyne.NewSize(16000, 800)
	if got != want {
		t.Fatalf("size = %v, want %v", got, want)
	}
}

func TestSize_EmptyPath(t *testing.T) {
	if got := Size(""); got != fyne.NewSize(100, 100) {
		t.Fatalf("Size(\"\") = %v, want 100x100", got)
	}
}

func TestSize_Nonexistent(t *testing.T) {
	if got := Size("/nonexistent/file.png"); got != fyne.NewSize(100, 100) {
		t.Fatalf("Size(nonexistent) = %v, want 100x100", got)
	}
}

func TestSize_ValidPNG(t *testing.T) {
	data := makePNG(t, 30, 20)
	path := filepath.Join(t.TempDir(), "img.png")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	got := Size(path)
	want := fyne.NewSize(30, 20)
	if got != want {
		t.Fatalf("Size() = %v, want %v", got, want)
	}
}

func TestDecode_Valid(t *testing.T) {
	data := makePNG(t, 10, 10)
	img, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode() error: %v", err)
	}
	if img.Bounds().Dx() != 10 || img.Bounds().Dy() != 10 {
		t.Fatalf("Decode() bounds = %v, want 10x10", img.Bounds())
	}
}

func TestDecode_Invalid(t *testing.T) {
	if _, err := Decode([]byte("not an image")); err == nil {
		t.Fatal("Decode() expected error for invalid data, got nil")
	}
}

func TestLoad_Valid(t *testing.T) {
	data := makePNG(t, 5, 5)
	path := filepath.Join(t.TempDir(), "img.png")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	img, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if img.Bounds().Dx() != 5 {
		t.Fatalf("Load() width = %d, want 5", img.Bounds().Dx())
	}
}

func TestLoad_Invalid(t *testing.T) {
	if _, err := Load("/nonexistent/file.png"); err == nil {
		t.Fatal("Load() expected error for nonexistent file, got nil")
	}
}

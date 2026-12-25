package editor

import (
	"image"
	"testing"
)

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

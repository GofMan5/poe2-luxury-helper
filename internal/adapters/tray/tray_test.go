package tray

import (
	"bytes"
	"image/png"
	"testing"
)

func TestBuildDiamondPNG(t *testing.T) {
	data := buildDiamondPNG()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("invalid tray PNG: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != 32 || b.Dy() != 32 {
		t.Fatalf("expected 32x32 PNG, got %dx%d", b.Dx(), b.Dy())
	}
}

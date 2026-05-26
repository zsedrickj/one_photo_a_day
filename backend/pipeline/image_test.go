package pipeline

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

func TestProcessImage(t *testing.T) {
	err := os.MkdirAll("testdata/output", 0755)
	if err != nil {
		t.Fatalf("failed to create output dir: %v", err)
	}

	out, err := ProcessImage(
		"testdata/sample.jpg",
		"testdata/output",
		"result",
	)

	if err != nil {
		t.Fatalf("ProcessImage failed: %v", err)
	}

	t.Logf("Output saved to: %s", out)
}

func TestOutputHas16Colors(t *testing.T) {
	err := os.MkdirAll("testdata/output", 0755)
	if err != nil {
		t.Fatalf("failed to create output dir: %v", err)
	}

	_, err = ProcessImage(
		"testdata/sample.jpg",
		"testdata/output",
		"result_colorcheck",
	)
	if err != nil {
		t.Fatalf("ProcessImage failed: %v", err)
	}

	f, err := os.Open("testdata/output/result_colorcheck.png")
	if err != nil {
		t.Fatalf("failed to open output: %v", err)
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("failed to decode output: %v", err)
	}

	colors := map[color.Color]bool{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			colors[img.At(x, y)] = true
		}
	}

	t.Logf("Unique colors found: %d", len(colors))

	if len(colors) > 16 {
		t.Errorf("FAIL: Expected max 16 colors, got %d", len(colors))
	} else {
		t.Logf("PASS: %d colors — within 16 color limit", len(colors))
	}
}

func TestMedianCutQuantize(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 2), uint8(y * 2), 100, 255})
		}
	}

	palette := medianCutQuantize(img, 16)

	if len(palette) != 16 {
		t.Errorf("FAIL: Expected 16 colors, got %d", len(palette))
	} else {
		t.Logf("PASS: Palette has exactly %d colors", len(palette))
	}
}
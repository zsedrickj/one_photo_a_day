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

func TestResizeIfExceedsMaxWidth(t *testing.T) {
	err := os.MkdirAll("testdata/output", 0755)
	if err != nil {
		t.Fatalf("failed to create dirs: %v", err)
	}

	// Gumawa ng synthetic 2000x1000 image — lalagpas sa 1600px limit
	src := image.NewRGBA(image.Rect(0, 0, 2000, 1000))
	for y := 0; y < 1000; y++ {
		for x := 0; x < 2000; x++ {
			src.Set(x, y, color.RGBA{uint8(x % 255), uint8(y % 255), 100, 255})
		}
	}

	// I-save bilang PNG para ma-feed sa ProcessImage
	inPath := "testdata/output/wide_input.png"
	f, err := os.Create(inPath)
	if err != nil {
		t.Fatalf("failed to create test input: %v", err)
	}
	if err := png.Encode(f, src); err != nil {
		f.Close()
		t.Fatalf("failed to encode test input: %v", err)
	}
	f.Close()

	_, err = ProcessImage(inPath, "testdata/output", "wide_result")
	if err != nil {
		t.Fatalf("ProcessImage failed: %v", err)
	}

	// Buksan ang output at i-check ang width
	outFile, err := os.Open("testdata/output/wide_result.png")
	if err != nil {
		t.Fatalf("failed to open output: %v", err)
	}
	defer outFile.Close()

	outImg, err := png.Decode(outFile)
	if err != nil {
		t.Fatalf("failed to decode output: %v", err)
	}

	gotWidth := outImg.Bounds().Dx()
	if gotWidth > 1600 {
		t.Errorf("FAIL: Expected width <= 1600, got %d", gotWidth)
	} else {
		t.Logf("PASS: Output width is %d — within 1600px limit", gotWidth)
	}
}

func TestNoResizeIfWithinMaxWidth(t *testing.T) {
	err := os.MkdirAll("testdata/output", 0755)
	if err != nil {
		t.Fatalf("failed to create dirs: %v", err)
	}

	// Gumawa ng 800x600 image — hindi dapat i-resize
	src := image.NewRGBA(image.Rect(0, 0, 800, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 800; x++ {
			src.Set(x, y, color.RGBA{uint8(x % 255), uint8(y % 255), 150, 255})
		}
	}

	inPath := "testdata/output/small_input.png"
	f, err := os.Create(inPath)
	if err != nil {
		t.Fatalf("failed to create test input: %v", err)
	}
	if err := png.Encode(f, src); err != nil {
		f.Close()
		t.Fatalf("failed to encode test input: %v", err)
	}
	f.Close()

	_, err = ProcessImage(inPath, "testdata/output", "small_result")
	if err != nil {
		t.Fatalf("ProcessImage failed: %v", err)
	}

	outFile, err := os.Open("testdata/output/small_result.png")
	if err != nil {
		t.Fatalf("failed to open output: %v", err)
	}
	defer outFile.Close()

	outImg, err := png.Decode(outFile)
	if err != nil {
		t.Fatalf("failed to decode output: %v", err)
	}

	gotWidth := outImg.Bounds().Dx()
	if gotWidth != 800 {
		t.Errorf("FAIL: Expected width to stay 800, got %d", gotWidth)
	} else {
		t.Logf("PASS: Width unchanged at %d — no resize triggered", gotWidth)
	}
}
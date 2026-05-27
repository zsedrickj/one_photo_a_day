package pipeline

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/disintegration/imaging"

	_ "golang.org/x/image/webp"
)

// =========================
// PIPELINE OVERVIEW
// =========================
// This package converts any uploaded image into a stylized 16-color
// pixel-art PNG using two techniques:
//
//   1. Median Cut Quantization — analyzes the image and picks the 16
//      most representative colors from the actual image content.
//
//   2. Bayer Ordered Dithering — uses a 4x4 threshold matrix to simulate
//      color gradients using only the 16 palette colors, giving the image
//      a retro dithered look.
//
// Entry point: ProcessImage(inputPath, outputDir, filename)
// =========================

const maxWidth = 1600

// =========================
// BAYER MATRIX (4x4 ordered dithering)
// =========================
// A 4x4 grid of threshold values used to determine how much noise
// to add to each pixel before snapping it to the nearest palette color.
// This creates a dithered pattern that simulates smooth gradients
// using a limited color palette.
var bayerMatrix4x4 = [4][4]float64{
	{0, 8, 2, 10},
	{12, 4, 14, 6},
	{3, 11, 1, 9},
	{15, 7, 13, 5},
}

// bayerThreshold returns the dither offset for a pixel at (x, y).
// The result is in the range [-0.5, +0.5], scaled later by a spread factor.
func bayerThreshold(x, y int) float64 {
	return (bayerMatrix4x4[y%4][x%4]/16.0 - 0.5)
}

// =========================
// MEDIAN CUT QUANTIZATION
// =========================
// Median cut is a color quantization algorithm that reduces an image
// to N colors by repeatedly splitting the largest color bucket in half
// along its widest color channel (R, G, or B).
//
// Steps:
//   1. Collect all pixels from the image into one bucket.
//   2. Find the bucket with the largest color range.
//   3. Sort that bucket by its dominant channel and split it at the median.
//   4. Repeat until we have N buckets.
//   5. Average each bucket's pixels to get the final palette color.

type colorBucket struct {
	pixels []color.RGBA
}

// toRGBA converts any color.Color to a flat color.RGBA value.
func toRGBA(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

// medianCutQuantize analyzes the image and returns a palette of numColors
// colors that best represent the image's actual color distribution.
// Transparent pixels (alpha < 128) are ignored.
func medianCutQuantize(img image.Image, numColors int) color.Palette {
	bounds := img.Bounds()
	pixels := make([]color.RGBA, 0, bounds.Dx()*bounds.Dy())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			px := toRGBA(img.At(x, y))
			if px.A < 128 {
				continue // skip transparent pixels
			}
			pixels = append(pixels, px)
		}
	}

	buckets := []colorBucket{{pixels: pixels}}

	for len(buckets) < numColors {
		// Find the bucket with the largest color range that can still be split
		maxRange := -1.0
		maxIdx := -1
		for i, b := range buckets {
			if len(b.pixels) <= 1 {
				continue
			}
			r := channelRange(b.pixels)
			if r > maxRange {
				maxRange = r
				maxIdx = i
			}
		}

		// Stop early if no bucket can be split further
		if maxIdx < 0 {
			break
		}

		// Remove the chosen bucket and split it into two
		b := buckets[maxIdx]
		buckets = append(buckets[:maxIdx], buckets[maxIdx+1:]...)

		rMin, rMax, gMin, gMax, bMin, bMax := channelMinMax(b.pixels)
		rRange := float64(rMax - rMin)
		gRange := float64(gMax - gMin)
		bRange := float64(bMax - bMin)

		// Sort by the channel with the widest range so the split is meaningful.
		// Uses sort.Slice (O n log n) instead of insertion sort (O n²)
		// for much better performance on large buckets.
		channel := 0 // default: sort by Red
		if gRange >= rRange && gRange >= bRange {
			channel = 1 // sort by Green
		} else if bRange >= rRange && bRange >= gRange {
			channel = 2 // sort by Blue
		}
		sort.Slice(b.pixels, func(i, j int) bool {
			return channelVal(b.pixels[i], channel) < channelVal(b.pixels[j], channel)
		})

		// Split at the median
		mid := len(b.pixels) / 2
		buckets = append(buckets, colorBucket{pixels: b.pixels[:mid]})
		buckets = append(buckets, colorBucket{pixels: b.pixels[mid:]})
	}

	// Average each bucket's pixels to produce one representative color per bucket
	palette := make(color.Palette, 0, numColors)
	for _, b := range buckets {
		palette = append(palette, averageColor(b.pixels))
	}
	return palette
}

// channelRange returns the maximum color range across R, G, and B
// channels in a slice of pixels. Used to pick which bucket to split next.
func channelRange(pixels []color.RGBA) float64 {
	rMin, rMax, gMin, gMax, bMin, bMax := channelMinMax(pixels)
	rR := float64(rMax - rMin)
	gR := float64(gMax - gMin)
	bR := float64(bMax - bMin)
	return math.Max(rR, math.Max(gR, bR))
}

// channelMinMax returns the min and max values for each of the R, G, B
// channels across all pixels in the slice.
func channelMinMax(pixels []color.RGBA) (rMin, rMax, gMin, gMax, bMin, bMax uint8) {
	rMin, gMin, bMin = 255, 255, 255
	for _, p := range pixels {
		if p.R < rMin {
			rMin = p.R
		}
		if p.R > rMax {
			rMax = p.R
		}
		if p.G < gMin {
			gMin = p.G
		}
		if p.G > gMax {
			gMax = p.G
		}
		if p.B < bMin {
			bMin = p.B
		}
		if p.B > bMax {
			bMax = p.B
		}
	}
	return
}

// channelVal returns the value of a single color channel from a pixel.
// 0 = Red, 1 = Green, 2 = Blue.
func channelVal(p color.RGBA, ch int) uint8 {
	switch ch {
	case 1:
		return p.G
	case 2:
		return p.B
	default:
		return p.R
	}
}

// averageColor computes the mean R, G, B values across all pixels
// in a bucket and returns it as a single representative color.
func averageColor(pixels []color.RGBA) color.Color {
	if len(pixels) == 0 {
		return color.Black
	}
	var rSum, gSum, bSum int64
	for _, p := range pixels {
		rSum += int64(p.R)
		gSum += int64(p.G)
		bSum += int64(p.B)
	}
	n := int64(len(pixels))
	return color.RGBA{uint8(rSum / n), uint8(gSum / n), uint8(bSum / n), 255}
}

// =========================
// NEAREST COLOR LOOKUP
// =========================
// Finds the closest color in the palette to a given pixel using
// Euclidean distance in RGB space (no perceptual weighting).
func nearestColorIndex(palette color.Palette, target color.RGBA) uint8 {
	minDist := math.MaxFloat64
	var idx uint8
	for i, c := range palette {
		pr, pg, pb, _ := c.RGBA()
		dr := float64(pr>>8) - float64(target.R)
		dg := float64(pg>>8) - float64(target.G)
		db := float64(pb>>8) - float64(target.B)
		dist := dr*dr + dg*dg + db*db
		if dist < minDist {
			minDist = dist
			idx = uint8(i)
		}
	}
	return idx
}

// =========================
// BAYER DITHERING
// =========================
// Applies ordered dithering to the image using the pre-built palette.
// For each pixel, a threshold offset from the Bayer matrix is added to
// the pixel's RGB values before snapping to the nearest palette color.
// This breaks up solid color bands and creates a retro stippled effect.
func applyBayerDithering(src image.Image, palette color.Palette) *image.Paletted {
	bounds := src.Bounds()
	dst := image.NewPaletted(bounds, palette)

	// spread controls how strong the dithering effect is.
	// Higher values = more visible dithering pattern.
	spread := 32.0

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := src.At(x, y).RGBA()

			// Add the Bayer threshold offset to each channel
			threshold := bayerThreshold(x, y) * spread

			nr := clamp(float64(r>>8) + threshold)
			ng := clamp(float64(g>>8) + threshold)
			nb := clamp(float64(b>>8) + threshold)

			dithered := color.RGBA{nr, ng, nb, 255}
			dst.SetColorIndex(x, y, nearestColorIndex(palette, dithered))
		}
	}

	return dst
}

// clamp ensures a float64 value stays within the valid uint8 range [0, 255].
func clamp(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// =========================
// MAIN PIPELINE ENTRY POINT
// =========================
// ProcessImage is the single public function of this package.
// It takes an uploaded image file, converts it to a 16-color dithered
// PNG, saves it to outputDir, and returns the public URL path.
//
// Parameters:
//   - inputPath  : full path to the temporary uploaded file
//   - outputDir  : directory where the processed PNG will be saved
//   - filename   : output filename without extension (e.g. "post_42")
//
// Returns:
//   - string : public URL path to the processed image (e.g. /uploads/processed/post_42.png)
//   - error  : non-nil if any step fails (decode, resize, quantize, encode)
func ProcessImage(inputPath, outputDir, filename string) (string, error) {

	// Open and decode the source image (supports JPEG, PNG, GIF, WebP)
	f, err := os.Open(inputPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return "", err
	}

	// Downscale if wider than maxWidth to keep file sizes reasonable
	if src.Bounds().Dx() > maxWidth {
		src = imaging.Resize(src, maxWidth, 0, imaging.Lanczos)
	}

	// Build a 16-color palette from the image's actual colors
	palette := medianCutQuantize(src, 16)

	// Apply Bayer dithering using the generated palette
	dst := applyBayerDithering(src, palette)

	// Save the result as a PNG with maximum compression
	outPath := filepath.Join(outputDir, filename+".png")
	outFile, err := os.Create(outPath)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(outFile, dst); err != nil {
		return "", err
	}

	return "/uploads/processed/" + filename + ".png", nil
}
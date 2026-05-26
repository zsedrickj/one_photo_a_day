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

const maxWidth = 1600

// =========================
// BAYER MATRIX (4x4 ordered dithering)
// =========================
var bayerMatrix4x4 = [4][4]float64{
	{0, 8, 2, 10},
	{12, 4, 14, 6},
	{3, 11, 1, 9},
	{15, 7, 13, 5},
}

func bayerThreshold(x, y int) float64 {
	return (bayerMatrix4x4[y%4][x%4]/16.0 - 0.5)
}

// =========================
// MEDIAN CUT QUANTIZATION
// =========================

type colorBucket struct {
	pixels []color.RGBA
}

func toRGBA(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

func medianCutQuantize(img image.Image, numColors int) color.Palette {
	bounds := img.Bounds()
	pixels := make([]color.RGBA, 0, bounds.Dx()*bounds.Dy())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			px := toRGBA(img.At(x, y))
			if px.A < 128 {
				continue
			}
			pixels = append(pixels, px)
		}
	}

	buckets := []colorBucket{{pixels: pixels}}

	for len(buckets) < numColors {
		// Hanapin ang bucket na may pinakamalaking color range
		// at may higit sa 1 pixel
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

		// Kung walang bucket na mahahati pa, tigilan na
		if maxIdx < 0 {
			break
		}

		b := buckets[maxIdx]
		buckets = append(buckets[:maxIdx], buckets[maxIdx+1:]...)

		rMin, rMax, gMin, gMax, bMin, bMax := channelMinMax(b.pixels)
		rRange := float64(rMax - rMin)
		gRange := float64(gMax - gMin)
		bRange := float64(bMax - bMin)

		// FIX: sort.Slice (O n log n) — pinalitan ang insertion sort (O n²)
		// na sobrang bagal sa malaking buckets
		channel := 0
		if gRange >= rRange && gRange >= bRange {
			channel = 1
		} else if bRange >= rRange && bRange >= gRange {
			channel = 2
		}
		sort.Slice(b.pixels, func(i, j int) bool {
			return channelVal(b.pixels[i], channel) < channelVal(b.pixels[j], channel)
		})

		mid := len(b.pixels) / 2
		buckets = append(buckets, colorBucket{pixels: b.pixels[:mid]})
		buckets = append(buckets, colorBucket{pixels: b.pixels[mid:]})
	}

	palette := make(color.Palette, 0, numColors)
	for _, b := range buckets {
		palette = append(palette, averageColor(b.pixels))
	}
	return palette
}

func channelRange(pixels []color.RGBA) float64 {
	rMin, rMax, gMin, gMax, bMin, bMax := channelMinMax(pixels)
	rR := float64(rMax - rMin)
	gR := float64(gMax - gMin)
	bR := float64(bMax - bMin)
	return math.Max(rR, math.Max(gR, bR))
}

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
// NEAREST COLOR — pure RGB Euclidean distance
// =========================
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
func applyBayerDithering(src image.Image, palette color.Palette) *image.Paletted {
	bounds := src.Bounds()
	dst := image.NewPaletted(bounds, palette)

	spread := 32.0

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := src.At(x, y).RGBA()

			threshold := bayerThreshold(x, y) * spread

			nr := clamp(float64(r>>8)+threshold)
			ng := clamp(float64(g>>8)+threshold)
			nb := clamp(float64(b>>8)+threshold)

			dithered := color.RGBA{nr, ng, nb, 255}
			dst.SetColorIndex(x, y, nearestColorIndex(palette, dithered))
		}
	}

	return dst
}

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
// MAIN PIPELINE ENTRY
// =========================
func ProcessImage(inputPath, outputDir, filename string) (string, error) {

	f, err := os.Open(inputPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return "", err
	}

	if src.Bounds().Dx() > maxWidth {
		src = imaging.Resize(src, maxWidth, 0, imaging.Lanczos)
	}

	palette := medianCutQuantize(src, 16)

	dst := applyBayerDithering(src, palette)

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
package pipeline

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	_ "image/gif"
	_ "image/jpeg"

	_ "github.com/chai2010/webp" // Register WebP decoder
	"github.com/disintegration/imaging"
)

const maxWidth = 1600

// ProcessImage takes an uploaded file path, processes it through the
// 16-color pipeline, and saves the result to the output directory.
// Returns the relative URL path for storing in DB.
func ProcessImage(inputPath, outputDir, filename string) (string, error) {
    // Step 1: Open and decode the image
    f, err := os.Open(inputPath)
    if err != nil {
        return "", fmt.Errorf("open input: %w", err)
    }
    defer f.Close()

    src, _, err := image.Decode(f)
    if err != nil {
        return "", fmt.Errorf("decode image: %w", err)
    }

    // Step 2: Resize if width exceeds 1600px
    bounds := src.Bounds()
    if bounds.Dx() > maxWidth {
        src = imaging.Resize(src, maxWidth, 0, imaging.Lanczos)
    }

    // Step 3: Quantize to 16 colors using median cut
    palette := buildPalette(src, 16)

    // Step 4: Apply Bayer dithering and create paletted image
    palettedImg := applyBayerDithering(src, palette)

    // Step 5: Encode as PNG with best compression
    outPath := filepath.Join(outputDir, filename+".png")
    outFile, err := os.Create(outPath)
    if err != nil {
        return "", fmt.Errorf("create output file: %w", err)
    }
    defer outFile.Close()

    encoder := png.Encoder{CompressionLevel: png.BestCompression}
    if err := encoder.Encode(outFile, palettedImg); err != nil {
        return "", fmt.Errorf("encode PNG: %w", err)
    }

    return "/uploads/" + filename + ".png", nil
}

// buildPalette performs a simple median-cut color quantization.
func buildPalette(img image.Image, numColors int) color.Palette {
    bounds := img.Bounds()
    pixels := make([]color.RGBA, 0, bounds.Dx()*bounds.Dy())

    for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
        for x := bounds.Min.X; x < bounds.Max.X; x++ {
            r, g, b, a := img.At(x, y).RGBA()
            pixels = append(pixels, color.RGBA{
                R: uint8(r >> 8),
                G: uint8(g >> 8),
                B: uint8(b >> 8),
                A: uint8(a >> 8),
            })
        }
    }

    return medianCut(pixels, numColors)
}

// medianCut recursively splits the color space to build a palette.
func medianCut(pixels []color.RGBA, n int) color.Palette {
    if n <= 1 || len(pixels) == 0 {
        if len(pixels) == 0 {
            return color.Palette{color.RGBA{0, 0, 0, 255}}
        }
        // Average the remaining pixels
        var rSum, gSum, bSum uint64
        for _, p := range pixels {
            rSum += uint64(p.R)
            gSum += uint64(p.G)
            bSum += uint64(p.B)
        }
        count := uint64(len(pixels))
        return color.Palette{color.RGBA{
            R: uint8(rSum / count),
            G: uint8(gSum / count),
            B: uint8(bSum / count),
            A: 255,
        }}
    }

    // Find the channel with greatest range
    var minR, minG, minB uint8 = 255, 255, 255
    var maxR, maxG, maxB uint8 = 0, 0, 0
    for _, p := range pixels {
        if p.R < minR { minR = p.R }
        if p.R > maxR { maxR = p.R }
        if p.G < minG { minG = p.G }
        if p.G > maxG { maxG = p.G }
        if p.B < minB { minB = p.B }
        if p.B > maxB { maxB = p.B }
    }
    rRange := int(maxR) - int(minR)
    gRange := int(maxG) - int(minG)
    bRange := int(maxB) - int(minB)

    // Sort along the widest channel and split at median
    sortChannel := 0 // 0=R, 1=G, 2=B
    if gRange >= rRange && gRange >= bRange { sortChannel = 1 }
    if bRange >= rRange && bRange >= gRange { sortChannel = 2 }

    // Simple insertion sort (small palette, acceptable performance)
    for i := 1; i < len(pixels); i++ {
        key := pixels[i]
        j := i - 1
        for j >= 0 && channelVal(pixels[j], sortChannel) > channelVal(key, sortChannel) {
            pixels[j+1] = pixels[j]
            j--
        }
        pixels[j+1] = key
    }

    mid := len(pixels) / 2
    left := medianCut(pixels[:mid], n/2)
    right := medianCut(pixels[mid:], n-n/2)

    return append(left, right...)
}

func channelVal(p color.RGBA, ch int) uint8 {
    switch ch {
    case 1: return p.G
    case 2: return p.B
    default: return p.R
    }
}

// Bayer 4x4 dithering matrix (normalized 0..1)
var bayerMatrix = [4][4]float64{
    { 0/16.0,  8/16.0,  2/16.0, 10/16.0},
    {12/16.0,  4/16.0, 14/16.0,  6/16.0},
    { 3/16.0, 11/16.0,  1/16.0,  9/16.0},
    {15/16.0,  7/16.0, 13/16.0,  5/16.0},
}

// applyBayerDithering converts a full-color image to a 16-color paletted image
// using ordered (Bayer) dithering.
func applyBayerDithering(src image.Image, palette color.Palette) *image.Paletted {
    bounds := src.Bounds()
    dst := image.NewPaletted(bounds, palette)
    draw.Draw(dst, bounds, image.Transparent, image.Point{}, draw.Src)

    for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
        for x := bounds.Min.X; x < bounds.Max.X; x++ {
            r, g, b, _ := src.At(x, y).RGBA()
            threshold := bayerMatrix[y%4][x%4]

            // Add Bayer threshold to each channel (scale 0..255)
            nr := clampU8(float64(r>>8) + threshold*32 - 16)
            ng := clampU8(float64(g>>8) + threshold*32 - 16)
            nb := clampU8(float64(b>>8) + threshold*32 - 16)

            adjusted := color.RGBA{R: nr, G: ng, B: nb, A: 255}
            dst.SetColorIndex(x, y, uint8(palette.Index(adjusted)))
        }
    }
    return dst
}

func clampU8(v float64) uint8 {
    if v < 0 { return 0 }
    if v > 255 { return 255 }
    return uint8(v)
}
package render

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"strings"
)

// NormalizeDither returns a canonical dither mode: "", "1bit", or "7color".
func NormalizeDither(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1bit", "bw", "mono", "monochrome":
		return "1bit"
	case "7color", "7-color", "spectra", "acep", "inky":
		return "7color"
	default:
		return ""
	}
}

// NormalizeFormat returns a canonical image format: "png" or "bmp".
func NormalizeFormat(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "bmp") {
		return "bmp"
	}
	return "png"
}

var palette1Bit = color.Palette{
	color.RGBA{R: 0, G: 0, B: 0, A: 255},
	color.RGBA{R: 255, G: 255, B: 255, A: 255},
}

// Standard 7-color ACeP / Spectra palette used by Pimoroni Inky Impression and Waveshare 7-color panels.
var palette7Color = color.Palette{
	color.RGBA{R: 0, G: 0, B: 0, A: 255},       // Black
	color.RGBA{R: 255, G: 255, B: 255, A: 255}, // White
	color.RGBA{R: 0, G: 255, B: 0, A: 255},     // Green
	color.RGBA{R: 0, G: 0, B: 255, A: 255},     // Blue
	color.RGBA{R: 255, G: 0, B: 0, A: 255},     // Red
	color.RGBA{R: 255, G: 255, B: 0, A: 255},   // Yellow
	color.RGBA{R: 255, G: 128, B: 0, A: 255},   // Orange
}

// ditherFloydSteinberg quantizes src to pal using Floyd-Steinberg error diffusion.
func ditherFloydSteinberg(src *image.RGBA, pal color.Palette) *image.Paletted {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewPaletted(image.Rect(0, 0, w, h), pal)

	// Working RGB float buffer so error diffusion never overflows uint8.
	buf := make([]float64, w*h*3)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := src.RGBAAt(b.Min.X+x, b.Min.Y+y)
			idx := (y*w + x) * 3
			buf[idx] = float64(c.R)
			buf[idx+1] = float64(c.G)
			buf[idx+2] = float64(c.B)
		}
	}

	palRGB := make([][3]float64, len(pal))
	for i, pc := range pal {
		pr, pg, pb, _ := pc.RGBA()
		palRGB[i] = [3]float64{float64(pr >> 8), float64(pg >> 8), float64(pb >> 8)}
	}

	isMono := len(pal) == 2

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := (y*w + x) * 3
			r := clampF(buf[idx])
			g := clampF(buf[idx+1])
			bl := clampF(buf[idx+2])

			best := 0
			if isMono {
				luma := 0.299*r + 0.587*g + 0.114*bl
				if luma >= 128 {
					best = 1
				}
			} else {
				bestDist := 1e18
				for i, prgb := range palRGB {
					dr := r - prgb[0]
					dg := g - prgb[1]
					db := bl - prgb[2]
					// Perceptual weighting improves skin/feather tones on 7-color panels.
					d := 2*dr*dr + 4*dg*dg + 3*db*db
					if d < bestDist {
						bestDist = d
						best = i
					}
				}
			}

			out.SetColorIndex(x, y, uint8(best))
			er := r - palRGB[best][0]
			eg := g - palRGB[best][1]
			eb := bl - palRGB[best][2]

			diffuse := func(nx, ny int, weight float64) {
				if nx < 0 || nx >= w || ny < 0 || ny >= h {
					return
				}
				nidx := (ny*w + nx) * 3
				buf[nidx] += er * weight
				buf[nidx+1] += eg * weight
				buf[nidx+2] += eb * weight
			}
			diffuse(x+1, y, 7.0/16.0)
			diffuse(x-1, y+1, 3.0/16.0)
			diffuse(x, y+1, 5.0/16.0)
			diffuse(x+1, y+1, 1.0/16.0)
		}
	}
	return out
}

func clampF(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

// encodeBMP writes an uncompressed Windows BMP (1-bit if oneBit is true, else 24-bit BGR).
func encodeBMP(img image.Image, oneBit bool) ([]byte, error) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	var buf bytes.Buffer

	if oneBit {
		rowBytes := ((w + 31) / 32) * 4
		pixelSize := uint32(rowBytes * h)
		const headerSize = 14 + 40 + 8
		fileSize := uint32(headerSize) + pixelSize

		// BITMAPFILEHEADER
		buf.WriteString("BM")
		_ = binary.Write(&buf, binary.LittleEndian, fileSize)
		_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(headerSize))

		// BITMAPINFOHEADER
		_ = binary.Write(&buf, binary.LittleEndian, uint32(40))
		_ = binary.Write(&buf, binary.LittleEndian, int32(w))
		_ = binary.Write(&buf, binary.LittleEndian, int32(h))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // 1 bpp
		_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
		_ = binary.Write(&buf, binary.LittleEndian, pixelSize)
		_ = binary.Write(&buf, binary.LittleEndian, int32(2835))
		_ = binary.Write(&buf, binary.LittleEndian, int32(2835))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(2))
		_ = binary.Write(&buf, binary.LittleEndian, uint32(2))

		// Color table: index 0 = black, index 1 = white (BGRA)
		buf.Write([]byte{0, 0, 0, 0, 255, 255, 255, 0})

		row := make([]byte, rowBytes)
		for y := h - 1; y >= 0; y-- {
			clear(row)
			for x := 0; x < w; x++ {
				r, g, bl, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
				if (r>>8)+(g>>8)+(bl>>8) >= 384 {
					row[x/8] |= 1 << (7 - uint(x%8))
				}
			}
			buf.Write(row)
		}
		return buf.Bytes(), nil
	}

	// 24-bit BGR BMP
	rowBytes := ((w*3 + 3) / 4) * 4
	pixelSize := uint32(rowBytes * h)
	const headerSize = 14 + 40
	fileSize := uint32(headerSize) + pixelSize

	buf.WriteString("BM")
	_ = binary.Write(&buf, binary.LittleEndian, fileSize)
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(headerSize))

	_ = binary.Write(&buf, binary.LittleEndian, uint32(40))
	_ = binary.Write(&buf, binary.LittleEndian, int32(w))
	_ = binary.Write(&buf, binary.LittleEndian, int32(h))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(24)) // 24 bpp
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
	_ = binary.Write(&buf, binary.LittleEndian, pixelSize)
	_ = binary.Write(&buf, binary.LittleEndian, int32(2835))
	_ = binary.Write(&buf, binary.LittleEndian, int32(2835))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0))

	row := make([]byte, rowBytes)
	for y := h - 1; y >= 0; y-- {
		clear(row)
		for x := 0; x < w; x++ {
			r, g, bl, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			row[x*3] = uint8(bl >> 8)
			row[x*3+1] = uint8(g >> 8)
			row[x*3+2] = uint8(r >> 8)
		}
		buf.Write(row)
	}
	return buf.Bytes(), nil
}

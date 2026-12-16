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

type renderPalette struct {
	bg     color.RGBA
	cardBg color.RGBA
	border color.RGBA
	fg     color.RGBA
	muted  color.RGBA
	accent color.RGBA
}

func resolveRenderPalette(rawTheme string, paperFallback bool, dither string) renderPalette {
	th := strings.ToLower(strings.TrimSpace(rawTheme))
	switch th {
	case "light", "paper", "sage", "dark", "slate", "dusk":
	default:
		if paperFallback {
			th = "paper"
		} else {
			th = "dark"
		}
	}
	isLight := th == "light" || th == "paper" || th == "sage"

	// 1-bit monochrome E-Ink: use pure #FFFFFF / #000000 surfaces and text so
	// Floyd-Steinberg error diffusion never peppers the paper background with grey speckle dots.
	if dither == "1bit" {
		if isLight {
			white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
			black := color.RGBA{R: 0, G: 0, B: 0, A: 255}
			return renderPalette{bg: white, cardBg: white, border: black, fg: black, muted: black, accent: black}
		}
		black := color.RGBA{R: 0, G: 0, B: 0, A: 255}
		white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
		return renderPalette{bg: black, cardBg: black, border: white, fg: white, muted: white, accent: white}
	}

	// 7-color ACeP / Spectra E-Paper: use exact hardware pigments for surfaces and typography
	// so backgrounds stay 100% confetti-free while each theme highlights a distinct pigment accent.
	if dither == "7color" {
		white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
		black := color.RGBA{R: 0, G: 0, B: 0, A: 255}
		green := color.RGBA{R: 0, G: 255, B: 0, A: 255}
		blue := color.RGBA{R: 0, G: 0, B: 255, A: 255}
		red := color.RGBA{R: 255, G: 0, B: 0, A: 255}
		orange := color.RGBA{R: 255, G: 128, B: 0, A: 255}
		switch th {
		case "light":
			return renderPalette{bg: white, cardBg: white, border: black, fg: black, muted: black, accent: blue}
		case "paper":
			return renderPalette{bg: white, cardBg: white, border: black, fg: black, muted: black, accent: red}
		case "sage":
			return renderPalette{bg: white, cardBg: white, border: black, fg: black, muted: black, accent: green}
		case "slate":
			return renderPalette{bg: black, cardBg: black, border: white, fg: white, muted: white, accent: blue}
		case "dusk":
			return renderPalette{bg: black, cardBg: black, border: white, fg: white, muted: white, accent: orange}
		default:
			return renderPalette{bg: black, cardBg: black, border: white, fg: white, muted: white, accent: green}
		}
	}

	// Full-color 24-bit PNG / BMP rendering: match all 6 web palettes.
	switch th {
	case "light":
		return renderPalette{
			bg:     color.RGBA{R: 245, G: 247, B: 249, A: 255},
			cardBg: color.RGBA{R: 255, G: 255, B: 255, A: 255},
			border: color.RGBA{R: 198, G: 206, B: 216, A: 255},
			fg:     color.RGBA{R: 17, G: 24, B: 39, A: 255},
			muted:  color.RGBA{R: 91, G: 102, B: 119, A: 255},
			accent: color.RGBA{R: 22, G: 121, B: 76, A: 255},
		}
	case "paper":
		return renderPalette{
			bg:     color.RGBA{R: 244, G: 239, B: 228, A: 255},
			cardBg: color.RGBA{R: 251, G: 248, B: 241, A: 255},
			border: color.RGBA{R: 184, G: 174, B: 156, A: 255},
			fg:     color.RGBA{R: 30, G: 27, B: 22, A: 255},
			muted:  color.RGBA{R: 110, G: 101, B: 86, A: 255},
			accent: color.RGBA{R: 31, G: 107, B: 72, A: 255},
		}
	case "sage":
		return renderPalette{
			bg:     color.RGBA{R: 236, G: 242, B: 236, A: 255},
			cardBg: color.RGBA{R: 248, G: 251, B: 248, A: 255},
			border: color.RGBA{R: 172, G: 192, B: 178, A: 255},
			fg:     color.RGBA{R: 21, G: 36, B: 28, A: 255},
			muted:  color.RGBA{R: 86, G: 110, B: 96, A: 255},
			accent: color.RGBA{R: 45, G: 106, B: 79, A: 255},
		}
	case "slate":
		return renderPalette{
			bg:     color.RGBA{R: 13, G: 17, B: 23, A: 255},
			cardBg: color.RGBA{R: 22, G: 27, B: 34, A: 255},
			border: color.RGBA{R: 56, G: 66, B: 80, A: 255},
			fg:     color.RGBA{R: 230, G: 237, B: 243, A: 255},
			muted:  color.RGBA{R: 139, G: 148, B: 158, A: 255},
			accent: color.RGBA{R: 88, G: 166, B: 255, A: 255},
		}
	case "dusk":
		return renderPalette{
			bg:     color.RGBA{R: 21, G: 17, B: 14, A: 255},
			cardBg: color.RGBA{R: 32, G: 26, B: 22, A: 255},
			border: color.RGBA{R: 76, G: 62, B: 50, A: 255},
			fg:     color.RGBA{R: 245, G: 235, B: 225, A: 255},
			muted:  color.RGBA{R: 168, G: 150, B: 134, A: 255},
			accent: color.RGBA{R: 232, G: 156, B: 84, A: 255},
		}
	default:
		return renderPalette{
			bg:     color.RGBA{R: 11, G: 14, B: 13, A: 255},
			cardBg: color.RGBA{R: 19, G: 24, B: 22, A: 255},
			border: color.RGBA{R: 50, G: 64, B: 58, A: 255},
			fg:     color.RGBA{R: 238, G: 243, B: 240, A: 255},
			muted:  color.RGBA{R: 142, G: 160, B: 152, A: 255},
			accent: color.RGBA{R: 82, G: 199, B: 136, A: 255},
		}
	}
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
			// Snap warm archival paper mat pixels (#f5efe2 from Inky Plates) to pure white
			// so dithering never stamps speckle boxes around transparent plate margins.
			if c.R >= 240 && c.G >= 233 && c.B >= 218 && int(c.R)-int(c.B) <= 26 && int(c.G) >= int(c.B) {
				buf[idx] = 255
				buf[idx+1] = 255
				buf[idx+2] = 255
				continue
			}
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

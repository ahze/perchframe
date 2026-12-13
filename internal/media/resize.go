package media

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
)

// downscaleJPEG decodes a PNG/JPEG image, flattens transparency onto warm paper cream,
// downscales with bilinear interpolation to maxWidth (preserving aspect ratio), and encodes JPEG.
func downscaleJPEG(raw []byte, maxWidth int, quality int) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 {
		return raw, nil
	}

	dw, dh := sw, sh
	if maxWidth > 0 && sw > maxWidth {
		dw = maxWidth
		dh = (sh * maxWidth) / sw
		if dh < 1 {
			dh = 1
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	const bgR, bgG, bgB = 245.0, 239.0, 226.0 // #f5efe2 museum paper cream

	if dw == sw && dh == sh {
		for y := 0; y < dh; y++ {
			for x := 0; x < dw; x++ {
				dst.SetRGBA(x, y, flattenPixel(src.At(b.Min.X+x, b.Min.Y+y), bgR, bgG, bgB))
			}
		}
	} else {
		xRatio := float64(sw-1) / float64(max(dw-1, 1))
		yRatio := float64(sh-1) / float64(max(dh-1, 1))
		for y := 0; y < dh; y++ {
			sy := float64(y) * yRatio
			y0 := int(sy)
			y1 := min(y0+1, sh-1)
			fy := sy - float64(y0)
			for x := 0; x < dw; x++ {
				sx := float64(x) * xRatio
				x0 := int(sx)
				x1 := min(x0+1, sw-1)
				fx := sx - float64(x0)

				c00 := flattenPixel(src.At(b.Min.X+x0, b.Min.Y+y0), bgR, bgG, bgB)
				c10 := flattenPixel(src.At(b.Min.X+x1, b.Min.Y+y0), bgR, bgG, bgB)
				c01 := flattenPixel(src.At(b.Min.X+x0, b.Min.Y+y1), bgR, bgG, bgB)
				c11 := flattenPixel(src.At(b.Min.X+x1, b.Min.Y+y1), bgR, bgG, bgB)

				r := bilerp(c00.R, c10.R, c01.R, c11.R, fx, fy)
				g := bilerp(c00.G, c10.G, c01.G, c11.G, fx, fy)
				bl := bilerp(c00.B, c10.B, c01.B, c11.B, fx, fy)
				dst.SetRGBA(x, y, color.RGBA{R: r, G: g, B: bl, A: 255})
			}
		}
	}

	var out bytes.Buffer
	if quality <= 0 || quality > 100 {
		quality = 86
	}
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func flattenPixel(c color.Color, bgR, bgG, bgB float64) color.RGBA {
	r16, g16, b16, a16 := c.RGBA()
	if a16 == 0xffff {
		return color.RGBA{R: uint8(r16 >> 8), G: uint8(g16 >> 8), B: uint8(b16 >> 8), A: 255}
	}
	if a16 == 0 {
		return color.RGBA{R: uint8(bgR), G: uint8(bgG), B: uint8(bgB), A: 255}
	}
	a := float64(a16) / 65535.0
	// RGBA() returns alpha-premultiplied values
	r := (float64(r16) / 257.0) + bgR*(1-a)
	g := (float64(g16) / 257.0) + bgG*(1-a)
	b := (float64(b16) / 257.0) + bgB*(1-a)
	return color.RGBA{
		R: clampU8(r),
		G: clampU8(g),
		B: clampU8(b),
		A: 255,
	}
}

func bilerp(c00, c10, c01, c11 uint8, fx, fy float64) uint8 {
	top := float64(c00)*(1-fx) + float64(c10)*fx
	bot := float64(c01)*(1-fx) + float64(c11)*fx
	return clampU8(top*(1-fy) + bot*fy)
}

func clampU8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

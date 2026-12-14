package render

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	"image/png"
	"strings"
)

// ComposeSnapshot renders a crisp framed PNG suitable for e-ink displays (Inky, TRMNL, Kindle, ESP32).
func ComposeSnapshot(imgBytes []byte, width, height int, paperTheme bool) ([]byte, error) {
	return ComposeSnapshotWithCaption(imgBytes, width, height, paperTheme, "", "")
}

// ComposeSnapshotWithCaption renders a framed e-ink PNG with an optional bottom caption bar
// displaying the bird common name (title) and timestamp / metadata (subtitle).
func ComposeSnapshotWithCaption(imgBytes []byte, width, height int, paperTheme bool, title, subtitle string) ([]byte, error) {
	if width < 320 || width > 1600 {
		width = 800
	}
	if height < 240 || height > 1200 {
		height = 480
	}

	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	bg := color.RGBA{R: 18, G: 22, B: 23, A: 255}
	border := color.RGBA{R: 52, G: 66, B: 62, A: 255}
	fg := color.RGBA{R: 236, G: 242, B: 238, A: 255}
	muted := color.RGBA{R: 158, G: 174, B: 166, A: 255}
	if paperTheme {
		bg = color.RGBA{R: 244, G: 239, B: 230, A: 255}
		border = color.RGBA{R: 180, G: 170, B: 152, A: 255}
		fg = color.RGBA{R: 28, G: 32, B: 30, A: 255}
		muted = color.RGBA{R: 98, G: 94, B: 84, A: 255}
	}
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{C: bg}, image.Point{}, draw.Src)

	// Draw subtle museum mat border
	pad := max(14, min(width, height)/28)
	drawRectBorder(canvas, pad/2, pad/2, width-pad/2, height-pad/2, border)

	title = strings.TrimSpace(title)
	subtitle = strings.TrimSpace(subtitle)
	hasCaption := title != "" || subtitle != ""
	captionH := 0
	if hasCaption {
		captionH = max(36, min(64, height/8))
	}

	if len(imgBytes) > 0 {
		if src, _, err := image.Decode(bytes.NewReader(imgBytes)); err == nil {
			innerW := width - pad*2
			innerH := height - pad*2 - captionH
			sb := src.Bounds()
			sw, sh := sb.Dx(), sb.Dy()
			if sw > 0 && sh > 0 && innerW > 0 && innerH > 0 {
				// Fit aspect-preserving inside inner frame above caption bar
				scaleW := float64(innerW) / float64(sw)
				scaleH := float64(innerH) / float64(sh)
				scale := scaleW
				if scaleH < scale {
					scale = scaleH
				}
				dw := max(1, int(float64(sw)*scale))
				dh := max(1, int(float64(sh)*scale))
				ox := (width - dw) / 2
				oy := pad + (innerH-dh)/2
				blitBilinear(canvas, src, ox, oy, dw, dh)
			}
		}
	}

	if hasCaption {
		barTop := height - pad/2 - captionH
		for x := pad / 2; x < width-pad/2; x++ {
			canvas.SetRGBA(x, barTop, border)
		}
		scale := 2
		if width >= 1000 {
			scale = 3
		}
		subScale := max(1, scale-1)
		textY := barTop + (captionH-7*scale)/2
		leftX := pad + 4
		rightLimit := width - pad - 4

		if subtitle != "" {
			subW := measureText(subtitle, subScale)
			subX := rightLimit - subW
			if subX > leftX+60 {
				subY := barTop + (captionH-7*subScale)/2
				drawText(canvas, subX, subY, subtitle, subScale, muted, rightLimit)
				rightLimit = subX - 14
			}
		}
		if title != "" {
			drawText(canvas, leftX, textY, title, scale, fg, rightLimit)
		}
	}

	var out bytes.Buffer
	if err := png.Encode(&out, canvas); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func drawRectBorder(img *image.RGBA, x0, y0, x1, y1 int, c color.RGBA) {
	for x := x0; x < x1; x++ {
		img.SetRGBA(x, y0, c)
		img.SetRGBA(x, y1-1, c)
	}
	for y := y0; y < y1; y++ {
		img.SetRGBA(x0, y, c)
		img.SetRGBA(x1-1, y, c)
	}
}

func blitBilinear(dst *image.RGBA, src image.Image, ox, oy, dw, dh int) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	xr := float64(sw-1) / float64(max(dw-1, 1))
	yr := float64(sh-1) / float64(max(dh-1, 1))
	for y := 0; y < dh; y++ {
		sy := float64(y) * yr
		y0 := int(sy)
		y1 := min(y0+1, sh-1)
		fy := sy - float64(y0)
		for x := 0; x < dw; x++ {
			sx := float64(x) * xr
			x0 := int(sx)
			x1 := min(x0+1, sw-1)
			fx := sx - float64(x0)

			r00, g00, b00, _ := src.At(sb.Min.X+x0, sb.Min.Y+y0).RGBA()
			r10, g10, b10, _ := src.At(sb.Min.X+x1, sb.Min.Y+y0).RGBA()
			r01, g01, b01, _ := src.At(sb.Min.X+x0, sb.Min.Y+y1).RGBA()
			r11, g11, b11, _ := src.At(sb.Min.X+x1, sb.Min.Y+y1).RGBA()

			r := lerpU8(r00>>8, r10>>8, r01>>8, r11>>8, fx, fy)
			g := lerpU8(g00>>8, g10>>8, g01>>8, g11>>8, fx, fy)
			b := lerpU8(b00>>8, b10>>8, b01>>8, b11>>8, fx, fy)
			dst.SetRGBA(ox+x, oy+y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
}

func lerpU8(c00, c10, c01, c11 uint32, fx, fy float64) uint8 {
	top := float64(c00)*(1-fx) + float64(c10)*fx
	bot := float64(c01)*(1-fx) + float64(c11)*fx
	v := top*(1-fy) + bot*fy
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

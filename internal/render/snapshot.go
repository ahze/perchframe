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

// Options configures static e-ink snapshot rendering.
type Options struct {
	Width          int
	Height         int
	PaperTheme     bool
	Title          string
	Subtitle       string
	ScientificName string
	YardTitle      string
	HeaderRight    string
	BadgeLine      string
	TraitLines     []string
	Note           string
	StatsLine      string
	Dither         string // "" | "1bit" | "7color"
	Format         string // "" | "png" | "bmp"
}

// ComposeSnapshot renders a crisp framed PNG suitable for e-ink displays (Inky, TRMNL, Kindle, ESP32).
func ComposeSnapshot(imgBytes []byte, width, height int, paperTheme bool) ([]byte, error) {
	return ComposeSnapshotWithCaption(imgBytes, width, height, paperTheme, "", "")
}

// ComposeSnapshotWithCaption renders a framed e-ink PNG with an optional bottom caption bar
// displaying the bird common name (title) and timestamp / metadata (subtitle).
func ComposeSnapshotWithCaption(imgBytes []byte, width, height int, paperTheme bool, title, subtitle string) ([]byte, error) {
	raw, _, err := ComposeSnapshotOptions(imgBytes, Options{
		Width:      width,
		Height:     height,
		PaperTheme: paperTheme,
		Title:      title,
		Subtitle:   subtitle,
	})
	return raw, err
}

// ComposeSnapshotOptions renders a framed e-ink image with optional dithering and format selection.
// Returns the encoded image bytes and its MIME Content-Type ("image/png" or "image/bmp").
func ComposeSnapshotOptions(imgBytes []byte, opts Options) ([]byte, string, error) {
	width, height := opts.Width, opts.Height
	if width < 200 || width > 1600 {
		width = 800
	}
	if height < 200 || height > 1600 {
		height = 480
	}
	paperTheme := opts.PaperTheme
	title := opts.Title
	subtitle := opts.Subtitle
	dither := NormalizeDither(opts.Dither)
	format := NormalizeFormat(opts.Format)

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
	sci := strings.TrimSpace(opts.ScientificName)
	yardTitle := strings.TrimSpace(opts.YardTitle)
	headerRight := strings.TrimSpace(opts.HeaderRight)
	badgeLine := strings.TrimSpace(opts.BadgeLine)
	note := strings.TrimSpace(opts.Note)
	statsLine := strings.TrimSpace(opts.StatsLine)

	richFieldGuide := width >= 560 && width >= height && (sci != "" || yardTitle != "" || len(opts.TraitLines) > 0 || note != "" || statsLine != "")

	var src image.Image
	if len(imgBytes) > 0 {
		if isSVG(imgBytes) {
			if svgImg, err := rasterizeSVG(imgBytes, 512, 512); err == nil {
				src = svgImg
			}
		} else if decoded, _, err := image.Decode(bytes.NewReader(imgBytes)); err == nil {
			src = decoded
		}
	}

	if richFieldGuide {
		frameX0, frameY0 := pad/2, pad/2
		frameX1, frameY1 := width-pad/2, height-pad/2
		headerH := max(28, min(40, height/13))
		footerH := max(26, min(36, height/14))
		bodyTop := frameY0 + headerH
		bodyBot := frameY1 - footerH

		// Header & footer horizontal dividers
		for x := frameX0; x < frameX1; x++ {
			canvas.SetRGBA(x, bodyTop, border)
			canvas.SetRGBA(x, bodyBot, border)
		}

		// Top Header Bar
		hScale := 1
		if width >= 1000 {
			hScale = 2
		}
		hY := frameY0 + (headerH-7*hScale)/2
		hLeft := yardTitle
		if hLeft == "" {
			hLeft = "PERCHFRAME"
		}
		hRightLimit := frameX1 - 12
		if headerRight != "" {
			rw := measureText(headerRight, hScale)
			rx := hRightLimit - rw
			if rx > frameX0+120 {
				drawText(canvas, rx, hY, headerRight, hScale, muted, hRightLimit)
				hRightLimit = rx - 14
			}
		}
		drawText(canvas, frameX0+12, hY, hLeft, hScale, fg, hRightLimit)

		// Split body: Left 48% bird artwork, Right 52% Field Guide card
		splitX := frameX0 + int(float64(frameX1-frameX0)*0.48)
		for y := bodyTop + 10; y < bodyBot-10; y++ {
			canvas.SetRGBA(splitX, y, border)
		}

		if src != nil {
			artPad := max(12, pad)
			innerW := (splitX - frameX0) - artPad*2
			innerH := (bodyBot - bodyTop) - artPad*2
			sb := src.Bounds()
			sw, sh := sb.Dx(), sb.Dy()
			if sw > 0 && sh > 0 && innerW > 0 && innerH > 0 {
				scale := min(float64(innerW)/float64(sw), float64(innerH)/float64(sh))
				dw := max(1, int(float64(sw)*scale))
				dh := max(1, int(float64(sh)*scale))
				ox := frameX0 + (splitX-frameX0-dw)/2
				oy := bodyTop + (bodyBot-bodyTop-dh)/2
				blitBilinear(canvas, src, ox, oy, dw, dh)
			}
		}

		// Right Field Guide typography column
		colX := splitX + 18
		colMaxX := frameX1 - 16
		curY := bodyTop + 18

		titleScale := 2
		if width >= 1000 {
			titleScale = 3
		}
		if title != "" {
			curY = drawWrappedText(canvas, colX, curY, title, titleScale, fg, colMaxX, 2, 6)
			curY += 4
		}
		if sci != "" {
			curY = drawWrappedText(canvas, colX, curY, sci, 1, muted, colMaxX, 1, 4)
			curY += 8
		}

		// Accent rule under title block
		if curY < bodyBot-24 {
			for x := colX; x < min(colMaxX, colX+110); x++ {
				canvas.SetRGBA(x, curY, border)
				canvas.SetRGBA(x, curY+1, border)
			}
			curY += 12
		}

		metaLine := badgeLine
		if metaLine == "" {
			metaLine = subtitle
		}
		if metaLine != "" && curY < bodyBot-20 {
			curY = drawWrappedText(canvas, colX, curY, metaLine, 1, fg, colMaxX, 2, 5)
			curY += 10
		}

		for _, tr := range opts.TraitLines {
			tr = strings.TrimSpace(tr)
			if tr == "" || curY >= bodyBot-22 {
				continue
			}
			curY = drawWrappedText(canvas, colX, curY, tr, 1, muted, colMaxX, 2, 4)
			curY += 6
		}

		if note != "" && curY < bodyBot-26 {
			curY += 4
			remLines := max(1, (bodyBot-12-curY)/13)
			if remLines > 5 {
				remLines = 5
			}
			drawWrappedText(canvas, colX, curY, note, 1, fg, colMaxX, remLines, 5)
		}

		// Bottom Footer Bar
		fY := bodyBot + (footerH-7*hScale)/2
		fLeft := statsLine
		if fLeft == "" {
			fLeft = subtitle
		}
		brand := "PERCHFRAME"
		bw := measureText(brand, hScale)
		fRightLimit := frameX1 - 12
		if frameX1-12-bw > frameX0+120 {
			drawText(canvas, frameX1-12-bw, fY, brand, hScale, muted, frameX1-12)
			fRightLimit = frameX1 - 12 - bw - 14
		}
		if fLeft != "" {
			drawText(canvas, frameX0+12, fY, fLeft, hScale, muted, fRightLimit)
		}
	} else {
		hasCaption := title != "" || subtitle != ""
		captionH := 0
		if hasCaption {
			captionH = max(36, min(64, height/8))
		}

		if src != nil {
			innerW := width - pad*2
			innerH := height - pad*2 - captionH
			sb := src.Bounds()
			sw, sh := sb.Dx(), sb.Dy()
			if sw > 0 && sh > 0 && innerW > 0 && innerH > 0 {
				scale := min(float64(innerW)/float64(sw), float64(innerH)/float64(sh))
				dw := max(1, int(float64(sw)*scale))
				dh := max(1, int(float64(sh)*scale))
				ox := (width - dw) / 2
				oy := pad + (innerH-dh)/2
				blitBilinear(canvas, src, ox, oy, dw, dh)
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
	}

	var finalImg image.Image = canvas
	switch dither {
	case "1bit":
		finalImg = ditherFloydSteinberg(canvas, palette1Bit)
	case "7color":
		finalImg = ditherFloydSteinberg(canvas, palette7Color)
	}

	if format == "bmp" {
		raw, err := encodeBMP(finalImg, dither == "1bit")
		if err != nil {
			return nil, "", err
		}
		return raw, "image/bmp", nil
	}

	var out bytes.Buffer
	if err := png.Encode(&out, finalImg); err != nil {
		return nil, "", err
	}
	return out.Bytes(), "image/png", nil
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

			r00, g00, b00, a00 := src.At(sb.Min.X+x0, sb.Min.Y+y0).RGBA()
			r10, g10, b10, a10 := src.At(sb.Min.X+x1, sb.Min.Y+y0).RGBA()
			r01, g01, b01, a01 := src.At(sb.Min.X+x0, sb.Min.Y+y1).RGBA()
			r11, g11, b11, a11 := src.At(sb.Min.X+x1, sb.Min.Y+y1).RGBA()

			a := lerpU8(a00>>8, a10>>8, a01>>8, a11>>8, fx, fy)
			if a == 0 {
				continue
			}
			r := lerpU8(r00>>8, r10>>8, r01>>8, r11>>8, fx, fy)
			g := lerpU8(g00>>8, g10>>8, g01>>8, g11>>8, fx, fy)
			b := lerpU8(b00>>8, b10>>8, b01>>8, b11>>8, fx, fy)
			if a == 255 {
				dst.SetRGBA(ox+x, oy+y, color.RGBA{R: r, G: g, B: b, A: 255})
			} else {
				// Premultiplied alpha-over onto opaque mat canvas
				bg := dst.RGBAAt(ox+x, oy+y)
				inv := 255 - uint32(a)
				or := min(255, uint32(r)+(uint32(bg.R)*inv)/255)
				og := min(255, uint32(g)+(uint32(bg.G)*inv)/255)
				ob := min(255, uint32(b)+(uint32(bg.B)*inv)/255)
				dst.SetRGBA(ox+x, oy+y, color.RGBA{R: uint8(or), G: uint8(og), B: uint8(ob), A: 255})
			}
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

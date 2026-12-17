package render

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"sort"
	"strconv"
	"strings"

	"github.com/ahze/perchframe/internal/widgets"
)

// GridBird holds one unique recent bird species + its loaded artwork bytes for E-Ink rendering.
type GridBird struct {
	CommonName     string
	ScientificName string
	Confidence     int
	Time           string
	Source         string
	Count          int
	ImageBytes     []byte
	Traits         []string
	Note           string
}

// GridData supplies live yard data to the 12x8 E-Ink grid renderer.
type GridData struct {
	Width         int
	Height        int
	Theme         string
	PaperTheme    bool
	Dither        string
	Format        string
	Layout        *widgets.FrameLayout
	YardTitle     string
	SourceOnline  bool
	Time12        string
	Time24        string
	DateText      string
	WeatherTempF  int
	WeatherTempC  int
	TempUnit      string
	WeatherCond   string
	WeatherSun    string
	WeatherAvail  bool
	TodaySpecies  int
	TodayCalls    int
	HourlyCounts  []int
	Birds         []GridBird // ordered most-recent unique species first (rotated by heroOffset)
	LogBirds      []GridBird // unrotated chronological unique/recent birds for recent_log
	CustomOutputs map[string]widgets.RenderedCustom
}

// ComposeGrid renders a 12x8 FrameLayout to PNG or BMP with resolution-scaled typography and optional dithering.
func ComposeGrid(gd GridData) ([]byte, string, error) {
	width, height := gd.Width, gd.Height
	if width < 200 || width > 2400 {
		width = 800
	}
	if height < 200 || height > 2400 {
		height = 480
	}
	dither := NormalizeDither(gd.Dither)
	format := NormalizeFormat(gd.Format)

	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	pal := resolveRenderPalette(gd.Theme, gd.PaperTheme, dither)
	bg, cardBg, border, fg, muted, accent := pal.bg, pal.cardBg, pal.border, pal.fg, pal.muted, pal.accent
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{C: bg}, image.Point{}, draw.Src)

	layout := widgets.NormalizeLayout(gd.Layout)
	if layout == nil {
		return ComposeSnapshotOptions(nil, Options{
			Width: width, Height: height, Theme: gd.Theme, PaperTheme: gd.PaperTheme,
			Title: gd.YardTitle, Dither: dither, Format: format,
		})
	}

	// Resolution-aware typography scale: 1 at 800px wide, 2 at 1200-1600px wide.
	baseScale := 1
	if width >= 1100 {
		baseScale = 2
	}
	titleScale := baseScale + 1
	if width >= 1400 {
		titleScale = 3
	}

	pad := max(10, min(width, height)/34)
	areaX0, areaY0 := pad, pad
	areaX1, areaY1 := width-pad, height-pad

	if layout.FramedMat {
		drawRectBorder(canvas, pad/2, pad/2, width-pad/2, height-pad/2, border)
	}

	// Optional default top overlay bar
	if layout.Overlay.Enabled && (layout.Overlay.ShowTitle || layout.Overlay.ShowTime || layout.Overlay.ShowWeather) {
		hdrH := max(26, 16*baseScale+12)
		hdrY := areaY0 + (hdrH-7*baseScale)/2
		var rightParts []string
		if layout.Overlay.ShowTime && gd.Time12 != "" {
			rightParts = append(rightParts, gd.Time12)
		}
		if gd.DateText != "" {
			rightParts = append(rightParts, gd.DateText)
		}
		if layout.Overlay.ShowWeather && gd.WeatherAvail {
			if strings.EqualFold(strings.TrimSpace(gd.TempUnit), "C") {
				rightParts = append(rightParts, fmt.Sprintf("%dC %s", gd.WeatherTempC, gd.WeatherCond))
			} else {
				rightParts = append(rightParts, fmt.Sprintf("%dF %s", gd.WeatherTempF, gd.WeatherCond))
			}
		}
		rightStr := strings.Join(rightParts, " - ")
		rightLimit := areaX1 - 4
		if rightStr != "" {
			rw := measureText(rightStr, baseScale)
			rx := rightLimit - rw
			if rx > areaX0+80 {
				drawText(canvas, rx, hdrY, rightStr, baseScale, muted, rightLimit)
				rightLimit = rx - 12
			}
		}
		if layout.Overlay.ShowTitle {
			t := strings.TrimSpace(gd.YardTitle)
			if t == "" {
				t = "BACKYARD BIRDS"
			}
			drawText(canvas, areaX0+4, hdrY, t, baseScale, fg, rightLimit)
		}
		divY := areaY0 + hdrH
		for x := areaX0; x < areaX1; x++ {
			canvas.SetRGBA(x, divY, border)
		}
		areaY0 = divY + max(8, pad/2)
	}

	// Precompute auto-unique bird hero slot assignments (left-to-right, top-to-bottom).
	heroOrder := make([]widgets.Tile, 0)
	for _, t := range layout.Tiles {
		if t.Type == "bird_hero" {
			heroOrder = append(heroOrder, t)
		}
	}
	sort.Slice(heroOrder, func(i, j int) bool {
		if heroOrder[i].Y != heroOrder[j].Y {
			return heroOrder[i].Y < heroOrder[j].Y
		}
		if heroOrder[i].X != heroOrder[j].X {
			return heroOrder[i].X < heroOrder[j].X
		}
		return heroOrder[i].ID < heroOrder[j].ID
	})
	heroSlotByID := make(map[string]int, len(heroOrder))
	for idx, ht := range heroOrder {
		heroSlotByID[ht.ID] = idx
	}

	// Sort tiles by Z ascending so intentional overlaps layer predictably.
	sorted := append([]widgets.Tile(nil), layout.Tiles...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Z < sorted[j].Z
	})

	gap := max(6, min(width, height)/75)
	gridW := areaX1 - areaX0
	gridH := areaY1 - areaY0
	cellW := float64(gridW-gap*(layout.Cols-1)) / float64(layout.Cols)
	cellH := float64(gridH-gap*(layout.Rows-1)) / float64(layout.Rows)

	for _, t := range sorted {
		x0 := areaX0 + int(float64(t.X)*(cellW+float64(gap))+0.5)
		y0 := areaY0 + int(float64(t.Y)*(cellH+float64(gap))+0.5)
		x1 := areaX0 + int(float64(t.X+t.W)*cellW+float64(t.X+t.W-1)*float64(gap)+0.5)
		y1 := areaY0 + int(float64(t.Y+t.H)*cellH+float64(t.Y+t.H-1)*float64(gap)+0.5)
		if x1 <= x0+4 || y1 <= y0+4 {
			continue
		}

		if !t.Frameless {
			draw.Draw(canvas, image.Rect(x0, y0, x1, y1), &image.Uniform{C: cardBg}, image.Point{}, draw.Src)
			drawRectBorder(canvas, x0, y0, x1, y1, border)
		}

		inPad := max(6, 6*baseScale)
		ix0, iy0, ix1, iy1 := x0+inPad, y0+inPad, x1-inPad, y1-inPad
		if ix1 <= ix0 || iy1 <= iy0 {
			continue
		}

		drawHeader := func(label string) int {
			if !t.ShowHeader || label == "" {
				return iy0
			}
			drawText(canvas, ix0, iy0, label, baseScale, muted, ix1)
			return iy0 + 7*baseScale + max(5, 4*baseScale)
		}

		switch t.Type {
		case "bird_hero":
			b, ok := pickBirdForTile(gd.Birds, t, heroSlotByID[t.ID])
			if !ok {
				if len(gd.Birds) == 0 && heroSlotByID[t.ID] == 0 {
					msg := "WAITING FOR BIRDS"
					mw := measureText(msg, baseScale)
					mx := ix0 + max(0, ((ix1-ix0)-mw)/2)
					drawText(canvas, mx, iy0+(iy1-iy0)/2, msg, baseScale, muted, ix1)
				}
				continue
			}
			boxW := ix1 - ix0
			showName := cfgBool(t.Config, "show_name", true)
			showSci := cfgBool(t.Config, "show_sci", true)
			showBadge := cfgBool(t.Config, "show_badge", true)

			ns := titleScale
			if boxW < 220 && ns > 1 {
				ns = max(1, ns-1)
			}
			for ns > 1 && measureText(b.CommonName, ns) > boxW {
				ns--
			}

			sciText := ""
			if showSci && b.ScientificName != "" {
				sciText = strings.TrimSpace(b.ScientificName)
			}
			var metaParts []string
			if showBadge {
				if b.Confidence > 0 {
					metaParts = append(metaParts, fmt.Sprintf("%d%%", b.Confidence))
				}
				if b.Time != "" {
					// Trim seconds (HH:MM:SS -> HH:MM) in tight multi-column layouts so timestamps stay legible
					tm := b.Time
					if boxW < 280 && len(tm) == 8 && tm[2] == ':' && tm[5] == ':' {
						tm = tm[:5]
					}
					metaParts = append(metaParts, tm)
				}
			}
			metaText := strings.Join(metaParts, " - ")

			var subLines []string
			if sciText != "" && metaText != "" {
				combined := sciText + " - " + metaText
				if measureText(combined, baseScale) <= boxW {
					subLines = []string{combined}
				} else {
					subLines = []string{sciText, metaText}
				}
			} else if sciText != "" {
				subLines = []string{sciText}
			} else if metaText != "" {
				subLines = []string{metaText}
			}

			footH := 0
			if showName {
				footH += 7*ns + 6
			}
			if len(subLines) > 0 {
				footH += len(subLines)*(7*baseScale+4) + 2
			}

			availArtH := (iy1 - footH) - iy0
			cy := iy1 - footH + 4
			if availArtH > 20 && len(b.ImageBytes) > 0 {
				if src := decodeArt(b.ImageBytes); src != nil {
					sb := src.Bounds()
					sw, sh := sb.Dx(), sb.Dy()
					if sw > 0 && sh > 0 {
						sc := min(float64(boxW)/float64(sw), float64(availArtH)/float64(sh))
						dw := max(1, int(float64(sw)*sc))
						dh := max(1, int(float64(sh)*sc))
						totalGroupH := dh + 10*baseScale + footH
						if iy1-iy0 > totalGroupH+28*baseScale {
							// Keep artwork and caption grouped vertically on tall portrait / high-res tiles
							topY := iy0 + ((iy1-iy0)-totalGroupH)/2
							ox := ix0 + (boxW-dw)/2
							blitBilinear(canvas, src, ox, topY, dw, dh)
							cy = topY + dh + 10*baseScale
						} else {
							blitFit(canvas, src, ix0, iy0, boxW, availArtH)
						}
					}
				}
			}
			if showName && cy < iy1 {
				fittedName := fitText(b.CommonName, ns, boxW)
				tw := measureText(fittedName, ns)
				tx := ix0 + max(0, (boxW-tw)/2)
				drawText(canvas, tx, cy, fittedName, ns, fg, ix1)
				cy += 7*ns + 5
			}
			for _, sub := range subLines {
				if cy >= iy1 {
					break
				}
				fittedSub := fitText(sub, baseScale, boxW)
				sw := measureText(fittedSub, baseScale)
				sx := ix0 + max(0, (boxW-sw)/2)
				drawText(canvas, sx, cy, fittedSub, baseScale, muted, ix1)
				cy += 7*baseScale + 4
			}

		case "bird_strip":
			cy := drawHeader("RECENT BIRDS")
			count := cfgInt(t.Config, "count", 4)
			if count < 2 {
				count = 2
			}
			if count > 6 {
				count = 6
			}
			startIdx := len(heroOrder)
			rawStart := strings.TrimSpace(cfgString(t.Config, "start_at", "auto"))
			if rawStart != "" && !strings.EqualFold(rawStart, "auto") {
				if n, err := strconv.Atoi(rawStart); err == nil && n >= 1 {
					startIdx = n - 1
				}
			}
			if startIdx < 0 {
				startIdx = 0
			}
			var slice []GridBird
			if startIdx < len(gd.Birds) {
				slice = gd.Birds[startIdx:]
			}
			showTime := cfgBool(t.Config, "show_time", true)
			n := min(count, len(slice))
			if n == 0 {
				emptyStripMsg := "NO BIRDS YET"
				if len(gd.Birds) > 0 {
					emptyStripMsg = "NO OTHER BIRDS YET"
				}
				drawText(canvas, ix0, cy, emptyStripMsg, baseScale, muted, ix1)
				continue
			}
			slotW := (ix1 - ix0) / n
			for i := 0; i < n; i++ {
				b := slice[i]
				sx0 := ix0 + i*slotW + 4
				sx1 := ix0 + (i+1)*slotW - 4
				labelH := 7*baseScale + 4
				if showTime {
					labelH += 7*baseScale + 3
				}
				if len(b.ImageBytes) > 0 && iy1-labelH > cy+16 {
					if src := decodeArt(b.ImageBytes); src != nil {
						blitFit(canvas, src, sx0, cy, sx1-sx0, iy1-labelH-cy)
					}
				}
				ny := iy1 - labelH + 2
				stripBoxW := max(20, sx1-sx0)
				drawText(canvas, sx0, ny, fitText(b.CommonName, baseScale, stripBoxW), baseScale, fg, sx1)
				if showTime && b.Time != "" {
					tm := trimClockSeconds(b.Time)
					drawText(canvas, sx0, ny+7*baseScale+3, fitText(tm, baseScale, stripBoxW), baseScale, muted, sx1)
				}
			}

		case "clock":
			cy := drawHeader("LOCAL TIME")
			tm := gd.Time12
			if cfgBool(t.Config, "hour24", false) && gd.Time24 != "" {
				tm = gd.Time24
			}
			drawText(canvas, ix0, cy, tm, titleScale, fg, ix1)
			if cfgBool(t.Config, "show_date", true) && gd.DateText != "" {
				drawText(canvas, ix0, cy+7*titleScale+6, gd.DateText, baseScale, muted, ix1)
			}

		case "weather":
			cy := drawHeader("WEATHER")
			if !gd.WeatherAvail {
				drawText(canvas, ix0, cy, "UNAVAILABLE", baseScale, muted, ix1)
				continue
			}
			defaultUnit := "F"
			if strings.EqualFold(strings.TrimSpace(gd.TempUnit), "C") {
				defaultUnit = "C"
			}
			tempStr := fmt.Sprintf("%dF %s", gd.WeatherTempF, gd.WeatherCond)
			if strings.EqualFold(cfgString(t.Config, "unit", defaultUnit), "C") {
				tempStr = fmt.Sprintf("%dC %s", gd.WeatherTempC, gd.WeatherCond)
			}
			drawText(canvas, ix0, cy, tempStr, titleScale, fg, ix1)
			if cfgBool(t.Config, "show_sun", true) && gd.WeatherSun != "" {
				drawText(canvas, ix0, cy+7*titleScale+6, gd.WeatherSun, baseScale, muted, ix1)
			}

		case "field_guide":
			cy := drawHeader("FIELD GUIDE")
			if len(gd.Birds) == 0 {
				drawText(canvas, ix0, cy, "WAITING FOR BIRDS", baseScale, muted, ix1)
				continue
			}
			b := gd.Birds[0]
			if cfgBool(t.Config, "show_traits", true) {
				for _, tr := range b.Traits {
					if cy >= iy1-10*baseScale {
						break
					}
					cy = drawWrappedText(canvas, ix0, cy, tr, baseScale, muted, ix1, 2, 4*baseScale)
					cy += 3 * baseScale
				}
			}
			if cfgBool(t.Config, "show_note", true) && b.Note != "" && cy < iy1-10*baseScale {
				remLines := max(1, (iy1-cy)/(7*baseScale+4*baseScale))
				drawWrappedText(canvas, ix0, cy+2, b.Note, baseScale, fg, ix1, min(6, remLines), 4*baseScale)
			}

		case "recent_log":
			cy := drawHeader("LAST SEEN")
			logList := gd.Birds
			if len(gd.LogBirds) > 0 {
				logList = gd.LogBirds
			}
			if len(logList) == 0 {
				drawText(canvas, ix0, cy, "WAITING FOR BIRDS", baseScale, muted, ix1)
				continue
			}
			limit := cfgInt(t.Config, "limit", 5)
			showTime := cfgBool(t.Config, "show_time", true)
			rowH := 7*baseScale + 6*baseScale
			for i := 0; i < min(limit, len(logList)); i++ {
				if cy+7*baseScale > iy1 {
					break
				}
				b := logList[i]
				rightLim := ix1
				if showTime && b.Time != "" {
					tm := trimClockSeconds(b.Time)
					tw := measureText(tm, baseScale)
					if ix1-tw > ix0+60 {
						drawText(canvas, ix1-tw, cy, tm, baseScale, muted, ix1)
						rightLim = ix1 - tw - 10
					}
				}
				label := b.CommonName
				if b.Count > 1 {
					label = fmt.Sprintf("%s (%dX)", b.CommonName, b.Count)
				}
				drawText(canvas, ix0, cy, fitText(label, baseScale, max(20, rightLim-ix0)), baseScale, fg, rightLim)
				cy += rowH
			}

		case "hourly_chart":
			cy := drawHeader("TODAY'S ACTIVITY")
			counts := gd.HourlyCounts
			if len(counts) == 0 {
				continue
			}
			showLabels := cfgBool(t.Config, "show_labels", false)
			lblH := 0
			if showLabels {
				lblH = 7*baseScale + 4
			}
			chartBot := iy1 - lblH
			chartH := chartBot - cy
			if chartH < 8 {
				continue
			}
			maxVal := 1
			for _, v := range counts {
				if v > maxVal {
					maxVal = v
				}
			}
			n := len(counts)
			availW := max(n, ix1-ix0)
			barGap := max(1, min(2*baseScale, availW/max(1, n*3)))
			if availW < n*2 {
				barGap = 0
			}
			barW := max(1, (availW-barGap*(n-1))/n)
			for i, v := range counts {
				bx0 := ix0 + i*(barW+barGap)
				bx1 := min(ix1, bx0+barW)
				if bx1 <= bx0 {
					break
				}
				if v == 0 {
					// Subtle 1px baseline tick so active low-count hours stand out clearly even on 1-bit B&W
					midX := bx0 + (bx1-bx0)/2
					canvas.SetRGBA(midX, chartBot-1, border)
					continue
				}
				bh := max(max(4, 3*baseScale), int(float64(chartH)*float64(v)/float64(maxVal)))
				draw.Draw(canvas, image.Rect(bx0, chartBot-bh, bx1, chartBot), &image.Uniform{C: accent}, image.Point{}, draw.Src)
			}
			if showLabels {
				drawText(canvas, ix0, chartBot+3, "12A", baseScale, muted, ix1)
				mw := measureText("12P", baseScale)
				drawText(canvas, ix0+(ix1-ix0-mw)/2, chartBot+3, "12P", baseScale, muted, ix1)
				rw := measureText("11P", baseScale)
				drawText(canvas, ix1-rw, chartBot+3, "11P", baseScale, muted, ix1)
			}

		case "yard_tally":
			callsWord := "CALLS"
			if gd.TodayCalls == 1 {
				callsWord = "CALL"
			}
			if t.H >= 2 && iy1-iy0 >= 28*baseScale {
				// Stacked high-legibility KPI block for 2-row+ tiles (e.g. Yard Snapshot)
				spLine := fmt.Sprintf("%d SPECIES", gd.TodaySpecies)
				clLine := fmt.Sprintf("%d %s TODAY", gd.TodayCalls, callsWord)
				drawText(canvas, ix0, iy0+2*baseScale, fitText(spLine, titleScale, max(20, ix1-ix0)), titleScale, fg, ix1)
				ny := iy0 + 2*baseScale + 7*titleScale + 6*baseScale
				drawText(canvas, ix0, ny, fitText(clLine, baseScale, max(20, ix1-ix0)), baseScale, muted, ix1)
				if cfgBool(t.Config, "show_brand", true) && iy1-7*baseScale > ny+9*baseScale {
					drawText(canvas, ix0, iy1-7*baseScale, "PERCHFRAME", baseScale, muted, ix1)
				}
				continue
			}
			line := fmt.Sprintf("%d SPECIES TODAY - %d %s", gd.TodaySpecies, gd.TodayCalls, callsWord)
			cy := iy0 + max(0, ((iy1-iy0)-7*baseScale)/2)
			rLim := ix1
			if cfgBool(t.Config, "show_brand", true) {
				bw := measureText("PERCHFRAME", baseScale)
				if ix1-bw > ix0+80 {
					drawText(canvas, ix1-bw, cy, "PERCHFRAME", baseScale, muted, ix1)
					rLim = ix1 - bw - 12
				}
			}
			tx := ix0
			tallyCol := accent
			if dither == "7color" && bg.R == 255 && bg.G == 255 && bg.B == 255 {
				// Pure ACeP green/red on white can wash out on 1px strokes; draw an accent dot + crisp black ink
				dotSz := max(5, 5*baseScale)
				dotY := cy + max(0, (7*baseScale-dotSz)/2)
				draw.Draw(canvas, image.Rect(ix0, dotY, ix0+dotSz, dotY+dotSz), &image.Uniform{C: accent}, image.Point{}, draw.Src)
				tx = ix0 + dotSz + 6*baseScale
				tallyCol = fg
			}
			drawText(canvas, tx, cy, line, baseScale, tallyCol, rLim)

		case "yard_title":
			ttl := strings.TrimSpace(gd.YardTitle)
			if ttl == "" {
				ttl = "BACKYARD BIRDS"
			}
			cy := iy0 + max(0, ((iy1-iy0)-7*baseScale)/2)
			rLim := ix1
			if cfgBool(t.Config, "show_status", true) {
				st := "OFFLINE"
				if gd.SourceOnline {
					st = "LIVE"
				}
				sw := measureText(st, baseScale)
				if ix1-sw > ix0+80 {
					drawText(canvas, ix1-sw, cy, st, baseScale, muted, ix1)
					rLim = ix1 - sw - 12
				}
			}
			drawText(canvas, ix0, cy, ttl, baseScale, fg, rLim)

		default:
			// Declarative custom widget.json output
			if custom, ok := gd.CustomOutputs[t.ID]; ok {
				cy := drawHeader(custom.Kicker)
				if custom.Value != "" {
					cy = drawWrappedText(canvas, ix0, cy, custom.Value, titleScale, fg, ix1, 2, 4*baseScale)
					cy += 4 * baseScale
				}
				if custom.Subtitle != "" && cy < iy1 {
					cy = drawWrappedText(canvas, ix0, cy, custom.Subtitle, baseScale, muted, ix1, 2, 3*baseScale)
					cy += 4 * baseScale
				}
				for _, r := range custom.Rows {
					if cy+7*baseScale > iy1 {
						break
					}
					cy = drawWrappedText(canvas, ix0, cy, r, baseScale, fg, ix1, 1, 4*baseScale)
				}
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

func decodeArt(imgBytes []byte) image.Image {
	if isSVG(imgBytes) {
		if svgImg, err := rasterizeSVG(imgBytes, 512, 512); err == nil {
			return svgImg
		}
		return nil
	}
	if decoded, _, err := image.Decode(bytes.NewReader(imgBytes)); err == nil {
		return decoded
	}
	return nil
}

func blitFit(canvas *image.RGBA, src image.Image, ox0, oy0, innerW, innerH int) {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 || innerW <= 0 || innerH <= 0 {
		return
	}
	scale := min(float64(innerW)/float64(sw), float64(innerH)/float64(sh))
	dw := max(1, int(float64(sw)*scale))
	dh := max(1, int(float64(sh)*scale))
	ox := ox0 + (innerW-dw)/2
	oy := oy0 + (innerH-dh)/2
	blitBilinear(canvas, src, ox, oy, dw, dh)
}

func pickBirdForTile(birds []GridBird, t widgets.Tile, autoIdx int) (GridBird, bool) {
	if len(birds) == 0 {
		return GridBird{}, false
	}
	slot := strings.TrimSpace(cfgString(t.Config, "slot", "auto"))
	idx := autoIdx
	if slot != "" && slot != "auto" {
		if n, err := strconv.Atoi(slot); err == nil && n >= 1 {
			idx = n - 1
		}
	}
	if idx < 0 || idx >= len(birds) {
		return GridBird{}, false
	}
	return birds[idx], true
}

func cfgBool(cfg map[string]any, key string, fallback bool) bool {
	if cfg == nil {
		return fallback
	}
	if v, ok := cfg[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return fallback
}

func cfgInt(cfg map[string]any, key string, fallback int) int {
	if cfg == nil {
		return fallback
	}
	if v, ok := cfg[key]; ok {
		switch x := v.(type) {
		case float64:
			return int(x)
		case int:
			return x
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(x)); err == nil {
				return n
			}
		}
	}
	return fallback
}

func cfgString(cfg map[string]any, key, fallback string) string {
	if cfg == nil {
		return fallback
	}
	if v, ok := cfg[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return fallback
}

func trimClockSeconds(tm string) string {
	s := strings.TrimSpace(tm)
	if len(s) == 8 && s[2] == ':' && s[5] == ':' {
		return s[:5]
	}
	return s
}

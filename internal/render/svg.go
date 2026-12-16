package render

import (
	"bytes"
	"encoding/xml"
	"image"
	"image/color"
	"io"
	"math"
	"strconv"
	"strings"
)

type pt struct{ x, y float64 }

type svgStyle struct {
	fill        string
	stroke      string
	strokeWidth float64
	opacity     float64
	clipID      string
}

// isSVG reports whether raw looks like an SVG XML document.
func isSVG(raw []byte) bool {
	s := strings.TrimSpace(string(raw[:min(len(raw), 512)]))
	return strings.HasPrefix(s, "<svg") || (strings.HasPrefix(s, "<?xml") && strings.Contains(s, "<svg"))
}

// rasterizeSVG renders simple geometric SVGs (such as PaperBIRB) into a transparent RGBA image.
// Zero external dependencies; supports path (M/L/H/V/C/Q/Z), polygon, circle, ellipse, rect, line, g, and clipPath.
func rasterizeSVG(raw []byte, outW, outH int) (*image.RGBA, error) {
	if outW <= 0 {
		outW = 512
	}
	if outH <= 0 {
		outH = 512
	}
	img := image.NewRGBA(image.Rect(0, 0, outW, outH))

	vbX, vbY, vbW, vbH := 0.0, 0.0, 512.0, 512.0
	clips := make(map[string][]bool)

	type stackEntry struct {
		tag        string
		style      svgStyle
		inDefs     bool
		clipTarget string
	}

	rootStyle := svgStyle{fill: "none", stroke: "none", strokeWidth: 1, opacity: 1}
	stack := []stackEntry{{tag: "", style: rootStyle}}

	dec := xml.NewDecoder(bytes.NewReader(raw))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return img, nil
		}
		switch t := tok.(type) {
		case xml.StartElement:
			tag := strings.ToLower(t.Name.Local)
			attrs := make(map[string]string, len(t.Attr))
			for _, a := range t.Attr {
				attrs[strings.ToLower(a.Name.Local)] = strings.TrimSpace(a.Value)
			}
			parent := stack[len(stack)-1]
			st := parent.style
			if v, ok := attrs["fill"]; ok {
				st.fill = v
			}
			if v, ok := attrs["stroke"]; ok {
				st.stroke = v
			}
			if v, ok := attrs["stroke-width"]; ok {
				if f, ferr := parseFloat(v); ferr == nil && f > 0 {
					st.strokeWidth = f
				}
			}
			if v, ok := attrs["opacity"]; ok {
				if f, ferr := parseFloat(v); ferr == nil {
					st.opacity *= clamp01(f)
				}
			}
			if v, ok := attrs["fill-opacity"]; ok {
				if f, ferr := parseFloat(v); ferr == nil {
					st.opacity *= clamp01(f)
				}
			}
			if v, ok := attrs["clip-path"]; ok {
				st.clipID = parseURLRef(v)
			}

			inDefs := parent.inDefs || tag == "defs" || tag == "filter"
			clipTarget := parent.clipTarget
			if tag == "clippath" {
				clipTarget = attrs["id"]
				if clipTarget != "" {
					clips[clipTarget] = make([]bool, outW*outH)
				}
			}

			if tag == "svg" {
				if vb, ok := attrs["viewbox"]; ok {
					nums := parseNumbers(vb)
					if len(nums) == 4 && nums[2] > 0 && nums[3] > 0 {
						vbX, vbY, vbW, vbH = nums[0], nums[1], nums[2], nums[3]
					}
				}
			}

			stack = append(stack, stackEntry{tag: tag, style: st, inDefs: inDefs, clipTarget: clipTarget})

			scaleX := float64(outW) / vbW
			scaleY := float64(outH) / vbH
			tx := func(x float64) float64 { return (x - vbX) * scaleX }
			ty := func(y float64) float64 { return (y - vbY) * scaleY }
			avgScale := (scaleX + scaleY) * 0.5

			if clipTarget != "" && tag != "clippath" {
				mask := clips[clipTarget]
				polys := elementToPolys(tag, attrs, tx, ty, scaleX, scaleY)
				for _, poly := range polys {
					fillPolyMask(mask, outW, outH, poly)
				}
				continue
			}
			if inDefs {
				continue
			}

			var clipMask []bool
			if st.clipID != "" {
				clipMask = clips[st.clipID]
			}

			if tag == "line" {
				x1, _ := parseFloat(attrs["x1"])
				y1, _ := parseFloat(attrs["y1"])
				x2, _ := parseFloat(attrs["x2"])
				y2, _ := parseFloat(attrs["y2"])
				if c, ok := parseSVGColor(st.stroke, st.opacity); ok {
					drawThickLine(img, tx(x1), ty(y1), tx(x2), ty(y2), st.strokeWidth*avgScale, c, clipMask)
				}
				continue
			}

			polys := elementToPolys(tag, attrs, tx, ty, scaleX, scaleY)
			if len(polys) == 0 {
				continue
			}
			fillVal := st.fill
			if fillVal == "" {
				fillVal = "#000000"
			}
			if c, ok := parseSVGColor(fillVal, st.opacity); ok {
				for _, poly := range polys {
					fillPolyRGBA(img, poly, c, clipMask)
				}
			}
			if c, ok := parseSVGColor(st.stroke, st.opacity); ok && st.strokeWidth > 0 {
				sw := st.strokeWidth * avgScale
				for _, poly := range polys {
					for i := 0; i < len(poly); i++ {
						a := poly[i]
						b := poly[(i+1)%len(poly)]
						drawThickLine(img, a.x, a.y, b.x, b.y, sw, c, clipMask)
					}
				}
			}

		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return img, nil
}

func elementToPolys(tag string, attrs map[string]string, tx, ty func(float64) float64, scaleX, scaleY float64) [][]pt {
	switch tag {
	case "path":
		return parsePathD(attrs["d"], tx, ty)
	case "polygon":
		nums := parseNumbers(attrs["points"])
		if len(nums) < 6 {
			return nil
		}
		poly := make([]pt, 0, len(nums)/2)
		for i := 0; i+1 < len(nums); i += 2 {
			poly = append(poly, pt{tx(nums[i]), ty(nums[i+1])})
		}
		return [][]pt{poly}
	case "circle":
		cx, _ := parseFloat(attrs["cx"])
		cy, _ := parseFloat(attrs["cy"])
		r, _ := parseFloat(attrs["r"])
		if r <= 0 {
			return nil
		}
		return [][]pt{ellipsePoly(tx(cx), ty(cy), r*scaleX, r*scaleY, 36)}
	case "ellipse":
		cx, _ := parseFloat(attrs["cx"])
		cy, _ := parseFloat(attrs["cy"])
		rx, _ := parseFloat(attrs["rx"])
		ry, _ := parseFloat(attrs["ry"])
		if rx <= 0 || ry <= 0 {
			return nil
		}
		return [][]pt{ellipsePoly(tx(cx), ty(cy), rx*scaleX, ry*scaleY, 40)}
	case "rect":
		x, _ := parseFloat(attrs["x"])
		y, _ := parseFloat(attrs["y"])
		w, _ := parseFloat(attrs["width"])
		h, _ := parseFloat(attrs["height"])
		if w <= 0 || h <= 0 {
			return nil
		}
		return [][]pt{{
			{tx(x), ty(y)},
			{tx(x + w), ty(y)},
			{tx(x + w), ty(y + h)},
			{tx(x), ty(y + h)},
		}}
	}
	return nil
}

func ellipsePoly(cx, cy, rx, ry float64, steps int) []pt {
	poly := make([]pt, steps)
	for i := 0; i < steps; i++ {
		ang := 2 * math.Pi * float64(i) / float64(steps)
		poly[i] = pt{cx + rx*math.Cos(ang), cy + ry*math.Sin(ang)}
	}
	return poly
}

func parsePathD(d string, tx, ty func(float64) float64) [][]pt {
	tokens := tokenizePath(d)
	var polys [][]pt
	var cur []pt
	var cx, cy, sx, sy float64
	cmd := byte(0)
	i := 0

	nextNum := func() (float64, bool) {
		if i >= len(tokens) {
			return 0, false
		}
		v, err := strconv.ParseFloat(tokens[i], 64)
		if err != nil {
			return 0, false
		}
		i++
		return v, true
	}

	flush := func() {
		if len(cur) >= 3 {
			polys = append(polys, cur)
		}
		cur = nil
	}

	for i < len(tokens) {
		tok := tokens[i]
		if len(tok) == 1 && ((tok[0] >= 'A' && tok[0] <= 'Z') || (tok[0] >= 'a' && tok[0] <= 'z')) {
			cmd = tok[0]
			i++
		}
		switch cmd {
		case 'M', 'm':
			x, ok1 := nextNum()
			y, ok2 := nextNum()
			if !ok1 || !ok2 {
				return polys
			}
			flush()
			if cmd == 'm' {
				cx += x
				cy += y
			} else {
				cx, cy = x, y
			}
			sx, sy = cx, cy
			cur = append(cur, pt{tx(cx), ty(cy)})
			if cmd == 'M' {
				cmd = 'L'
			} else {
				cmd = 'l'
			}
		case 'L', 'l':
			x, ok1 := nextNum()
			y, ok2 := nextNum()
			if !ok1 || !ok2 {
				return polys
			}
			if cmd == 'l' {
				cx += x
				cy += y
			} else {
				cx, cy = x, y
			}
			cur = append(cur, pt{tx(cx), ty(cy)})
		case 'H', 'h':
			x, ok := nextNum()
			if !ok {
				return polys
			}
			if cmd == 'h' {
				cx += x
			} else {
				cx = x
			}
			cur = append(cur, pt{tx(cx), ty(cy)})
		case 'V', 'v':
			y, ok := nextNum()
			if !ok {
				return polys
			}
			if cmd == 'v' {
				cy += y
			} else {
				cy = y
			}
			cur = append(cur, pt{tx(cx), ty(cy)})
		case 'C', 'c':
			x1, ok1 := nextNum()
			y1, ok2 := nextNum()
			x2, ok3 := nextNum()
			y2, ok4 := nextNum()
			x3, ok5 := nextNum()
			y3, ok6 := nextNum()
			if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 {
				return polys
			}
			if cmd == 'c' {
				x1 += cx
				y1 += cy
				x2 += cx
				y2 += cy
				x3 += cx
				y3 += cy
			}
			const segs = 16
			for s := 1; s <= segs; s++ {
				t := float64(s) / segs
				u := 1 - t
				px := u*u*u*cx + 3*u*u*t*x1 + 3*u*t*t*x2 + t*t*t*x3
				py := u*u*u*cy + 3*u*u*t*y1 + 3*u*t*t*y2 + t*t*t*y3
				cur = append(cur, pt{tx(px), ty(py)})
			}
			cx, cy = x3, y3
		case 'Q', 'q':
			x1, ok1 := nextNum()
			y1, ok2 := nextNum()
			x2, ok3 := nextNum()
			y2, ok4 := nextNum()
			if !ok1 || !ok2 || !ok3 || !ok4 {
				return polys
			}
			if cmd == 'q' {
				x1 += cx
				y1 += cy
				x2 += cx
				y2 += cy
			}
			const segs = 12
			for s := 1; s <= segs; s++ {
				t := float64(s) / segs
				u := 1 - t
				px := u*u*cx + 2*u*t*x1 + t*t*x2
				py := u*u*cy + 2*u*t*y1 + t*t*y2
				cur = append(cur, pt{tx(px), ty(py)})
			}
			cx, cy = x2, y2
		case 'Z', 'z':
			cx, cy = sx, sy
			flush()
			cmd = 0
		default:
			i++
		}
	}
	flush()
	return polys
}

func tokenizePath(d string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(d); i++ {
		c := d[i]
		switch {
		case (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z'):
			if (c == 'e' || c == 'E') && cur.Len() > 0 {
				cur.WriteByte(c)
			} else {
				flush()
				out = append(out, string(c))
			}
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == ',':
			flush()
		case c == '-':
			if cur.Len() > 0 {
				last := cur.String()[cur.Len()-1]
				if last != 'e' && last != 'E' {
					flush()
				}
			}
			cur.WriteByte(c)
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return out
}

func fillPolyMask(mask []bool, w, h int, poly []pt) {
	scanPoly(w, h, poly, func(x, y int) {
		mask[y*w+x] = true
	})
}

func fillPolyRGBA(img *image.RGBA, poly []pt, c color.RGBA, clip []bool) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	scanPoly(w, h, poly, func(x, y int) {
		if clip != nil && !clip[y*w+x] {
			return
		}
		blendPixel(img, x, y, c)
	})
}

func scanPoly(w, h int, poly []pt, plot func(x, y int)) {
	if len(poly) < 3 {
		return
	}
	minY, maxY := poly[0].y, poly[0].y
	for _, p := range poly[1:] {
		if p.y < minY {
			minY = p.y
		}
		if p.y > maxY {
			maxY = p.y
		}
	}
	y0 := max(0, int(math.Floor(minY)))
	y1 := min(h-1, int(math.Ceil(maxY)))
	xs := make([]float64, 0, 16)

	for y := y0; y <= y1; y++ {
		fy := float64(y) + 0.5
		xs = xs[:0]
		for i := 0; i < len(poly); i++ {
			a := poly[i]
			b := poly[(i+1)%len(poly)]
			if (a.y <= fy && b.y > fy) || (b.y <= fy && a.y > fy) {
				t := (fy - a.y) / (b.y - a.y)
				xs = append(xs, a.x+t*(b.x-a.x))
			}
		}
		// Insertion sort small intersection slice
		for i := 1; i < len(xs); i++ {
			v := xs[i]
			j := i - 1
			for j >= 0 && xs[j] > v {
				xs[j+1] = xs[j]
				j--
			}
			xs[j+1] = v
		}
		for i := 0; i+1 < len(xs); i += 2 {
			xStart := max(0, int(math.Ceil(xs[i]-0.5)))
			xEnd := min(w-1, int(math.Floor(xs[i+1]-0.5)))
			for x := xStart; x <= xEnd; x++ {
				plot(x, y)
			}
		}
	}
}

func drawThickLine(img *image.RGBA, x1, y1, x2, y2, width float64, c color.RGBA, clip []bool) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	r := math.Max(0.75, width*0.5)
	r2 := r * r
	minX := max(0, int(math.Floor(math.Min(x1, x2)-r-1)))
	maxX := min(w-1, int(math.Ceil(math.Max(x1, x2)+r+1)))
	minY := max(0, int(math.Floor(math.Min(y1, y2)-r-1)))
	maxY := min(h-1, int(math.Ceil(math.Max(y1, y2)+r+1)))
	dx, dy := x2-x1, y2-y1
	len2 := dx*dx + dy*dy

	for y := minY; y <= maxY; y++ {
		py := float64(y) + 0.5
		for x := minX; x <= maxX; x++ {
			if clip != nil && !clip[y*w+x] {
				continue
			}
			px := float64(x) + 0.5
			t := 0.0
			if len2 > 0 {
				t = clamp01(((px-x1)*dx + (py-y1)*dy) / len2)
			}
			nx := x1 + t*dx - px
			ny := y1 + t*dy - py
			if nx*nx+ny*ny <= r2 {
				blendPixel(img, x, y, c)
			}
		}
	}
}

func blendPixel(img *image.RGBA, x, y int, src color.RGBA) {
	if src.A == 0 {
		return
	}
	if src.A == 255 {
		img.SetRGBA(x, y, src)
		return
	}
	dst := img.RGBAAt(x, y)
	sa := float64(src.A) / 255.0
	da := float64(dst.A) / 255.0
	outA := sa + da*(1-sa)
	if outA <= 0 {
		return
	}
	// dst channels in *image.RGBA are already premultiplied; src from parseSVGColor is straight RGB.
	pmR := float64(src.R)*sa + float64(dst.R)*(1-sa)
	pmG := float64(src.G)*sa + float64(dst.G)*(1-sa)
	pmB := float64(src.B)*sa + float64(dst.B)*(1-sa)
	img.SetRGBA(x, y, color.RGBA{
		R: uint8(clampF(pmR)),
		G: uint8(clampF(pmG)),
		B: uint8(clampF(pmB)),
		A: uint8(clampF(outA * 255)),
	})
}

func parseSVGColor(raw string, opacity float64) (color.RGBA, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || s == "none" || s == "transparent" || strings.HasPrefix(s, "url(") {
		return color.RGBA{}, false
	}
	a := uint8(clampF(opacity * 255))
	if strings.HasPrefix(s, "#") {
		hex := s[1:]
		if len(hex) == 3 {
			r, err1 := strconv.ParseUint(string([]byte{hex[0], hex[0]}), 16, 8)
			g, err2 := strconv.ParseUint(string([]byte{hex[1], hex[1]}), 16, 8)
			b, err3 := strconv.ParseUint(string([]byte{hex[2], hex[2]}), 16, 8)
			if err1 == nil && err2 == nil && err3 == nil {
				return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: a}, true
			}
		} else if len(hex) == 6 {
			r, err1 := strconv.ParseUint(hex[0:2], 16, 8)
			g, err2 := strconv.ParseUint(hex[2:4], 16, 8)
			b, err3 := strconv.ParseUint(hex[4:6], 16, 8)
			if err1 == nil && err2 == nil && err3 == nil {
				return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: a}, true
			}
		}
	}
	switch s {
	case "black":
		return color.RGBA{0, 0, 0, a}, true
	case "white":
		return color.RGBA{255, 255, 255, a}, true
	}
	return color.RGBA{}, false
}

func parseURLRef(raw string) string {
	s := strings.TrimSpace(raw)
	if idx := strings.Index(s, "#"); idx >= 0 {
		s = s[idx+1:]
		s = strings.TrimRight(s, ") \"'")
		return s
	}
	return ""
}

func parseNumbers(s string) []float64 {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == ',' || r == '\t' || r == '\n' || r == '\r'
	})
	out := make([]float64, 0, len(fields))
	for _, f := range fields {
		if v, err := strconv.ParseFloat(f, 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}

func parseFloat(s string) (float64, error) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(s, "px"), "%"))
	return strconv.ParseFloat(s, 64)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

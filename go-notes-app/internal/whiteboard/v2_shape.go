package whiteboard

import (
	"fmt"
	"math"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"

	"go-notes-app/internal/whiteboard/godraw/doc"
	"go-notes-app/internal/whiteboard/godraw/editor"
	"go-notes-app/internal/whiteboard/godraw/geo"
)

var v2Types = map[string]string{
	"box": doc.TypeGeo, "note": doc.TypeNote, "text": doc.TypeText,
	"frame": doc.TypeFrame, "group": doc.TypeGroup, "edge": doc.TypeArrow,
	"line": doc.TypeLine, "stroke": doc.TypeDraw, "highlight": doc.TypeHighlight,
	"image": doc.TypeImage, "link": "bookmark",
}

type v2Properties struct {
	block v2Block
	used  map[string]bool
	err   error
}

func (p *v2Properties) values(key string) []string {
	if p.used == nil {
		p.used = map[string]bool{}
	}
	p.used[key] = true
	return p.block.properties[key]
}

func (p *v2Properties) value(key, fallback string) string {
	if v := p.values(key); len(v) != 0 {
		return v[0]
	}
	return fallback
}

func (p *v2Properties) fail(key, reason string) {
	if p.err == nil {
		p.err = p.block.problem(key + " " + reason)
	}
}

func (p *v2Properties) require(key string) string {
	value := p.value(key, "")
	if value == "" {
		p.fail(key, "is required")
	}
	return value
}

func (p *v2Properties) number(key string, fallback float64) float64 {
	v := p.value(key, "")
	if v == "" {
		return fallback
	}
	n, err := v2Number(v)
	if err != nil {
		p.fail(key, "must be a finite number")
	}
	return n
}

func (p *v2Properties) positive(key string, fallback float64) float64 {
	n := p.number(key, fallback)
	if n <= 0 {
		p.fail(key, "must be positive")
	}
	return n
}

func (p *v2Properties) fraction(key string, fallback float64) float64 {
	n := p.number(key, fallback)
	if n < 0 || n > 1 {
		p.fail(key, "must be between 0 and 1")
	}
	return n
}

func (p *v2Properties) enum(key, fallback string, allowed ...string) string {
	value := p.value(key, fallback)
	if !slices.Contains(allowed, value) {
		p.fail(key, "must be one of "+strings.Join(allowed, ", "))
	}
	return value
}

func (p *v2Properties) boolean(key string, fallback bool) bool {
	return p.enum(key, strconv.FormatBool(fallback), "true", "false") == "true"
}

func (p *v2Properties) pair(key, fallback string) geo.Vec {
	value := p.value(key, fallback)
	if value == "" {
		p.fail(key, "is required")
		return geo.Vec{}
	}
	x, y, ok := v2Pair(value)
	if !ok {
		p.fail(key, "must be two comma-separated numbers")
	}
	return geo.V(x, y)
}

func (p *v2Properties) check() error {
	if p.err != nil {
		return p.err
	}
	var unused []string
	for key := range p.block.properties {
		if !p.used[key] {
			unused = append(unused, key)
		}
	}
	if len(unused) != 0 {
		slices.Sort(unused)
		return p.block.problem("unknown or inapplicable properties: " + strings.Join(unused, ", "))
	}
	return nil
}

func v2Number(s string) (float64, error) {
	if strings.ContainsAny(s, "xXpP_") {
		return 0, fmt.Errorf("expected decimal number")
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
		return 0, fmt.Errorf("expected finite number")
	}
	return n, nil
}

func v2Pair(s string) (x, y float64, ok bool) {
	a, b, found := strings.Cut(s, ",")
	x, e1 := v2Number(a)
	y, e2 := v2Number(b)
	return x, y, found && e1 == nil && e2 == nil
}

func parseV2Shape(b v2Block, page doc.ID, index string, d *doc.Drawing) (*doc.Shape, error) {
	s := doc.NewShape(b.id, v2Types[b.kind])
	s.Index, s.Parent = index, page
	p := v2Properties{block: b}
	if ref := p.value("in", ""); ref != "" {
		if !validV2Ref(ref) {
			p.fail("in", "must be an @id")
		}
		s.Parent = doc.ID("shape:" + strings.TrimPrefix(ref, "@"))
	}
	at := ""
	if s.Type == doc.TypeArrow {
		at = "0,0"
	}
	pos := p.pair("at", at)
	s.X, s.Y = pos.X, pos.Y
	s.Rotation = p.number("rotate", 0) * (math.Pi / 180)
	s.Opacity = p.fraction("opacity", 1)
	s.Locked = p.boolean("locked", false)
	switch s.Type {
	case doc.TypeGeo, doc.TypeNote, doc.TypeText, doc.TypeArrow, doc.TypeFrame, doc.TypeDraw, doc.TypeHighlight, doc.TypeLine:
		if s.Type == doc.TypeNote {
			s.Color = "yellow"
		}
		s.Color = p.enum("color", s.Color, editor.Colors...)
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeNote, doc.TypeText, doc.TypeArrow:
		s.Text = b.text
		s.Font = p.enum("font", "draw", "draw", "sans", "serif", "mono")
	case doc.TypeFrame, "bookmark":
		s.Name = b.text
	default:
		if b.text != "" {
			return nil, b.problem("this object type has no text body")
		}
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeDraw, doc.TypeArrow:
		s.Fill = p.enum("fill", "none", "none", "semi", "solid", "pattern", "fill", "lined-fill")
		fallthrough
	case doc.TypeLine:
		s.Dash = p.enum("dash", "draw", "draw", "solid", "dashed", "dotted")
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeDraw, doc.TypeHighlight, doc.TypeLine, doc.TypeNote, doc.TypeText, doc.TypeArrow:
		s.Size = p.enum("weight", "m", "s", "m", "l", "xl")
		s.Scale = p.positive("scale", 1)
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeNote, doc.TypeArrow:
		s.LabelColor = p.enum("label-color", "black", editor.Colors...)
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeNote:
		s.Align = p.enum("align", "middle", "start", "middle", "end")
		s.VAlign = p.enum("valign", "middle", "start", "middle", "end")
		s.GrowY = p.number("grow", 0)
		if s.GrowY < 0 {
			p.fail("grow", "must be nonnegative")
		}
		s.URL = p.value("url", "")
	}
	switch s.Type {
	case doc.TypeGeo:
		s.Geo = p.enum("shape", "rectangle", editor.GeoKinds...)
	case doc.TypeText:
		s.TextAlign = p.enum("align", "start", "start", "middle", "end")
		if p.value("width", "") != "" {
			s.W, s.AutoSize = p.positive("width", 8), false
		}
	case doc.TypeNote:
		if p.value("font-adjust", "") != "" {
			adjustment := p.number("font-adjust", 0)
			s.FontAdjustment = &adjustment
		}
	case doc.TypeLine:
		if p.enum("curve", "straight", "straight", "smooth") == "smooth" {
			s.Spline = "cubic"
		}
		s.Points = nil
		index := ""
		for _, pair := range strings.Fields(p.require("points")) {
			x, y, ok := v2Pair(pair)
			if !ok {
				p.fail("points", "must contain x,y pairs")
				break
			}
			index = doc.IndexBetween(index, "")
			s.Points = append(s.Points, doc.LinePoint{ID: index, Index: index, X: x, Y: y})
		}
		if len(s.Points) < 2 {
			p.fail("points", "requires at least two points")
		}
	case doc.TypeDraw, doc.TypeHighlight:
		s.IsComplete = true
		scales := p.pair("scale-xy", "1,1")
		s.ScaleX, s.ScaleY = scales.X, scales.Y
		if s.ScaleX <= 0 || s.ScaleY <= 0 {
			p.fail("scale-xy", "must be positive")
		}
		if s.Type == doc.TypeDraw {
			s.IsClosed = p.boolean("closed", false)
		}
		for _, value := range p.values("segment") {
			parts := strings.Fields(value)
			if len(parts) < 2 || parts[0] != "free" && parts[0] != "straight" {
				p.fail("segment", "requires free or straight followed by points")
				break
			}
			seg := doc.Segment{Type: parts[0], Dim: strings.Count(parts[1], ",") + 1}
			for _, point := range parts[1:] {
				coords := strings.Split(point, ",")
				if (seg.Dim != 2 && seg.Dim != 3) || len(coords) != seg.Dim {
					p.fail("segment", "points must use consistent x,y or x,y,pressure coordinates")
					break
				}
				var values [3]float64
				for i, coord := range coords {
					n, err := v2Number(coord)
					if err != nil {
						p.fail("segment", "point coordinates must be finite numbers")
					}
					values[i] = n
				}
				if values[2] < 0 || values[2] > 1 {
					p.fail("segment", "pressure must be between 0 and 1")
				}
				seg.Points = append(seg.Points, doc.PointZ{X: values[0], Y: values[1], Z: values[2]})
			}
			s.IsPen = s.IsPen || seg.Dim == 3
			s.Segments = append(s.Segments, seg)
		}
		if len(s.Segments) == 0 {
			p.fail("segment", "is required")
		}
		s.IsPen = p.boolean("pen", s.IsPen)
	case doc.TypeArrow:
		if p.enum("route", "straight", "straight", "elbow") == "elbow" {
			s.Kind = "elbow"
		}
		s.Bend = p.number("bend", 0)
		if s.Kind == "elbow" && s.Bend != 0 {
			p.fail("bend", "cannot be used with elbow routing")
		}
		s.LabelPosition = p.fraction("label-at", 0.5)
		s.ElbowMidPoint = p.fraction("elbow-at", 0.5)
		s.HeadStart, s.HeadEnd, _ = strings.Cut(p.value("heads", "none,arrow"), ",")
		for _, head := range []string{s.HeadStart, s.HeadEnd} {
			if !slices.Contains([]string{"none", "arrow", "triangle", "square", "dot", "diamond", "inverted", "bar", "pipe"}, head) {
				p.fail("heads", "must contain two supported head styles")
			}
		}
		s.Start = parseV2Endpoint(&p, s, d, "from", "start")
		s.End = parseV2Endpoint(&p, s, d, "to", "end")
	case doc.TypeImage:
		s.URL = p.value("url", "")
		s.AltText = p.value("alt", "")
		s.FlipX = p.boolean("flip-x", false)
		s.FlipY = p.boolean("flip-y", false)
		s.Playing = p.boolean("playing", false)
		if crop := p.value("crop", ""); crop != "" {
			a, b, _ := strings.Cut(crop, " ")
			x, y, okA := v2Pair(a)
			w, h, okB := v2Pair(b)
			if !okA || !okB || x < 0 || y < 0 || w > 1 || h > 1 || w <= x || h <= y {
				p.fail("crop", "must contain two increasing normalized corner pairs")
			}
			s.Crop = &doc.Crop{TopLeft: geo.V(x, y), BottomRight: geo.V(w, h), IsCircle: p.boolean("crop-circle", false)}
		}
	case "bookmark":
		s.URL = p.require("url")
		if !validV2URL(s.URL) {
			p.fail("url", "must be an HTTP or HTTPS URL")
		}
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeFrame, doc.TypeImage, "bookmark":
		fallback := ""
		if s.Type == doc.TypeGeo || s.Type == "bookmark" {
			fallback = "240,120"
		}
		size := p.pair("size", fallback)
		s.W, s.H = size.X, size.Y
		if s.W <= 0 || s.H <= 0 {
			p.fail("size", "width and height must be positive")
		}
	}
	if s.Type == doc.TypeGeo {
		s.FlipX = p.boolean("flip-x", false)
		s.FlipY = p.boolean("flip-y", false)
	}
	if s.Type == doc.TypeImage {
		src := p.require("src")
		mime, valid := v2ImageSource(src)
		if !valid {
			p.fail("src", "must be a relative attachment path, HTTPS URL, or image data URL")
		}
		s.AssetID = doc.ID("asset:" + v2Ref(s.ID)[1:])
		name := path.Base(src)
		if mime != "" {
			name = "image"
		}
		w, h := s.W, s.H
		if p.value("native-size", "") != "" {
			size := p.pair("native-size", "")
			w, h = size.X, size.Y
			if w <= 0 || h <= 0 {
				p.fail("native-size", "width and height must be positive")
			}
		}
		d.Assets[s.AssetID] = &doc.Asset{ID: s.AssetID, Type: "image", Src: src, Mime: p.value("mime", mime),
			Name: p.value("asset-name", name), W: w, H: h}
	}
	return s, p.check()
}

func v2BindingID(id doc.ID, terminal string) doc.ID {
	return doc.ID("binding:" + v2Ref(id)[1:] + ":" + terminal)
}

func parseV2Endpoint(p *v2Properties, s *doc.Shape, d *doc.Drawing, key, terminal string) geo.Vec {
	value := p.require(key)
	origin := geo.V(s.X, s.Y)
	local := func(v geo.Vec) geo.Vec { return v.Sub(origin).Rot(-s.Rotation) }
	if !strings.HasPrefix(value, "@") {
		x, y, ok := v2Pair(value)
		if !ok {
			p.fail(key, "must be an endpoint reference or x,y")
		}
		return local(geo.V(x, y))
	}
	ref, anchor, precise := value, geo.V(0.5, 0.5), false
	if before, suffix, ok := strings.Cut(value, "."); ok && !strings.Contains(before, "(") {
		ref, precise = before, true
		switch suffix {
		case "n":
			anchor.Y = 0
		case "e":
			anchor.X = 1
		case "s":
			anchor.Y = 1
		case "w":
			anchor.X = 0
		default:
			p.fail(key, "unknown anchor side")
		}
	} else if before, suffix, ok := strings.Cut(value, "("); ok {
		ref, precise = before, true
		x, y, ok := v2Pair(strings.TrimSuffix(suffix, ")"))
		if !strings.HasSuffix(suffix, ")") || !ok || x < 0 || x > 1 || y < 0 || y > 1 {
			p.fail(key, "normalized anchor must contain two numbers between 0 and 1")
		}
		anchor = geo.V(x, y)
	}
	if !validV2Ref(ref) {
		p.fail(key, "must refer to an @id")
	}
	exact := p.boolean(key+"-exact", false)
	snap := p.enum(key+"-snap", "none", "none", "center", "edge-point", "edge")
	id := v2BindingID(s.ID, terminal)
	d.Bindings[id] = &doc.Binding{ID: id, Type: "arrow", From: s.ID, To: doc.ID("shape:" + strings.TrimPrefix(ref, "@")),
		Terminal: terminal, Anchor: anchor, IsPrecise: precise, IsExact: exact, Snap: snap}
	fallback := p.pair(key+"-point", v2Vec(origin))
	return local(fallback)
}

func v2Ref(id doc.ID) string {
	_, name, _ := strings.Cut(string(id), ":")
	return "@" + name
}

func validV2URL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Hostname() != "" && u.User == nil && (u.Scheme == "https" || u.Scheme == "http")
}

func v2ImageSource(s string) (string, bool) {
	if strings.HasPrefix(s, "data:image/") {
		media, data, ok := strings.Cut(strings.TrimPrefix(s, "data:"), ",")
		mime, base64 := strings.CutSuffix(media, ";base64")
		return mime, ok && base64 && data != "" && !strings.ContainsAny(data, " \t\r\n")
	}
	if strings.HasPrefix(s, "https://") {
		return "", validV2URL(s)
	}
	if s == "" || strings.HasPrefix(s, "/") || strings.ContainsAny(s, "\\:\r\n") {
		return "", false
	}
	return "", path.Clean(s) != "."
}

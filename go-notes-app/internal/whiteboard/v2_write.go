package whiteboard

import (
	"fmt"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"

	"go-notes-app/internal/whiteboard/godraw/doc"
	"go-notes-app/internal/whiteboard/godraw/geo"
)

func v2Blocks(d *doc.Drawing) ([]v2Block, error) {
	pageOf, err := v2PageOf(d)
	if err != nil {
		return nil, err
	}
	if len(d.Pages) == 0 {
		return nil, fmt.Errorf("whiteboard: expected at least one page")
	}
	newBlock := func(id doc.ID, kind string) v2Block {
		return v2Block{id: id, kind: kind, properties: map[string][]string{}}
	}
	board := newBlock(v2Document, "document")
	board.name = strings.TrimSpace(d.Name)
	if board.name == "" {
		board.name = "Whiteboard"
	}
	if d.GridSize > 0 && d.GridSize != 10 {
		board.set("grid", v2Float(d.GridSize))
	}
	blocks := []v2Block{board}
	pages := slices.Clone(d.Pages)
	slices.SortStableFunc(pages, func(a, b *doc.Page) int { return strings.Compare(a.Index, b.Index) })
	byPage := make(map[doc.ID][]*doc.Shape, len(pages))
	for _, s := range d.Shapes {
		byPage[pageOf[s.ID]] = append(byPage[pageOf[s.ID]], s)
	}
	bindings := map[doc.ID][2]*doc.Binding{}
	for _, bind := range d.Bindings {
		pair := bindings[bind.From]
		var slot int
		switch bind.Terminal {
		case "start":
			slot = 0
		case "end":
			slot = 1
		default:
			return nil, fmt.Errorf("whiteboard: unsupported binding %q", bind.ID)
		}
		if bind.Type != "arrow" || pair[slot] != nil || bind.To == bind.From || pageOf[bind.From] != pageOf[bind.To] ||
			d.Shapes[bind.From] == nil || d.Shapes[bind.From].Type != doc.TypeArrow || d.Shapes[bind.To] == nil {
			return nil, fmt.Errorf("whiteboard: invalid or unsupported binding %q", bind.ID)
		}
		pair[slot] = bind
		bindings[bind.From] = pair
	}
	ids := map[string]bool{}
	for _, page := range pages {
		p := newBlock(page.ID, "page")
		p.name = strings.TrimSpace(page.Name)
		if p.name == "" {
			p.name = "Page"
		}
		if err := p.checkID(ids); err != nil {
			return nil, err
		}
		blocks = append(blocks, p)
		shapes := byPage[page.ID]
		slices.SortFunc(shapes, func(a, b *doc.Shape) int {
			if i := strings.Compare(a.Index, b.Index); i != 0 {
				return i
			}
			return strings.Compare(string(a.ID), string(b.ID))
		})
		for _, s := range shapes {
			b := v2ShapeBlock(d, s, bindings[s.ID])
			if b.kind == "" {
				return nil, b.problem("unsupported shape type " + s.Type)
			}
			if err := b.checkID(ids); err != nil {
				return nil, err
			}
			blocks = append(blocks, b)
		}
	}
	return blocks, nil
}

func (b v2Block) checkID(ids map[string]bool) error {
	id := v2Ref(b.id)
	if !validV2Ref(id) || ids[id] {
		return b.problem("invalid or duplicate Markdown ID " + id)
	}
	ids[id] = true
	return nil
}

func v2ShapeBlock(d *doc.Drawing, s *doc.Shape, binding [2]*doc.Binding) v2Block {
	b := v2Block{id: s.ID, properties: map[string][]string{}}
	for kind, model := range v2Types {
		if model == s.Type {
			b.kind = kind
			break
		}
	}
	origin := geo.V(s.X, s.Y)
	if s.Type != doc.TypeArrow || origin != (geo.Vec{}) {
		b.set("at", v2Vec(origin))
	}
	if !doc.IsPageID(s.Parent) {
		b.set("in", v2Ref(s.Parent))
	}
	if s.Rotation != 0 {
		b.set("rotate", v2Float(s.Rotation/(math.Pi/180)))
	}
	b.setNumber("opacity", s.Opacity, 1)
	if s.Locked {
		b.set("locked", "true")
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeNote, doc.TypeText, doc.TypeArrow:
		b.text = s.Text
		b.setDifferent("font", s.Font, "draw")
	case doc.TypeFrame, "bookmark":
		b.text = s.Name
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeNote, doc.TypeText, doc.TypeArrow, doc.TypeFrame, doc.TypeDraw, doc.TypeHighlight, doc.TypeLine:
		color := "black"
		if s.Type == doc.TypeNote {
			color = "yellow"
		}
		b.setDifferent("color", s.Color, color)
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeDraw, doc.TypeArrow:
		b.setDifferent("fill", s.Fill, "none")
		fallthrough
	case doc.TypeLine:
		b.setDifferent("dash", s.Dash, "draw")
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeDraw, doc.TypeHighlight, doc.TypeLine, doc.TypeNote, doc.TypeText, doc.TypeArrow:
		b.setDifferent("weight", s.Size, "m")
		b.setNumber("scale", s.Scale, 1)
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeNote, doc.TypeArrow:
		b.setDifferent("label-color", s.LabelColor, "black")
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeNote:
		b.setDifferent("align", s.Align, "middle")
		b.setDifferent("valign", s.VAlign, "middle")
		b.setNumber("grow", s.GrowY, 0)
		b.setDifferent("url", s.URL, "")
	}
	switch s.Type {
	case doc.TypeGeo:
		b.setDifferent("shape", s.Geo, "rectangle")
	case doc.TypeText:
		b.setDifferent("align", s.TextAlign, "start")
		if !s.AutoSize {
			b.set("width", v2Float(s.W))
		}
	case doc.TypeNote:
		if s.FontAdjustment != nil {
			b.set("font-adjust", v2Float(*s.FontAdjustment))
		}
	case doc.TypeLine:
		if s.Spline == "cubic" {
			b.set("curve", "smooth")
		}
		points := make([]string, len(s.Points))
		for i, p := range s.Points {
			points[i] = v2Vec(geo.V(p.X, p.Y))
		}
		b.set("points", strings.Join(points, " "))
	case doc.TypeDraw, doc.TypeHighlight:
		if s.ScaleX != 1 || s.ScaleY != 1 {
			b.set("scale-xy", v2Vec(geo.V(s.ScaleX, s.ScaleY)))
		}
		if s.Type == doc.TypeDraw && s.IsClosed {
			b.set("closed", "true")
		}
		hasPressure := false
		for _, segment := range s.Segments {
			hasPressure = hasPressure || segment.Dim == 3
			points := make([]string, 0, len(segment.Points)+1)
			points = append(points, segment.Type)
			for _, point := range segment.Points {
				value := v2Vec(geo.V(point.X, point.Y))
				if segment.Dim == 3 {
					value += "," + v2Float(point.Z)
				}
				points = append(points, value)
			}
			b.properties["segment"] = append(b.properties["segment"], strings.Join(points, " "))
		}
		if s.IsPen != hasPressure {
			b.set("pen", strconv.FormatBool(s.IsPen))
		}
	case doc.TypeArrow:
		if s.Kind == "elbow" {
			b.set("route", "elbow")
		} else {
			b.setNumber("bend", s.Bend, 0)
		}
		b.setNumber("label-at", s.LabelPosition, 0.5)
		b.setNumber("elbow-at", s.ElbowMidPoint, 0.5)
		b.setDifferent("heads", s.HeadStart+","+s.HeadEnd, "none,arrow")
		b.setEndpoint("from", s.Start, s.Rotation, origin, binding[0])
		b.setEndpoint("to", s.End, s.Rotation, origin, binding[1])
	case doc.TypeImage:
		if asset := d.Assets[s.AssetID]; asset != nil {
			b.set("src", asset.Src)
			if asset.W > 0 && asset.H > 0 && (asset.W != s.W || asset.H != s.H) {
				b.set("native-size", v2Vec(geo.V(asset.W, asset.H)))
			}
			mime, _ := v2ImageSource(asset.Src)
			name := path.Base(asset.Src)
			if mime != "" {
				name = "image"
			}
			if asset.Name != "" {
				b.setDifferent("asset-name", asset.Name, name)
			}
			if asset.Mime != "" {
				b.setDifferent("mime", asset.Mime, mime)
			}
		}
		if s.Playing {
			b.set("playing", "true")
		}
		b.setDifferent("url", s.URL, "")
		b.setDifferent("alt", s.AltText, "")
		if s.Crop != nil {
			b.set("crop", v2Vec(s.Crop.TopLeft)+" "+v2Vec(s.Crop.BottomRight))
			if s.Crop.IsCircle {
				b.set("crop-circle", "true")
			}
		}
	case "bookmark":
		b.set("url", s.URL)
	}
	switch s.Type {
	case doc.TypeGeo, doc.TypeImage:
		if s.FlipX {
			b.set("flip-x", "true")
		}
		if s.FlipY {
			b.set("flip-y", "true")
		}
	}
	switch s.Type {
	case doc.TypeGeo, "bookmark":
		b.setDifferent("size", v2Vec(geo.V(s.W, s.H)), "240,120")
	case doc.TypeImage, doc.TypeFrame:
		b.set("size", v2Vec(geo.V(s.W, s.H)))
	}
	return b
}

func (b v2Block) setEndpoint(key string, point geo.Vec, rotation float64, origin geo.Vec, binding *doc.Binding) {
	parent := origin.Add(point.Rot(rotation))
	if binding == nil {
		b.set(key, v2Vec(parent))
		return
	}
	ref := v2Ref(binding.To)
	if binding.IsPrecise {
		switch binding.Anchor {
		case geo.V(0.5, 0):
			ref += ".n"
		case geo.V(1, 0.5):
			ref += ".e"
		case geo.V(0.5, 1):
			ref += ".s"
		case geo.V(0, 0.5):
			ref += ".w"
		default:
			ref += "(" + v2Vec(binding.Anchor) + ")"
		}
	}
	b.set(key, ref)
	if point != (geo.Vec{}) {
		b.set(key+"-point", v2Vec(parent))
	}
	if binding.IsExact {
		b.set(key+"-exact", "true")
	}
	if binding.Snap != "" {
		b.setDifferent(key+"-snap", binding.Snap, "none")
	}
}

func v2Float(n float64) string { return strconv.FormatFloat(n, 'g', -1, 64) }
func v2Vec(v geo.Vec) string   { return v2Float(v.X) + "," + v2Float(v.Y) }

func (b v2Block) set(key, value string) { b.properties[key] = []string{value} }

func (b v2Block) setDifferent(key, value, fallback string) {
	if value != fallback {
		b.set(key, value)
	}
}

func (b v2Block) setNumber(key string, value, fallback float64) {
	if value != fallback {
		b.set(key, v2Float(value))
	}
}

var v2PropertyOrder = []string{
	"grid", "in", "at", "size", "width", "shape", "from", "to", "route", "bend", "heads", "from-point",
	"to-point", "from-exact", "to-exact", "from-snap", "to-snap", "label-at", "elbow-at",
	"src", "alt", "url", "native-size", "asset-name", "mime", "playing", "crop", "crop-circle", "flip-x", "flip-y", "curve", "points", "segment",
	"closed", "pen", "rotate", "scale", "scale-xy", "grow", "opacity", "locked", "color", "fill", "dash",
	"weight", "font", "label-color", "align", "valign", "font-adjust",
}

func (b v2Block) heading() string {
	switch b.kind {
	case "document":
		return "# " + b.name
	case "page":
		return "## page " + v2Ref(b.id) + " " + b.name
	default:
		return "### " + b.kind + " " + v2Ref(b.id)
	}
}

func (b v2Block) render(eol string) string {
	var out strings.Builder
	out.WriteString(b.heading() + eol)
	for _, key := range v2PropertyOrder {
		writeV2Property(&out, key, b.properties[key], eol)
	}
	out.WriteString(v2Quote(b.text, eol))
	return out.String()
}

func writeV2Property(out *strings.Builder, key string, values []string, eol string) {
	for _, v := range values {
		out.WriteString("- " + key + ": " + v + eol)
	}
}

func v2Quote(text, eol string) string {
	if text == "" {
		return ""
	}
	var out strings.Builder
	out.WriteString(eol)
	for _, line := range strings.Split(text, "\n") {
		if line == "" {
			out.WriteString(">" + eol)
		} else {
			out.WriteString("> " + line + eol)
		}
	}
	return out.String()
}

func (s *Source) renderBlock(old, next v2Block) string {
	prior := s.baseline[old.id]
	if next.kind != prior.kind {
		return next.render(s.eol)
	}
	original := s.markdown[old.start:old.end]
	if next.name == prior.name && next.text == prior.text && equalV2Properties(prior.properties, next.properties) {
		return original
	}
	var out strings.Builder
	heading, props, _ := strings.Cut(original, "\n")
	if next.name != prior.name {
		out.WriteString(next.heading() + s.eol)
	} else {
		out.WriteString(heading + s.eolFor(original))
	}
	emitted := map[string]bool{}
	for strings.HasPrefix(props, "- ") {
		line, rest, _ := strings.Cut(props, "\n")
		key, _, _ := strings.Cut(line[2:], ": ")
		if slices.Equal(prior.properties[key], next.properties[key]) {
			out.WriteString(line + s.eolFor(props))
		} else if !emitted[key] {
			writeV2Property(&out, key, next.properties[key], s.eol)
		}
		emitted[key] = true
		props = rest
	}
	for _, key := range v2PropertyOrder {
		if !emitted[key] && !slices.Equal(next.properties[key], prior.properties[key]) {
			writeV2Property(&out, key, next.properties[key], s.eol)
		}
	}
	if next.text == prior.text {
		out.WriteString(props)
	} else {
		out.WriteString(v2Quote(next.text, s.eol))
	}
	return out.String()
}

func (s *Source) eolFor(remainder string) string {
	if strings.ContainsRune(remainder, '\n') {
		return "\n"
	}
	return s.eol
}

func equalV2Properties(a, b map[string][]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		if !slices.Equal(value, b[key]) {
			return false
		}
	}
	return true
}

package nativeui

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"go-notes-app/internal/mindmap"
)

const (
	mindGapX       = 52
	mindGapY       = 14
	mindPadX       = 13
	mindLabelWidth = 240
	mindPadY       = 8
	mindMinZoom    = 0.5
	mindMaxZoom    = 3
)

var mindColors = [...]ui.Color{
	ui.RGB(74, 126, 212), ui.RGB(40, 147, 124), ui.RGB(174, 107, 178),
	ui.RGB(194, 125, 61), ui.RGB(129, 114, 209),
}

type mindGeometry struct {
	rect, bounds ui.Rect
	text         *ui.TextLayout
	spans        []ui.Span
	textZoom     float32
	left, folded bool
	foldLabel    string
	height       float32
	branch       int
	path         ui.Path
}

type mindLayout struct {
	nodes   []mindGeometry
	visible []int
	colors  [2]ui.Color
}

func mindSpans(title string, theme *ui.Theme) []ui.Span {
	in := mindInlines(title)
	var spans []ui.Span
	var walk func(int, int, ui.Span)
	walk = func(from, to int, style ui.Span) {
		for i := from; i < to; {
			item := in[i]
			span := style
			switch item.Kind {
			case parser.Emphasis:
				span.Italic = true
			case parser.Strong:
				span.Weight = 700
			case parser.Link:
				span.Color, span.Underline = theme.Accent, true
			case parser.Code:
				span.Font, span.Background, span.Radius = "monospace", theme.SurfacePressed, 3
			case parser.HTML:
				if mindBreak(item) {
					span.Text = "\n"
					spans = append(spans, span)
					i++
					continue
				}
			}
			if item.Next > i+1 {
				walk(i+1, item.Next, span)
			} else if item.Text != "" {
				span.Text = item.Text
				spans = append(spans, span)
			}
			i = max(i+1, item.Next)
		}
	}
	walk(0, len(in), ui.Span{})
	if len(spans) == 0 {
		spans = append(spans, ui.Span{Text: title})
	}
	return spans
}

func layoutMind(tree *mindmap.Map, folded func(int) bool, theme *ui.Theme, draft *mindDraft, base *mindLayout) *mindLayout {
	l := &mindLayout{nodes: make([]mindGeometry, len(tree.Nodes))}
	var measure func(int, int, bool) float32
	measure = func(id, branch int, left bool) float32 {
		n, g := tree.Nodes[id], &l.nodes[id]
		g.branch, g.left, g.folded = branch, left, folded(id)
		if g.folded && len(n.Children) > 0 {
			g.foldLabel = strconv.Itoa(len(n.Children))
		}
		if draft != nil && id == draft.previewID {
			g.rect.W, g.rect.H = draft.size.X, draft.size.Y
		} else {
			if base != nil {
				original := id
				if draft.adding && id > draft.previewID {
					original--
				}
				old := &base.nodes[original]
				g.spans = old.spans
				if old.left == g.left {
					g.text, g.textZoom = old.text, old.textZoom
				}
				g.rect.W, g.rect.H = old.rect.W, old.rect.H
			}
			if g.rect.W == 0 {
				g.spans = mindSpans(n.Title, theme)
				w, h := g.labelAt(id, 1).Size()
				g.rect.W, g.rect.H = max(70, w+2*mindPadX), max(36, h+2*mindPadY)
			}
		}
		l.visible = append(l.visible, id)
		var height [2]float32
		if !g.folded {
			for i, child := range n.Children {
				if id == 0 {
					branch, left = i, mindBranchLeft(tree, i)
				}
				side := mindSide(left)
				if height[side] > 0 {
					height[side] += mindGapY
				}
				height[side] += measure(child, branch, left)
			}
		}
		g.height = max(g.rect.H, height[0], height[1])
		return g.height
	}
	measure(0, 0, false)
	var place func(int, float32, float32)
	place = func(id int, x, middle float32) {
		n, g := tree.Nodes[id], &l.nodes[id]
		g.rect.X, g.rect.Y = x, middle-g.rect.H/2
		lo, hi := x, x+g.rect.W
		if len(n.Children) > 0 && (draft == nil || id != draft.previewID) {
			fold := mindFoldRect(g)
			lo, hi = min(lo, fold.X), max(hi, fold.X+fold.W)
		}
		if !g.folded {
			var height [2]float32
			for _, child := range n.Children {
				q := &l.nodes[child]
				side := mindSide(q.left)
				if height[side] > 0 {
					height[side] += mindGapY
				}
				height[side] += q.height
			}
			top := [2]float32{middle - height[0]/2, middle - height[1]/2}
			for _, child := range n.Children {
				q := &l.nodes[child]
				side := mindSide(q.left)
				y := top[side] + q.height/2
				from, to := x+g.rect.W, x+g.rect.W+mindGapX
				childX := to
				if q.left {
					from, to = x, x-mindGapX
					childX = to - q.rect.W
				}
				place(child, childX, y)
				midX := (from + to) / 2
				q.path.MoveTo(from, middle).CubeTo(midX, middle, midX, y, to, y)
				top[side] += q.height + mindGapY
				lo, hi = min(lo, q.bounds.X), max(hi, q.bounds.X+q.bounds.W)
			}
		}
		g.bounds = ui.Rect{X: lo, Y: middle - g.height/2, W: hi - lo, H: g.height}
	}
	place(0, 0, 0)
	return l
}

func mindBranchLeft(tree *mindmap.Map, index int) bool {
	return tree.Layout == mindmap.Bilateral && index < (len(tree.Nodes[0].Children)+1)/2
}

func mindSide(left bool) int {
	if left {
		return 1
	}
	return 0
}

func (v *mindViewState) screen(r ui.Rect) ui.Rect {
	return ui.Rect{X: v.panX + r.X*v.zoom, Y: v.panY + r.Y*v.zoom, W: r.W * v.zoom, H: r.H * v.zoom}
}

func (v *mindViewState) zoomAt(x, y, factor float32) {
	next := min(mindMaxZoom, max(mindMinZoom, v.zoom*factor))
	ratio := next / v.zoom
	v.panX, v.panY = x-(x-v.panX)*ratio, y-(y-v.panY)*ratio
	v.zoom = next
}

func (v *mindViewState) positionViewport() {
	if v.width <= 0 || v.height <= 0 {
		return
	}
	l := v.layout
	if v.fit {
		r := l.nodes[0].bounds
		v.zoom = min(1.3, max(mindMinZoom, min((v.width-50)/r.W, (v.height-40)/r.H)))
		v.panX, v.panY = (v.width-r.W*v.zoom)/2-r.X*v.zoom, (v.height-r.H*v.zoom)/2-r.Y*v.zoom
		if r.W*v.zoom > v.width-50 && v.tree.Layout == mindmap.Bilateral {
			v.panX = (v.width - l.nodes[0].rect.W*v.zoom) / 2
		}
		v.fit, v.reveal, v.anchor = false, false, nil
	}
	if v.anchor != nil {
		r := v.screen(l.nodes[v.selected].rect)
		v.panX += v.anchor.X - r.X
		v.panY += v.anchor.Y - r.Y - r.H/2
		v.anchor = nil
	}
	if v.reveal {
		r := v.screen(l.nodes[v.selected].rect)
		if v.draft != nil {
			r = v.draftRect()
			x := max(24, min(r.X, v.width-24-r.W))
			y := max(20, min(r.Y, v.height-20-r.H))
			v.panX += x - r.X
			v.panY += y - r.Y
		} else {
			if r.X < 24 || r.X+r.W > v.width-24 {
				v.panX += max(24, (v.width-r.W)/2) - r.X
			}
			if r.Y < 20 || r.Y+r.H > v.height-20 {
				v.panY += max(20, (v.height-r.H)/2) - r.Y
			}
		}
		v.reveal = false
	}
}

func (v *mindViewState) draftRect() ui.Rect {
	d := v.draft
	r := v.layout.nodes[d.node].rect
	if d.previewLayout != nil {
		r = d.previewLayout.nodes[d.previewID].rect
	}
	r = v.screen(r)
	r.W = min(max(140, r.W), max(140, v.width-38))
	return r
}

func (v *mindViewState) hit(x, y float32) (int, bool) {
	l, tree := v.layout, v.tree
	if d := v.draft; d != nil && d.previewLayout != nil {
		l, tree = d.previewLayout, d.preview
	}
	for _, id := range l.visible {
		g := l.nodes[id]
		r := v.screen(g.rect)
		if r.Contains(x, y) {
			return id, false
		}
		if len(tree.Nodes[id].Children) > 0 {
			if v.screen(mindFoldRect(&g)).Contains(x, y) {
				return id, true
			}
		}
	}
	return -1, false
}

func mindFoldRect(g *mindGeometry) ui.Rect {
	r := g.rect
	width := max(20, 8+6*float32(len(g.foldLabel)))
	x := r.X + r.W + 4
	if g.left {
		x = r.X - width - 4
	}
	return ui.Rect{X: x, Y: r.Y + r.H/2 - 10, W: width, H: 20}
}

func mindOverlap(a, b ui.Rect) bool {
	return a.X+a.W >= b.X && b.X+b.W >= a.X && a.Y+a.H >= b.Y && b.Y+b.H >= a.Y
}

func (g *mindGeometry) labelAt(id int, zoom float32) *ui.TextLayout {
	if g.text == nil || g.textZoom != zoom {
		font := ui.Font{Size: 14 * zoom, LineHeight: 1.45}
		if id == 0 {
			font.Size, font.Weight = 18*zoom, 650
		}
		shape := ui.TextShape{Width: mindLabelWidth * zoom}
		if g.left {
			shape.Align = ui.End
		}
		g.text = ui.ShapeRichTextWith(g.spans, font, shape)
		g.textZoom = zoom
	}
	return g.text
}

func (g *mindGeometry) paintContent(p *ui.Painter, rect ui.Rect, id int, zoom float32, textColor ui.Color) {
	barX := rect.X + 4*zoom
	textX := rect.X + mindPadX*zoom
	if g.left {
		barX = rect.X + rect.W - 6*zoom
		textX = rect.X + rect.W - (mindPadX+mindLabelWidth)*zoom
	}
	if id != 0 {
		p.Fill(ui.Rect{X: barX, Y: rect.Y + 9*zoom, W: 2 * zoom, H: rect.H - 18*zoom}, mindColors[g.branch%len(mindColors)], zoom)
	}
	p.TextLayout(g.labelAt(id, zoom), textX, rect.Y+mindPadY*zoom, textColor)
}

func (a *App) paintMind(p *ui.Painter, bounds ui.Rect, theme *ui.Theme) {
	v := &a.mind
	if v.layout == nil {
		return
	}
	if v.width == 0 {
		v.panX, v.panY = 36, bounds.H/2
		if v.tree.Layout == mindmap.Bilateral {
			v.panX = (bounds.W - v.layout.nodes[0].rect.W*v.zoom) / 2
		}
	}
	v.width, v.height = bounds.W, bounds.H
	v.positionViewport()
	zoom := v.zoom
	world := ui.Rect{X: -v.panX / zoom, Y: -v.panY / zoom, W: bounds.W / zoom, H: bounds.H / zoom}
	screen := func(r ui.Rect) ui.Rect {
		r = v.screen(r)
		r.X += bounds.X
		r.Y += bounds.Y
		return r
	}
	paths := ui.Scaling(zoom, zoom).Then(ui.Translation(bounds.X+v.panX, bounds.Y+v.panY))
	l, tree := v.layout, v.tree
	draftID := -1
	if d := v.draft; d != nil && d.previewLayout != nil {
		l, tree, draftID = d.previewLayout, d.preview, d.previewID
	}
	p.Clip(bounds, 0, func() {
		var draw func(int)
		draw = func(id int) {
			g, n := &l.nodes[id], tree.Nodes[id]
			if !mindOverlap(g.bounds, world) {
				return
			}
			isFolded := g.folded
			if !isFolded {
				for _, child := range n.Children {
					q := &l.nodes[child]
					if mindOverlap(q.path.Bounds(), world) {
						p.Transform(paths, 0, 0, func() {
							p.StrokePath(&q.path, 1.7, mindColors[q.branch%len(mindColors)])
						})
					}
					draw(child)
				}
			}
			// The draft stays in the layout so its links and siblings keep their
			// positions. Its native input is the only surface drawn here.
			if id == draftID {
				return
			}
			r := screen(g.rect)
			fill, border := theme.Surface, theme.Border
			if id == 0 {
				border = theme.Accent
			}
			stroke := zoom
			if draftID == -1 && (id == v.selected || id == v.match) {
				fill, border, stroke = theme.SurfaceHover, theme.Accent, 2*zoom
			}
			if mindOverlap(r, bounds) {
				p.Fill(r, fill, 9*zoom)
				p.Stroke(r, border, 9*zoom, stroke)
				g.paintContent(p, r, id, zoom, theme.Text)
			}
			if len(n.Children) > 0 {
				fr := screen(mindFoldRect(g))
				p.Fill(fr, theme.Surface, 10*zoom)
				p.Stroke(fr, theme.Border, 10*zoom, zoom)
				x, y := fr.X+fr.W/2, fr.Y+fr.H/2
				if isFolded {
					p.Text(x-3*float32(len(g.foldLabel))*zoom, y-6*zoom, g.foldLabel, 10*zoom, theme.Text)
				} else {
					p.Line(x-3*zoom, y, x+3*zoom, y, zoom, theme.TextMuted)
				}
			}
			if s := v.press; s != nil && s.dragging && s.target == id {
				switch s.zone {
				case -1:
					p.Line(r.X, r.Y-4*zoom, r.X+r.W, r.Y-4*zoom, 2*zoom, theme.Accent)
				case 1:
					p.Line(r.X, r.Y+r.H+4*zoom, r.X+r.W, r.Y+r.H+4*zoom, 2*zoom, theme.Accent)
				default:
					p.Stroke(r, theme.Accent, 9*zoom, 3*zoom)
				}
			}
		}
		draw(0)
		if s := v.press; s != nil && s.id >= 0 && s.dragging {
			g := &l.nodes[s.id]
			r := screen(g.rect)
			r.X, r.Y = bounds.X+s.lastX+12, bounds.Y+s.lastY+12
			p.Fill(r, theme.Surface, 7*zoom)
			p.Stroke(r, theme.Accent, 7*zoom, zoom)
			g.paintContent(p, r, s.id, zoom, theme.Text)
		}
	})
}

type mindPress struct {
	id, target, zone   int
	x, y, lastX, lastY float32
	pan, dragging      bool
	revision           uint64
}

func (a *App) mindPointer(tree *mindmap.Map, ev ui.InputEvent) bool {
	v := &a.mind
	switch ev.Kind {
	case ui.InputScroll, ui.InputZoom:
		if v.draft != nil {
			return true
		}
		if ev.Kind == ui.InputZoom {
			v.zoomAt(ev.X, ev.Y, ev.Scale)
		} else if ev.Mods&ui.Ctrl != 0 || ev.Mods&ui.Cmd != 0 {
			v.zoomAt(ev.X, ev.Y, float32(math.Exp(float64(-ev.DY/420))))
		} else {
			v.panX, v.panY = v.panX-ev.DX, v.panY-ev.DY
		}
		return true
	case ui.InputPointerDown:
		if ev.Button == 1 && v.draft == nil {
			if id, _ := v.hit(ev.X, ev.Y); id >= 0 {
				a.selectMind(tree, id, false)
			}
			return false
		}
		if ev.Button != 0 && ev.Button != 2 {
			return false
		}
		if d := v.draft; d != nil {
			id, _ := v.hit(ev.X, ev.Y)
			revision := a.docRevision
			if a.finishMindDraft(true, true) && id >= 0 {
				if d.adding && a.docRevision == revision && id >= d.previewID {
					id--
				}
				if current, err := a.mindMap(); err == nil && id >= 0 && id < len(current.Nodes) {
					a.selectMind(current, id, true)
				}
			}
			return true
		}
		id, fold := v.hit(ev.X, ev.Y)
		if ev.Button == 0 && id >= 0 {
			if fold {
				a.toggleMindFold(tree, id)
				v.focus = true
				return true
			}
			a.selectMind(tree, id, false)
			v.focus = true
			if ev.Clicks == 2 {
				a.startMindDraft(tree, id, false, false)
				return true
			}
		}
		v.press = &mindPress{id: id, target: -1, x: ev.X, y: ev.Y, lastX: ev.X, lastY: ev.Y,
			pan: ev.Button == 2 || id < 0, revision: a.docRevision}
		return true
	case ui.InputPointerMove:
		s := v.press
		if s == nil {
			return false
		}
		if s.pan {
			v.panX, v.panY = v.panX+ev.X-s.lastX, v.panY+ev.Y-s.lastY
		} else if s.id != 0 && (s.dragging || math.Hypot(float64(ev.X-s.x), float64(ev.Y-s.y)) >= 5) {
			s.dragging = true
			s.target, _ = v.hit(ev.X, ev.Y)
			if s.target >= 0 {
				for p := s.target; p >= 0; p = tree.Nodes[p].Parent {
					if p == s.id {
						s.target = -1
						break
					}
				}
			}
			s.zone = 0
			if s.target > 0 {
				r := v.screen(v.layout.nodes[s.target].rect)
				if ev.Y < r.Y+r.H/4 {
					s.zone = -1
				} else if ev.Y > r.Y+3*r.H/4 {
					s.zone = 1
				}
			}
		}
		s.lastX, s.lastY = ev.X, ev.Y
		return true
	case ui.InputPointerUp:
		s := v.press
		v.press = nil
		if s == nil {
			return false
		}
		if !ev.Canceled && s.dragging && s.target >= 0 && s.revision == a.docRevision {
			parent, before := s.target, -1
			if s.zone != 0 {
				parent = tree.Nodes[s.target].Parent
				if s.zone < 0 {
					before = s.target
				} else {
					for i, id := range tree.Nodes[parent].Children {
						if id == s.target && i+1 < len(tree.Nodes[parent].Children) {
							before = tree.Nodes[parent].Children[i+1]
							break
						}
					}
				}
			}
			if source, at, ok := tree.Move(s.id, parent, before); ok {
				if err := a.commitMind(source, at, false); err != nil {
					a.notice(err.Error())
				}
			}
		}
		return true
	}
	return false
}

func (a *App) toggleMindFold(tree *mindmap.Map, id int) {
	v := &a.mind
	n := tree.Nodes[id]
	if len(n.Children) == 0 {
		return
	}
	a.selectMind(tree, id, false)
	collapse := !v.isFolded(tree, id)
	if collapse == n.Collapsed {
		rect := v.screen(v.layout.nodes[id].rect)
		v.anchor = &ui.Point{X: rect.X, Y: rect.Y + rect.H/2}
		delete(v.expanded, id)
		v.layout = nil
		a.invalidate()
		return
	}
	if err := a.commitMind(tree.SetFolded(id, collapse), n.Start, true); err != nil {
		a.notice(err.Error())
	}
}

package nativeui

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

type slideHit struct {
	start int
	box   ui.Handle
}

type slideHits struct {
	sheet   ui.Handle
	source  string
	page    int
	areas   map[int]*slideHit
	visible []*slideHit
}

func (h *slideHits) begin(page int, source string) {
	if h.areas == nil || h.page != page || h.source != source {
		h.page, h.source = page, source
		h.areas = make(map[int]*slideHit)
	}
	h.visible = h.visible[:0]
}

// The absolute marker observes Markdown's default block layout without
// taking input or changing the block's geometry.
func (h *slideHits) mark(c *ui.Context, doc *parser.Document, index int) bool {
	b := doc.Block(index)
	switch b.Kind {
	case parser.Heading, parser.Paragraph, parser.CodeBlock, parser.Table, parser.MathBlock:
	default:
		return false
	}
	hit := h.areas[index]
	if hit == nil {
		hit = &slideHit{start: b.Start}
		h.areas[index] = hit
	}
	h.visible = append(h.visible, hit)
	ui.Box(c).Key("slide-block-marker").Absolute().Top(0).Bottom(0).Left(0).Right(0).
		IgnoreInput(true).AccessHidden(true).Bind(&hit.box)
	return false
}

func (h *slideHits) at(c *ui.Context, x, y float32) (int, bool) {
	sheet := h.sheet.Bounds(c)
	if sheet.W <= 0 {
		return 0, false
	}
	best := float32(math.Inf(1))
	offset := 0
	for _, hit := range h.visible {
		r := hit.box.Bounds(c)
		left := r.X - sheet.X
		if r.H <= 0 || x < left || x > left+r.W {
			continue
		}
		top := r.Y - sheet.Y
		distance := max(top-y, y-top-r.H, 0)
		if distance < best {
			offset, best = hit.start, distance
		}
	}
	return offset, best <= 24
}

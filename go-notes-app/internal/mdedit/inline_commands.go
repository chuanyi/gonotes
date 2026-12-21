package mdedit

import (
	"slices"

	"github.com/egoist/mygo/ui/markdown/parser"

	"go-notes-app/locales"
)

type formatSpan struct {
	start, textStart, textEnd, end int
}

func (e *Editor) inlineFormats(u *leaf) []formatSpan {
	if u.id < 0 || !u.isText() {
		return nil
	}
	ins := e.inlines(u.id)
	var spans []formatSpan
	var underlines []parser.Inline
	for i, in := range ins {
		switch in.Kind {
		case parser.Emphasis, parser.Strong, parser.Strikethrough:
			a, z := children(ins, i, in.Start)
			if in.Start < a && z < in.End {
				spans = append(spans, formatSpan{in.Start, a, z, in.End})
			}
		case parser.HTML:
			name, closing, ok := htmlTagName(in.Text)
			if !ok || name != "u" {
				continue
			}
			if !closing {
				underlines = append(underlines, in)
			} else if n := len(underlines); n != 0 {
				open := underlines[n-1]
				underlines = underlines[:n-1]
				spans = append(spans, formatSpan{open.Start, open.End, in.Start, in.End})
			}
		}
	}
	for _, mark := range allHighlights(e.src, ins, 0, len(ins)) {
		if mark.open {
			spans = append(spans, formatSpan{mark.from, mark.from + 2, mark.to - 2, mark.to})
		}
	}
	return spans
}

func (e *Editor) selectStyle() {
	u := e.unitAt(e.caret)
	if u == nil || e.sourceMode {
		return
	}
	best := formatSpan{start: -1}
	for _, span := range e.inlineFormats(u) {
		if span.start <= e.caret && e.caret <= span.end &&
			(best.start < 0 || span.end-span.start < best.end-best.start) {
			best = span
		}
	}
	if best.start >= 0 {
		e.Select(best.textStart, best.textEnd)
	}
}

// ClearInlineStyles clears complete style ranges. Partial selections leave
// a style intact so formatting outside the selection does not change.
func (e *Editor) ClearInlineStyles() {
	e.sync()
	a, z := e.selection()
	var marks []Range
	partial := false
	for _, u := range e.units() {
		if u.end < a || u.start > z {
			continue
		}
		for _, span := range e.inlineFormats(u) {
			if a == z && span.start <= a && a <= span.end ||
				a < z && a <= span.textStart && span.textEnd <= z {
				marks = append(marks, Range{span.start, span.textStart}, Range{span.textEnd, span.end})
			} else if a < span.textEnd && z > span.textStart {
				partial = true
			}
		}
	}
	if len(marks) == 0 {
		if partial && e.opts.OnNotice != nil {
			e.opts.OnNotice(locales.SelectFullFormatRange())
		}
		return
	}
	slices.SortFunc(marks, func(a, b Range) int { return a.Start - b.Start })
	merged := marks[:0]
	for _, mark := range marks {
		if n := len(merged); n > 0 && mark.Start <= merged[n-1].End {
			merged[n-1].End = max(merged[n-1].End, mark.End)
		} else {
			merged = append(merged, mark)
		}
	}
	e.begin(stepEdit)
	for i := len(merged) - 1; i >= 0; i-- {
		e.replace(merged[i].Start, merged[i].End, "")
	}
	e.commit(e.anchor, e.caret)
}

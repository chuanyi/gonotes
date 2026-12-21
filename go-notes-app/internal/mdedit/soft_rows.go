package mdedit

import (
	"sort"
	"strings"
)

// An empty line made with Shift+Enter is indistinguishable on disk
// from part of a paragraph separator. Keep its source span for this
// editing session only. Slices shared with undo steps are immutable.
type softRow struct {
	from, to             int
	continued, paragraph bool
	priorBreak           int
	conts                []cont
}

func (e *Editor) newlineAt(off int) string {
	end := lineEndAt(e.src, off)
	if end == len(e.src) {
		end = strings.LastIndexByte(e.src[:off], '\n')
	}
	if end > 0 && e.src[end-1] == '\r' {
		return "\r\n"
	}
	return "\n"
}

func (e *Editor) insertLeadingBreak(at int, prefix string, conts []cont, empty, paragraph bool) {
	br := e.newlineAt(at)
	ins := br + prefix
	if paragraph {
		ins = br + blankPrefix(prefix) + ins
	}
	row := softRow{paragraph: paragraph, from: at, to: at + len(ins), continued: e.phantom != nil && e.phantom.softBreak, conts: append([]cont(nil), conts...)}
	if p := e.phantom; p != nil && p.inputRow {
		row.priorBreak = p.at - p.breakStart
	}
	e.begin(stepEdit)
	e.replace(at, at, ins)
	i := sort.Search(len(e.softRows), func(i int) bool { return e.softRows[i].from >= at })
	rows := make([]softRow, len(e.softRows)+1)
	copy(rows, e.softRows[:i])
	rows[i] = row
	copy(rows[i+1:], e.softRows[i:])
	e.softRows = rows
	if empty {
		e.commitInputRow(&phantom{at: row.to, breakStart: at, inputRow: true, softBreak: !paragraph, conts: conts})
	} else {
		e.commit(row.to, row.to)
	}
}

func (e *Editor) moveSoftRows(from, to, size int) {
	if len(e.softRows) == 0 || e.softRows[len(e.softRows)-1].to <= from {
		return
	}
	rows := make([]softRow, 0, len(e.softRows))
	for _, r := range e.softRows {
		switch {
		case r.to <= from:
		case r.from >= to:
			// Filling an empty row makes its break ordinary Markdown.
			if from == r.from && size > 0 {
				continue
			}
			if to > r.from-r.priorBreak {
				r.priorBreak = 0
				r.continued = false
			}
			r.from += size - (to - from)
			r.to += size - (to - from)
		default:
			continue
		}
		rows = append(rows, r)
	}
	e.softRows = rows
}

// Merge explicit empty continuations with the ordinary Markdown leaves.
// A source row can have only one representation even if the parser
// counted the same line as a full empty paragraph.
func (e *Editor) projectSoftRows() {
	if len(e.softRows) == 0 {
		return
	}
	rest := e.leaves
	out := make([]*leaf, 0, len(rest)+len(e.softRows))
	for _, r := range e.softRows {
		start := lineStartAt(e.src, r.from)
		if strings.Trim(e.src[start:r.from], " \t>") != "" && len(r.conts) == 0 {
			continue
		}
		// An odd residual newline can pair with the explicit break in
		// the static parse. Do not render that pair a second time.
		for len(rest) > 0 && rest[0].start < r.from {
			if rest[0].kind == kBlank && rest[0].blankTo > r.from && !rest[0].terminal {
				rest = rest[1:]
				continue
			}
			out = append(out, rest[0])
			rest = rest[1:]
		}
		if len(out) > 0 && out[len(out)-1].end >= r.from {
			continue
		}
		for len(rest) > 0 && rest[0].kind == kBlank && rest[0].start < r.to {
			rest = rest[1:]
		}
		if len(rest) > 0 && rest[0].start == r.from {
			continue
		}
		l := &leaf{kind: kBlank, id: -1, lineStart: start, syntaxStart: r.from, start: r.from, end: r.from,
			blankFrom: r.from, blankTo: r.to, softAfter: !r.paragraph, softBefore: r.continued, conts: r.conts}
		// List bullets and task boxes belong on the first line,
		// even when the first text starts on a continuation.
		if len(rest) > 0 && len(l.conts) > 0 && rest[0].opensItem() && len(rest[0].conts) == len(l.conts) {
			next := rest[0]
			if it, ok := next.innerItem(); ok && it.start >= start && it.start < r.from {
				l.firstOf = append([]int(nil), next.firstOf...)
				l.conts = next.conts
				next.firstOf = next.firstOf[:0]
			}
		}
		out = append(out, l)
	}
	e.leaves = append(out, rest...)
}

// A leading continuation takes priority over list/quote backspace:
// removing it must not strip the container marker.
func (e *Editor) rowEndingAt(off int) (softRow, bool) {
	i := sort.Search(len(e.softRows), func(i int) bool { return e.softRows[i].to >= off })
	if i < len(e.softRows) && e.softRows[i].to == off {
		return e.softRows[i], true
	}
	return softRow{}, false
}

func (e *Editor) removeLeadingBreak(off int) bool {
	r, ok := e.rowEndingAt(off)
	if !ok {
		return false
	}
	e.begin(stepEdit)
	e.replace(r.from, r.to, "")
	if r.priorBreak > 0 && r.priorBreak <= r.from && strings.Trim(e.src[r.from-r.priorBreak:r.from], " \t>\r\n") == "" {
		e.commitInputRow(&phantom{at: r.from, breakStart: r.from - r.priorBreak, softBreak: r.continued, inputRow: true, conts: r.conts})
	} else {
		e.commit(r.from, r.from)
	}
	return true
}

package mdedit

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown/parser"
)

const sourceBlockLines = 16

// SourceMode reports whether Markdown is being edited as literal text.
func (e *Editor) SourceMode() bool { return e.sourceMode }

// Composing reports an active input-method composition.
func (e *Editor) Composing() bool { return e.composing || e.compose != "" }

// ToggleSourceMode switches the presentation of the same Markdown document.
// If the input method is composing, the switch follows its commit.
func (e *Editor) ToggleSourceMode() {
	if e.opts.Code != "" {
		return
	}
	e.SetSourceMode(e.sourceMode == e.toggleAfterCompose)
}

// SetSourceMode selects the Markdown view after any active IME composition.
func (e *Editor) SetSourceMode(source bool) {
	if source && e.opts.Code != "" {
		return
	}
	if e.Composing() {
		e.toggleAfterCompose = source != e.sourceMode
		return
	}
	e.toggleAfterCompose = false
	if source != e.sourceMode {
		e.setSourceMode(source)
	}
}

func (e *Editor) finishSourceMode() {
	if e.toggleAfterCompose && !e.composing && e.compose == "" {
		e.toggleAfterCompose = false
		e.setSourceMode(!e.sourceMode)
	}
}

func (e *Editor) setSourceMode(source bool) {
	e.layoutIfNeeded()
	top, inset := 0, e.padTop
	if e.scroll.Y > 0 {
		top = e.hitTest(e.colX, e.scroll.Y)
		if rect, ok := e.caretRect(top); ok {
			inset = rect.Y - e.scroll.Y
		}
	}
	if e.hasScrollTo {
		top = e.scrollTo
		if e.scrollForMode {
			inset = e.modeScrollInset
		}
	}
	anchor, caret := e.anchor, e.caret
	if !source {
		e.sourceSelection = [2]int{anchor, caret}
		e.hasSourceSelection = true
	} else if e.hasSourceSelection && e.richSelection == ([2]int{anchor, caret}) {
		anchor, caret = e.sourceSelection[0], e.sourceSelection[1]
	}
	e.breakCoalescing()
	e.sourceMode = source
	e.phantom, e.phantomStays = nil, false
	e.dragging, e.frozen, e.upstream, e.hasGoal = false, false, false, false
	e.diagDrag, e.diagPan = nil, nil
	e.railHover, e.railCardOn = -1, false
	e.leaves, e.leafSrc = nil, ""
	e.arena = [2]leafArena{}
	e.unitList = nil
	clear(e.railLeaves)
	clear(e.railNext)
	clear(e.views)
	e.sourceHeadings = nil
	e.rev++
	e.parsed = 0
	if !source && e.src == "" {
		e.phantom = e.emptyLine()
	}
	e.sync()
	e.anchor, e.caret = anchor, caret
	if !source {
		e.normalizeRichSelection()
		e.richSelection = [2]int{e.anchor, e.caret}
	}
	e.wantReveal = false
	e.scrollTo, e.hasScrollTo, e.scrollCenter = top, true, false
	e.scrollForMode, e.modeScrollInset = true, inset
	e.invalidate()
}

func (e *Editor) normalizeRichSelection() {
	anchor, caret := e.anchor, e.caret
	if anchor == caret {
		e.caret = e.normalize(caret, 1)
		e.anchor = e.caret
		return
	}
	// Normalize towards the selected text, preserving anchor direction.
	dir := 1
	if anchor > caret {
		dir = -1
	}
	e.anchor = e.normalize(anchor, dir)
	e.caret = e.normalize(caret, -dir)
	if dir > 0 && e.anchor > e.caret || dir < 0 && e.anchor < e.caret {
		e.anchor = e.caret
	}
}

// sourceLeaves lays out small groups of source lines. Lexer checkpoints
// carry fence and comment state across groups without retaining token arrays.
func sourceLeaves(src, previous string, old []*leaf, edit *pendingEdit, a *leafArena) []*leaf {
	a.reset()
	out := make([]*leaf, 0, len(old))
	var state uint64
	lexer := sourceLanguage.Tokenizer
	var tokens []editor.Token
	suffix, delta := len(src)+1, 0
	if edit != nil {
		delta = len(edit.text) - (edit.to - edit.from)
		// Keep the next unaffected block boundary after an edit adds or
		// removes lines, so later blocks keep their lexer checkpoints.
		i := sort.Search(len(old), func(i int) bool { return old[i].start > edit.to })
		if i < len(old) && old[i].kind == kSource {
			suffix = old[i].start + delta
		}
	}
	for start := 0; ; {
		l := a.get()
		l.kind, l.id, l.whole = kSource, -1, true
		l.start, l.lineStart, l.syntaxStart, l.lexStart = start, start, start, state
		limit := -1
		var unchanged *leaf
		oldStart := start
		if start >= suffix {
			oldStart -= delta
		}
		if i := sourceLeafIndex(old, oldStart); i >= 0 {
			o := old[i]
			end := start + o.end - o.start
			if o.kind == kSource && o.start == oldStart && end <= len(src) &&
				(end == len(src) || src[end] == '\n') &&
				src[start:end] == previous[o.start:o.end] {
				limit, unchanged = end, o
			}
		}
		// An empty line after a terminal newline is a real caret stop.
		off := start
		for count := 0; count < sourceBlockLines; count++ {
			end := lineEndAt(src, off)
			l.lines = append(l.lines, line{off: off, text: src[off:end]})
			l.end = end
			if end == len(src) || end == limit || end+1 == suffix {
				break
			}
			off = end + 1
		}
		if unchanged != nil && l.end == limit && unchanged.lexStart == state {
			state = unchanged.lexEnd
			l.view, l.vp, l.h = unchanged.view, unchanged.vp, unchanged.h
		} else {
			for _, ln := range l.lines {
				tokens, state = lexer.Tokenize(ln.text, state, tokens[:0])
			}
		}
		l.lexEnd = state
		out = append(out, l)
		if l.end == len(src) {
			return out
		}
		start = l.end + 1
	}
}

var sourceLanguage = editor.LanguageNamed("Markdown")

func sourceLeafIndex(leaves []*leaf, off int) int {
	i := sort.Search(len(leaves), func(i int) bool { return leaves[i].end >= off })
	if i == len(leaves) || off < leaves[i].start {
		return -1
	}
	return i
}

// markdownHeadings derives navigation from the parse even when the editor
// only has source lines for display.
func (e *Editor) markdownHeadings() []Heading {
	out := e.sourceHeadings[:0]
	var scratch leafArena
	for i, end := 1, e.doc.Block(0).Next; i < end; i++ {
		if e.doc.Block(i).Kind != parser.Heading {
			continue
		}
		scratch.reset()
		l := headingLeaf(&scratch, e.src, e.doc, i, nil)
		if !l.pending {
			out = append(out, Heading{
				Level: l.level, Offset: l.start,
				Text: strings.TrimSpace(e.plainText(e.doc.Inlines(i))),
			})
		}
	}
	return out
}

func (e *Editor) replaceSourceSelection(text string, kind stepKind) {
	from, to := e.selection()
	e.begin(kind)
	e.replace(from, to, text)
	end := from + len(text)
	e.commit(end, end)
}

func (e *Editor) deleteSource(dir int, word bool) {
	if e.anchor != e.caret {
		e.deleteSelection()
		return
	}
	other := e.step(e.caret, dir, word)
	if other == e.caret {
		return
	}
	from, to := min(e.caret, other), max(e.caret, other)
	kind := stepDelete
	if word {
		kind = stepEdit
	}
	e.begin(kind)
	e.replace(from, to, "")
	e.commit(from, from)
}

func (e *Editor) sourceTab(shift bool) {
	from, to := e.selection()
	if !shift && from == to {
		e.replaceSourceSelection("\t", stepEdit)
		return
	}
	start := lineStartAt(e.src, from)
	// A selection ending at column zero does not include that line.
	end := lineEndAt(e.src, max(from, to-1))
	anchor, caret := e.anchor, e.caret
	var b strings.Builder
	b.Grow(end - start)
	for at := start; at <= end; {
		lineEnd := lineEndAt(e.src, at)
		n := 0
		if shift {
			for n < 4 && at+n < lineEnd && e.src[at+n] == ' ' {
				n++
			}
			if n == 0 && at < lineEnd && e.src[at] == '\t' {
				n = 1
			}
			anchor -= min(n, max(e.anchor-at, 0))
			caret -= min(n, max(e.caret-at, 0))
		} else {
			b.WriteByte('\t')
			if e.anchor >= at {
				anchor++
			}
			if e.caret >= at {
				caret++
			}
		}
		b.WriteString(e.src[at+n : lineEnd])
		if lineEnd < end {
			b.WriteByte('\n')
		}
		at = lineEnd + 1
	}
	e.begin(stepEdit)
	e.replace(start, end, b.String())
	e.commit(anchor, caret)
}

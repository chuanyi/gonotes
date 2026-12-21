package mdedit

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// NewInline creates a single-line Markdown editor, whose view wraps to fit
// its container. Use InlineView to embed it in the surrounding UI.
func NewInline(src string, opts Options) *Editor {
	return newEditor(singleLineText(src), opts, true)
}

var inlineLineEndings = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ")

func singleLineText(s string) string { return inlineLineEndings.Replace(s) }

// parseInlineLine gives the block parser a paragraph even while the line
// starts with block syntax. Remove the prefix from the inline coordinates
// so every caret and edit still refers to the actual source.
func parseInlineLine(d *parser.Document, src string) []parser.Inline {
	const prefix = "x "
	d.Set(parserText(prefix + src))
	for i := range d.Children(0) {
		ins := d.Inlines(i)
		if len(ins) == 0 {
			return nil
		}
		out := make([]parser.Inline, len(ins))
		for j, in := range ins {
			in.Start, in.End = max(0, in.Start-len(prefix)), max(0, in.End-len(prefix))
			if j == 0 {
				in.Text = strings.TrimPrefix(in.Text, prefix)
				if in.End == 0 {
					in.Text = ""
				}
			}
			out[j] = in
		}
		return out
	}
	return nil
}

func (e *Editor) inlines(id int) []parser.Inline {
	if e.inline {
		return e.lineInlines
	}
	return e.doc.Inlines(id)
}

// InlineView builds the single-line editor without an inner scroll view.
// width is the last measured width of its containing field, if available.
// onKey handles container keys such as Enter and Escape after IME input.
func (e *Editor) InlineView(c *ui.Context, width float32, onKey func(ui.Key) bool) ui.Element {
	e.setLook(c.Theme())
	e.frame++
	e.services = c.Services()
	focused := e.handle.Focused(c)
	if focused && !e.focused {
		e.blinkStart = c.Now()
	}
	e.focused = focused
	if !focused {
		e.dragging, e.frozen = false, false
	}
	if width <= 0 {
		width = e.elemW
	}
	if width > 0 {
		e.colW = width
	}
	e.layoutIfNeeded()
	e.pruneViews()

	el := ui.Box(c).FillWidth().Height(e.docH).Focusable().FocusRing(false).Bind(&e.handle).
		Role(ui.RoleTextField).Label(e.opts.Label).HandleTextInput(e).Cursor(e.cursor).
		HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyEnter || ev.Key == ui.KeyEscape) {
				return e.Composing() || onKey != nil && onKey(ev.Key)
			}
			return e.input(ev)
		}).Draw(e.paint).ContextMenu(e.menu)
	if e.focused {
		phase := c.Now().Sub(e.blinkStart)
		if phase < 30*time.Second {
			c.After(blink - phase%blink)
		}
	}
	return el
}

// InlinePreviews shares parsed and styled card text between view frames.
// Each revision only keeps entries from the current board.
type InlinePreviews struct {
	editor   *Editor
	cache    map[string]InlinePreview
	revision uint64
}

// InlinePreview maps the rendered text back to the line's Markdown.
type InlinePreview struct {
	display display
	spans   []ui.Span
	font    ui.Font
	inlines []parser.Inline
}

func (p *InlinePreviews) Prepare(t *ui.Theme, size, lineHeight float32, revision uint64) {
	if p.editor == nil {
		p.editor = &Editor{inline: true, doc: parser.New(exts)}
	}
	e := p.editor
	old := e.lk.key()
	e.opts.FontSize, e.opts.LineHeight = size, lineHeight
	e.setLook(t)
	if p.cache == nil || old != e.lk.key() || p.revision != revision {
		p.cache = make(map[string]InlinePreview)
		p.revision = revision
	}
}

func (p *InlinePreviews) Line(src string) InlinePreview {
	if line, ok := p.cache[src]; ok {
		return line
	}
	e := p.editor
	ins := parseInlineLine(e.doc, src)
	b := builder{e: e, src: src, reveal: -1, fontSize: e.lk.size}
	b.inlines(ins, 0, len(src), istyle{})
	d := b.display()
	line := InlinePreview{display: d, spans: d.spans(), font: e.textFont(&leaf{kind: kPara}), inlines: ins}
	p.cache[src] = line
	return line
}

func (p InlinePreview) View(c *ui.Context) ui.Element {
	return ui.RichText(c, p.spans...).FillWidth().
		Font(p.font.Family).FontSize(p.font.Size).LineHeight(p.font.LineHeight)
}

// At finds the Markdown offset and link at a point in the rendered line.
func (p InlinePreview) At(x, y, width float32) (int, string) {
	layout := ui.ShapeRichTextWith(p.spans, p.font, ui.TextShape{Width: width})
	at := p.display.dispToSrc(layout.IndexAt(ui.Point{X: x, Y: y}), true)
	return at, inlineLinkAt(p.inlines, at, false)
}

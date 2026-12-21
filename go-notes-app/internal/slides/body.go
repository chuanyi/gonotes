package slides

import (
	"fmt"
	"slices"
	"strings"
)

type hiddenComment struct {
	raw, comment string
	standalone   bool
}

// PageBody holds editable Markdown and the positions of comments kept in
// the document while its body is being edited.
type PageBody struct {
	Text    string
	Offsets []int
	hidden  []hiddenComment
}

func (d *Deck) EditBody(page int) PageBody {
	p := d.Pages[page]
	body := PageBody{}
	comments := slices.Clone(p.Comments)
	slices.SortFunc(comments, func(a, b Comment) int { return a.Start - b.Start })
	var visible strings.Builder
	from := p.Start
	for _, comment := range comments {
		if comment.Start < from {
			continue
		}
		start, end := comment.Start, comment.End
		lineStart := max(p.Start, strings.LastIndexByte(d.Source[:start], '\n')+1)
		lineEnd := min(p.End, afterLine(d.Source, end))
		standalone := strings.TrimSpace(d.Source[lineStart:start]) == "" &&
			strings.TrimSpace(d.Source[end:lineEnd]) == ""
		if standalone && lineStart >= from {
			start, end = lineStart, lineEnd
		}
		visible.WriteString(d.Source[from:start])
		body.Offsets = append(body.Offsets, visible.Len())
		body.hidden = append(body.hidden, hiddenComment{d.Source[start:end], d.Source[comment.Start:comment.End], standalone})
		from = end
	}
	visible.WriteString(d.Source[from:p.End])
	body.Text = visible.String()
	return body
}

// EditOffset maps a page-relative source byte offset into the visible draft.
func (b PageBody) EditOffset(sourceOffset int) int {
	removed := 0
	for i, text := range b.hidden {
		start := b.Offsets[i] + removed
		if sourceOffset < start {
			break
		}
		if sourceOffset < start+len(text.raw) {
			return b.Offsets[i]
		}
		removed += len(text.raw)
	}
	return min(len(b.Text), max(0, sourceOffset-removed))
}

// Restore reconstructs the source and maps the draft caret to a byte offset
// in it. A standalone comment stays on its own line if its original line
// boundary was deleted.
func (b PageBody) Restore(text string, offsets []int, caret int) (string, int) {
	var out strings.Builder
	from := 0
	rawCaret := caret
	for i, comment := range b.hidden {
		at := max(from, offsets[i])
		if comment.standalone && at > 0 && text[at-1] != '\n' {
			at = min(len(text), afterLine(text, at))
		}
		out.WriteString(text[from:at])
		before := out.Len()
		if comment.standalone && at > 0 && text[at-1] != '\n' && at != from {
			out.WriteByte('\n')
		}
		out.WriteString(comment.raw)
		if comment.standalone && at < len(text) && !strings.HasSuffix(comment.raw, "\n") {
			out.WriteByte('\n')
		}
		if caret >= at {
			rawCaret += out.Len() - before
		}
		from = at
	}
	out.WriteString(text[from:])
	return out.String(), rawCaret
}

func (b PageBody) Commit(d *Deck, page int, text string, offsets []int) (string, error) {
	if text == b.Text {
		return d.Source, nil
	}
	restored, _ := b.Restore(text, offsets, 0)
	src, err := d.ReplacePage(page, restored)
	if err != nil || len(b.hidden) == 0 {
		return src, err
	}
	next, err := Parse(src)
	if err != nil {
		return "", err
	}
	comments := make(map[string]int)
	for _, c := range next.Pages[page].Comments {
		comments[src[c.Start:c.End]]++
	}
	for _, hidden := range b.hidden {
		if comments[hidden.comment] == 0 {
			return "", fmt.Errorf("此编辑会改变注释的 Markdown 结构，请在整份源码中修改")
		}
		comments[hidden.comment]--
	}
	return src, nil
}

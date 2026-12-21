package kanban

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"

	"go-notes-app/locales"
)

const Suffix = ".kanban.md"

func IsPath(path string) bool { return strings.HasSuffix(strings.ToLower(path), Suffix) }

// Entry points to one editable line and the payload inside that line.
type Entry struct {
	Text             string
	Offset           int
	line, start, end int
}

// ContainsOffset tests whether a source offset belongs to this entry's line.
func (e Entry) ContainsOffset(offset int) bool {
	return offset >= e.Offset && offset < e.Offset+e.end
}

type Column struct {
	Title Entry
	Cards []Entry
	end   int
}

type Board struct {
	Title        Entry
	Columns      []Column
	lines        []string
	finalNewline bool
}

type FormatError struct {
	Line, Offset int
	message      string
}

func (e *FormatError) LineNumber() int { return e.Line }

func (e *FormatError) Error() string { return locales.FormatErrorLine(e.Line, e.message) }

var (
	headingLine   = regexp.MustCompile("^ {0,3}#{1,2}[ \t]+")
	closingHashes = regexp.MustCompile("[ \t]+#+[ \t]*$")
	cardLine      = regexp.MustCompile("^ {0,3}(?:[-+]|[0-9]{1,9}\\.)[ \t]+")
)

// Parse accepts one H1 followed by H2 columns and single-line top-level
// items. Check every nonblank physical line, including reference definitions
// that the Markdown parser omitted, before allowing a structured edit.
func Parse(source string) (*Board, *FormatError) {
	b := &Board{lines: strings.Split(strings.TrimSuffix(source, "\n"), "\n"), finalNewline: strings.HasSuffix(source, "\n")}
	offsets := make([]int, len(b.lines))
	for i := 1; i < len(offsets); i++ {
		offsets[i] = offsets[i-1] + len(b.lines[i-1]) + 1
	}
	lineAt := func(offset int) int {
		return sort.Search(len(offsets), func(i int) bool { return offsets[i] > offset }) - 1
	}
	fail := func(line int, message string) (*Board, *FormatError) {
		return nil, &FormatError{line + 1, offsets[line], message}
	}
	used := make([]bool, len(b.lines))
	doc := parser.Parse(source)
	haveTitle := false
	for i := range doc.Children(0) {
		block := doc.Block(i)
		line := lineAt(block.Start)
		if block.Kind == parser.Heading {
			entry, ok := readEntry(b.lines[line], line, offsets[line], headingLine, true)
			if !ok || lineAt(max(block.Start, block.End-1)) != line {
				return fail(line, locales.KanbanHeadingFormat())
			}
			switch {
			case block.Level == 1 && !haveTitle:
				b.Title, haveTitle = entry, true
			case block.Level == 2 && haveTitle:
				if n := len(b.Columns); n != 0 {
					b.Columns[n-1].end = line
				}
				b.Columns = append(b.Columns, Column{Title: entry, end: len(b.lines)})
			default:
				return fail(line, locales.KanbanNeedsTitleAndColumns())
			}
			used[line] = true
			continue
		}
		if block.Kind != parser.List || len(b.Columns) == 0 {
			return fail(line, locales.KanbanCardsInColumns())
		}
		col := &b.Columns[len(b.Columns)-1]
		for j := range doc.Children(i) {
			item := doc.Block(j)
			line = lineAt(item.Start)
			entry, ok := readEntry(b.lines[line], line, offsets[line], cardLine, false)
			if !ok || lineAt(max(item.Start, item.End-1)) != line {
				return fail(line, locales.KanbanCardFormat())
			}
			for k := range doc.Children(j) {
				if doc.Block(k).Kind != parser.Paragraph {
					return fail(line, locales.KanbanInlineOnly())
				}
			}
			used[line] = true
			col.Cards = append(col.Cards, entry)
		}
	}
	for i, line := range b.lines {
		if !used[i] && strings.TrimSpace(line) != "" {
			return fail(i, locales.KanbanUnexpectedLine())
		}
	}
	if !haveTitle {
		return fail(0, locales.KanbanTitleRequired())
	}
	return b, nil
}

func readEntry(raw string, line, offset int, pattern *regexp.Regexp, heading bool) (Entry, bool) {
	prefix := pattern.FindStringIndex(raw)
	if prefix == nil {
		return Entry{}, false
	}
	start, end := prefix[1], len(strings.TrimRight(raw, " \t"))
	if heading {
		if closing := closingHashes.FindStringIndex(raw); closing != nil {
			end = closing[0]
		}
	}
	if start >= end {
		return Entry{}, false
	}
	return Entry{Text: raw[start:end], Offset: offset, line: line, start: start, end: end}, true
}

func (b *Board) source(lines []string) string {
	text := strings.Join(lines, "\n")
	if b.finalNewline {
		text += "\n"
	}
	return text
}

func (b *Board) Rename(entry Entry, text string) string {
	lines := slices.Clone(b.lines)
	raw := lines[entry.line]
	lines[entry.line] = raw[:entry.start] + text + raw[entry.end:]
	return b.source(lines)
}

func (b *Board) AddColumn(text string) string {
	lines := slices.Clone(b.lines)
	if strings.TrimSpace(lines[len(lines)-1]) != "" {
		lines = append(lines, "")
	}
	return b.source(append(lines, "## "+text))
}

func (b *Board) DeleteColumn(col int) string {
	c := b.Columns[col]
	return b.source(slices.Delete(slices.Clone(b.lines), c.Title.line, c.end))
}

func (b *Board) MoveColumn(col, before int) string {
	to := len(b.lines)
	if before < len(b.Columns) {
		to = b.Columns[before].Title.line
	}
	c := b.Columns[col]
	return b.move(c.Title.line, c.end, to)
}

func (b *Board) AddCard(col int, text string) string {
	c := b.Columns[col]
	prefix := "- "
	if len(c.Cards) != 0 {
		first := c.Cards[0]
		prefix = b.lines[first.line][:first.start]
		if strings.HasSuffix(strings.TrimSpace(prefix), ".") {
			prefix = "1. "
		}
	}
	return b.source(slices.Insert(slices.Clone(b.lines), b.cardPosition(col, 0), prefix+text))
}

func (b *Board) DeleteCard(col, card int) string {
	line := b.Columns[col].Cards[card].line
	return b.source(slices.Delete(slices.Clone(b.lines), line, line+1))
}

func (b *Board) MoveCard(col, card, toCol, before int) string {
	line := b.Columns[col].Cards[card].line
	return b.move(line, line+1, b.cardPosition(toCol, before))
}

func (b *Board) cardPosition(col, before int) int {
	c := b.Columns[col]
	switch {
	case before < len(c.Cards):
		return c.Cards[before].line
	case len(c.Cards) == 0:
		return c.Title.line + 1
	default:
		return c.Cards[len(c.Cards)-1].line + 1
	}
}

func (b *Board) move(start, end, to int) string {
	if start <= to && to <= end {
		return b.source(b.lines)
	}
	lines := slices.Delete(slices.Clone(b.lines), start, end)
	if to > end {
		to -= end - start
	}
	return b.source(slices.Insert(lines, to, b.lines[start:end]...))
}

package mindmap

import (
	"sort"
	"strings"
	"unicode/utf8"

	"go-notes-app/locales"
)

const Suffix = ".mind.md"

type Layout string

const (
	Tree      Layout = "tree"
	Bilateral Layout = "bilateral"
)

const metadataPrefix = "<!-- mind:"

func IsPath(path string) bool { return strings.HasSuffix(strings.ToLower(path), Suffix) }

type Node struct {
	Title                          string
	Collapsed                      bool
	Parent, Depth                  int
	Children                       []int
	Start, TextStart, TextEnd, End int
	line, lastLine                 int
}

type Map struct {
	Nodes        []Node
	Layout       Layout
	metadataLine int
	source       string
	lines        []string
	finalNewline bool
	newline      string
}

// FormatError identifies the first invalid line and its UTF-8 byte offset.
type FormatError struct {
	Line, Offset int
	message      string
}

func (e *FormatError) LineNumber() int { return e.Line }

func (e *FormatError) Error() string {
	return locales.FormatErrorLine(e.Line, e.message)
}

func Parse(source string) (*Map, *FormatError) {
	return read(source, true)
}

// Outline extracts recognizable topics from a source draft.
func Outline(source string) []Node {
	m, _ := read(source, false)
	return m.Nodes
}

func read(source string, strict bool) (*Map, *FormatError) {
	newline := "\n"
	if n := strings.Count(source, "\r\n"); n != 0 && n == strings.Count(source, "\n") {
		newline = "\r\n"
	}
	m := &Map{Layout: Tree, metadataLine: -1, source: source, newline: newline, finalNewline: strings.HasSuffix(source, newline)}
	m.lines = strings.Split(strings.TrimSuffix(source, newline), newline)
	var stack []int
	offset := 0
	for line, raw := range m.lines {
		start := offset
		offset += len(raw) + len(newline)
		raw = strings.TrimSuffix(raw, "\r")
		if line == 0 && strings.HasPrefix(raw, "\ufeff") {
			raw = strings.TrimPrefix(raw, "\ufeff")
			start += len("\ufeff")
		}
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if strings.HasPrefix(raw, metadataPrefix) {
			layout, collapsed, ok := readMetadata(raw)
			if len(m.Nodes) == 1 && m.metadataLine == -1 && ok {
				m.Layout, m.metadataLine, m.Nodes[0].Collapsed = layout, line, collapsed
			} else if strict {
				return nil, &FormatError{Line: line + 1, Offset: start, message: locales.MindMetadataFormat()}
			}
			continue
		}
		depth, prefix := 0, 2
		collapsed := false
		problem := ""
		if len(m.Nodes) == 0 {
			if !strings.HasPrefix(raw, "# ") {
				problem = locales.MindRootFormat()
			}
		} else {
			indent := len(raw) - len(strings.TrimLeft(raw, " "))
			depth, prefix = indent/2+1, indent+2
			switch {
			case indent%2 != 0 || !(strings.HasPrefix(raw[indent:], "- ") || strings.HasPrefix(raw[indent:], "+ ")):
				problem = locales.MindBranchFormat()
			case depth > len(stack):
				problem = locales.MindSkippedLevel()
			default:
				collapsed = raw[indent] == '+'
			}
		}
		if problem != "" {
			if strict {
				return nil, &FormatError{Line: line + 1, Offset: start, message: problem}
			}
			continue
		}
		title := strings.TrimSpace(raw[prefix:])
		if title == "" || !utf8.ValidString(title) || strings.ContainsAny(title, "\r\x00") {
			if strict {
				return nil, &FormatError{Line: line + 1, Offset: start, message: locales.MindSingleLineTopic()}
			}
			continue
		}
		for len(stack) > depth {
			m.closeNode(stack[len(stack)-1], line, start)
			stack = stack[:len(stack)-1]
		}
		parent := -1
		if depth > 0 {
			parent = stack[depth-1]
		}
		textStart := start + prefix + strings.Index(raw[prefix:], title)
		id := len(m.Nodes)
		m.Nodes = append(m.Nodes, Node{Title: title, Parent: parent, Depth: depth, Collapsed: collapsed,
			Start: start, TextStart: textStart, TextEnd: textStart + len(title), line: line})
		if parent >= 0 {
			m.Nodes[parent].Children = append(m.Nodes[parent].Children, id)
		}
		stack = append(stack, id)
	}
	if len(m.Nodes) == 0 && strict {
		return nil, &FormatError{Line: 1, message: locales.MindRootMissing()}
	}
	for _, id := range stack {
		m.closeNode(id, len(m.lines), len(source))
	}
	return m, nil
}

func readMetadata(raw string) (Layout, bool, bool) {
	payload, ok := strings.CutSuffix(strings.TrimSpace(raw[len(metadataPrefix):]), "-->")
	if !ok {
		return Tree, false, false
	}
	layout, collapsed := Tree, false
	var hasLayout, hasRoot bool
	for _, field := range strings.Fields(payload) {
		switch field {
		case "layout=tree", "layout=bilateral":
			if hasLayout {
				return Tree, false, false
			}
			layout, hasLayout = Layout(strings.TrimPrefix(field, "layout=")), true
		case "root=collapsed":
			if hasRoot {
				return Tree, false, false
			}
			collapsed, hasRoot = true, true
		default:
			return Tree, false, false
		}
	}
	return layout, collapsed, hasLayout || hasRoot
}

func (m *Map) SetLayout(layout Layout) string {
	if m.Layout == layout {
		return m.source
	}
	return m.updateMetadata(layout, m.Nodes[0].Collapsed)
}

func (m *Map) SetFolded(id int, folded bool) string {
	n := m.Nodes[id]
	if n.Collapsed == folded {
		return m.source
	}
	if id == 0 {
		return m.updateMetadata(m.Layout, folded)
	}
	marker := "-"
	if folded {
		marker = "+"
	}
	at := n.Start + 2*(n.Depth-1)
	return m.source[:at] + marker + m.source[at+1:]
}

func (m *Map) updateMetadata(layout Layout, rootFolded bool) string {
	var fields []string
	if layout != Tree {
		fields = append(fields, "layout="+string(layout))
	}
	if rootFolded {
		fields = append(fields, "root=collapsed")
	}
	line, end := m.metadataLine, m.metadataLine+1
	if line < 0 {
		line = m.Nodes[0].line + 1
		end = line
	}
	lines := append([]string(nil), m.lines[:line]...)
	if len(fields) > 0 {
		lines = append(lines, metadataPrefix+" "+strings.Join(fields, " ")+" -->")
	}
	return m.join(append(lines, m.lines[end:]...))
}

func (m *Map) closeNode(id, line, end int) {
	m.Nodes[id].lastLine, m.Nodes[id].End = line, end
}

func (m *Map) At(offset int) int {
	return max(0, sort.Search(len(m.Nodes), func(i int) bool { return m.Nodes[i].Start > offset })-1)
}

func (m *Map) Rename(id int, title string) string {
	n := m.Nodes[id]
	return m.source[:n.TextStart] + title + m.source[n.TextEnd:]
}

func (m *Map) Add(parent, before int, title string) (string, int) {
	at := m.insertion(parent, before)
	line := strings.Repeat("  ", m.Nodes[parent].Depth) + "- " + title
	lines := make([]string, 0, len(m.lines)+1)
	lines = append(lines, m.lines[:at]...)
	lines = append(lines, line)
	lines = append(lines, m.lines[at:]...)
	return m.join(lines), m.offsetOf(lines, at)
}

func (m *Map) Delete(id int) (string, int) {
	n := m.Nodes[id]
	lines := append(append([]string{}, m.lines[:n.line]...), m.lines[n.lastLine:]...)
	return m.join(lines), m.Nodes[n.Parent].Start
}

// before == -1 places the node after the parent's last child.
func (m *Map) Move(id, parent, before int) (string, int, bool) {
	if id <= 0 || parent < 0 || parent >= len(m.Nodes) {
		return m.source, 0, false
	}
	n := m.Nodes[id]
	if parent >= id && m.Nodes[parent].line < n.lastLine {
		return m.source, n.Start, false
	}
	at := m.insertion(parent, before)
	if (at == n.line || at == n.lastLine) && parent == n.Parent {
		return m.source, n.Start, false
	}
	if at > n.line && at < n.lastLine {
		return m.source, n.Start, false
	}
	rest := append(append([]string{}, m.lines[:n.line]...), m.lines[n.lastLine:]...)
	if at >= n.lastLine {
		at -= n.lastLine - n.line
	}
	delta := 2 * (m.Nodes[parent].Depth + 1 - n.Depth)
	lines := make([]string, 0, len(m.lines))
	lines = append(lines, rest[:at]...)
	for _, line := range m.lines[n.line:n.lastLine] {
		if strings.TrimSpace(line) != "" {
			if delta < 0 {
				line = line[-delta:]
			} else {
				line = strings.Repeat(" ", delta) + line
			}
		}
		lines = append(lines, line)
	}
	lines = append(lines, rest[at:]...)
	return m.join(lines), m.offsetOf(lines, at), true
}

func (m *Map) insertion(parent, before int) int {
	if before >= 0 {
		return m.Nodes[before].line
	}
	return m.Nodes[parent].lastLine
}

func (m *Map) join(lines []string) string {
	source := strings.Join(lines, m.newline)
	if m.finalNewline {
		source += m.newline
	}
	return source
}

func (m *Map) offsetOf(lines []string, at int) int {
	offset := 0
	for _, line := range lines[:at] {
		offset += len(line) + len(m.newline)
	}
	return offset
}

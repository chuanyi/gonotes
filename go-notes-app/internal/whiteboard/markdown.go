package whiteboard

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	mdtext "github.com/yuin/goldmark/text"

	"go-notes-app/internal/whiteboard/godraw/doc"
)

const (
	Suffix   = ".whiteboard.md"
	headerV2 = "<!-- whiteboard:2 -->"
)

type v2Block struct {
	id               doc.ID
	kind, name       string
	properties       map[string][]string
	text             string
	line, start, end int
}

// Source retains the original Markdown and its parsed canvas for incremental saves.
type Source struct {
	markdown, eol string
	blocks        []v2Block
	baseline      map[doc.ID]v2Block
	order         []v2Block
}

const v2Document doc.ID = "document:document"

func IsPath(path string) bool {
	return strings.HasSuffix(strings.ToLower(path), Suffix)
}

func Read(r io.Reader) (*doc.Drawing, *Source, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, nil, err
	}
	if !utf8.Valid(data) || bytes.ContainsRune(data, 0) {
		return nil, nil, fmt.Errorf("whiteboard: expected UTF-8 Markdown without NUL")
	}
	firstLine, _, _ := bytes.Cut(data, []byte{'\n'})
	if strings.TrimPrefix(strings.TrimSuffix(string(firstLine), "\r"), "\ufeff") != headerV2 {
		return nil, nil, fmt.Errorf("whiteboard line 1: expected %s", headerV2)
	}
	s := &Source{markdown: string(data), eol: "\n"}
	if bytes.HasSuffix(firstLine, []byte{'\r'}) {
		s.eol = "\r\n"
	}
	headings := goldmark.DefaultParser().Parse(mdtext.NewReader(data))
	starts := []int{0}
	for i, b := range data {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	page := doc.ID("")
	d := doc.New()
	d.Pages = nil
	ids := map[string]bool{}
	shapePages := map[doc.ID]doc.ID{}
	previousShape := ""
	for node := headings.FirstChild(); node != nil; node = node.NextSibling() {
		heading, ok := node.(*ast.Heading)
		if !ok || heading.Lines().Len() != 1 {
			continue
		}
		position := heading.Lines().At(0).Start
		line, _ := slices.BinarySearch(starts, position)
		if line == len(starts) || starts[line] != position {
			line--
		}
		if line < 1 {
			continue
		}
		first := v2Line(data, starts, line)
		marker := strings.Repeat("#", heading.Level) + " "
		if !strings.HasPrefix(first, marker) {
			continue
		}
		title := strings.TrimSpace(strings.TrimPrefix(first, marker))
		b := v2Block{line: line + 1, start: starts[line], properties: map[string][]string{}}
		switch heading.Level {
		case 1:
			if line != 1 {
				continue
			}
			b.id, b.kind, b.name = v2Document, "document", title
		case 2:
			kind, rest, _ := strings.Cut(title, " ")
			if kind != "page" {
				continue
			}
			id, name, _ := strings.Cut(strings.TrimSpace(rest), " ")
			b.kind, b.name = "page", strings.TrimSpace(name)
			b.id = doc.ID("page:" + strings.TrimPrefix(id, "@"))
			if !validV2Ref(id) || b.name == "" {
				return nil, nil, b.problem("expected ## page @id followed by its name")
			}
			if ids[id] {
				return nil, nil, b.problem("duplicate ID " + id)
			}
			ids[id] = true
			page, previousShape = b.id, ""
		case 3:
			kind, id, _ := strings.Cut(title, " ")
			id = strings.TrimSpace(id)
			if !validV2Ref(id) && !strings.HasPrefix(id, "@") && v2Types[kind] == "" {
				continue
			}
			b.kind = kind
			b.id = doc.ID("shape:" + strings.TrimPrefix(id, "@"))
			switch {
			case page == "":
				return nil, nil, b.problem("object must follow a page")
			case !validV2Ref(id):
				return nil, nil, b.problem("expected ### type @id")
			case v2Types[kind] == "":
				return nil, nil, b.problem("unknown object type " + kind)
			case ids[id]:
				return nil, nil, b.problem("duplicate ID " + id)
			}
			ids[id] = true
			shapePages[b.id] = page
		default:
			continue
		}
		i := line + 1
		for i < len(starts) && strings.HasPrefix(v2Line(data, starts, i), "- ") {
			key, value, ok := strings.Cut(v2Line(data, starts, i)[2:], ": ")
			if !ok || key == "" || strings.TrimSpace(value) == "" {
				return nil, nil, fmt.Errorf("whiteboard line %d, %s: expected - key: value", i+1, b.id)
			}
			if _, exists := b.properties[key]; exists && key != "segment" {
				return nil, nil, fmt.Errorf("whiteboard line %d, %s: duplicate property %s", i+1, b.id, key)
			}
			b.properties[key] = append(b.properties[key], strings.TrimSpace(value))
			i++
		}
		if b.kind != "page" && b.kind != "document" {
			firstQuote := i
			if i < len(starts) && v2Line(data, starts, i) == "" {
				firstQuote++
			}
			var body []string
			for j := firstQuote; j < len(starts); j++ {
				line := v2Line(data, starts, j)
				if line != ">" && !strings.HasPrefix(line, "> ") {
					break
				}
				body = append(body, strings.TrimPrefix(strings.TrimPrefix(line, ">"), " "))
				i = j + 1
			}
			b.text = strings.Join(body, "\n")
		}
		b.end = len(data)
		if i < len(starts) {
			b.end = starts[i]
		}
		switch b.kind {
		case "document":
			d.Name = b.name
			p := v2Properties{block: b}
			d.GridSize = p.number("grid", 10)
			if d.GridSize <= 0 {
				return nil, nil, b.problem("grid must be positive")
			}
			if err := p.check(); err != nil {
				return nil, nil, err
			}
		case "page":
			if len(b.properties) > 0 {
				return nil, nil, b.problem("pages have no properties")
			}
			index := ""
			if len(d.Pages) > 0 {
				index = d.Pages[len(d.Pages)-1].Index
			}
			d.Pages = append(d.Pages, &doc.Page{ID: b.id, Name: b.name, Index: doc.IndexBetween(index, "")})
		default:
			previousShape = doc.IndexBetween(previousShape, "")
			shape, err := parseV2Shape(b, page, previousShape, d)
			if err != nil {
				return nil, nil, err
			}
			d.Shapes[b.id] = shape
		}
		s.blocks = append(s.blocks, b)
	}
	if len(s.blocks) == 0 || s.blocks[0].id != v2Document || d.Name == "" {
		return nil, nil, fmt.Errorf("whiteboard line 2: expected a nonempty # title")
	}
	if len(d.Pages) == 0 {
		return nil, nil, fmt.Errorf("whiteboard: expected at least one ## page @id heading")
	}
	for _, b := range s.blocks {
		shape := d.Shapes[b.id]
		if shape == nil {
			continue
		}
		if shape.Parent != shapePages[b.id] {
			p := d.Shapes[shape.Parent]
			if p == nil || (p.Type != doc.TypeFrame && p.Type != doc.TypeGroup) || shapePages[p.ID] != shapePages[b.id] {
				return nil, nil, b.problem("in must refer to a frame or group on the same page")
			}
		}
		for _, terminal := range []string{"start", "end"} {
			if binding := d.Bindings[v2BindingID(b.id, terminal)]; binding != nil &&
				(binding.To == b.id || shapePages[binding.To] != shapePages[b.id]) {
				return nil, nil, b.problem(terminal + " must refer to another object on the same page")
			}
		}
	}
	if _, err := v2PageOf(d); err != nil {
		return nil, nil, err
	}
	s.order, err = v2Blocks(d)
	if err != nil {
		return nil, nil, err
	}
	s.baseline = v2BlockIndex(s.order)
	return d, s, nil
}

func v2Line(data []byte, starts []int, i int) string {
	end := len(data)
	if i+1 < len(starts) {
		end = starts[i+1]
	}
	return strings.TrimSuffix(strings.TrimSuffix(string(data[starts[i]:end]), "\n"), "\r")
}

func validV2Ref(ref string) bool {
	if len(ref) < 2 || ref[0] != '@' {
		return false
	}
	for i, c := range ref[1:] {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || i > 0 && (c == '-' || c == '_') {
			continue
		}
		return false
	}
	return true
}

func (b v2Block) problem(message string) error {
	if b.line > 0 {
		return fmt.Errorf("whiteboard line %d, object %q: %s", b.line, b.id, message)
	}
	return fmt.Errorf("whiteboard object %q: %s", b.id, message)
}

func v2PageOf(d *doc.Drawing) (map[doc.ID]doc.ID, error) {
	pages := make(map[doc.ID]doc.ID, len(d.Shapes)+len(d.Pages))
	for _, page := range d.Pages {
		pages[page.ID] = page.ID
	}
	for id := range d.Shapes {
		path := map[doc.ID]bool{}
		cur := id
		for pages[cur] == "" {
			if path[cur] {
				return nil, fmt.Errorf("whiteboard object %q: parent cycle", cur)
			}
			s := d.Shapes[cur]
			if s == nil {
				return nil, fmt.Errorf("whiteboard object %q: missing parent %q", id, cur)
			}
			path[cur] = true
			cur = s.Parent
		}
		page := pages[cur]
		for ancestor := range path {
			pages[ancestor] = page
		}
	}
	return pages, nil
}

func Write(w io.Writer, d *doc.Drawing, source *Source) error {
	blocks, err := v2Blocks(d)
	if err != nil {
		return err
	}
	var out strings.Builder
	if source == nil {
		out.WriteString(headerV2 + "\n")
		for i, b := range blocks {
			if i != 0 {
				out.WriteByte('\n')
			}
			out.WriteString(b.render("\n"))
		}
	} else {
		current := v2BlockIndex(blocks)
		// Preserve original ordering on ordinary edits. A structural edit
		// uses the canvas order so newly created objects land on their page.
		if slices.EqualFunc(source.order, blocks, func(a, b v2Block) bool { return a.id == b.id }) {
			cursor := 0
			for _, old := range source.blocks {
				out.WriteString(source.markdown[cursor:old.start])
				out.WriteString(source.renderBlock(old, current[old.id]))
				cursor = old.end
			}
			out.WriteString(source.markdown[cursor:])
		} else {
			original := v2BlockIndex(source.blocks)
			before := map[doc.ID][]string{}
			cursor := 0
			var pending []string
			for _, old := range source.blocks {
				gap := source.markdown[cursor:old.start]
				if gap != "" {
					pending = append(pending, gap)
				}
				if _, ok := current[old.id]; ok {
					before[old.id] = pending
					pending = nil
				}
				cursor = old.end
			}
			for i, b := range blocks {
				gaps := before[b.id]
				if len(gaps) == 0 && i != 0 {
					out.WriteString(source.eol)
				}
				for _, gap := range gaps {
					out.WriteString(gap)
				}
				if out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
					out.WriteString(source.eol)
				}
				if old, ok := original[b.id]; ok {
					out.WriteString(source.renderBlock(old, b))
				} else {
					out.WriteString(b.render(source.eol))
				}
			}
			for _, gap := range pending {
				out.WriteString(gap)
			}
			out.WriteString(source.markdown[cursor:])
		}
	}
	_, err = io.WriteString(w, out.String())
	return err
}

func v2BlockIndex(blocks []v2Block) map[doc.ID]v2Block {
	out := make(map[doc.ID]v2Block, len(blocks))
	for _, block := range blocks {
		out[block.id] = block
	}
	return out
}

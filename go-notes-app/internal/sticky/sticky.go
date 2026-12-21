package sticky

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"

	"go-notes-app/locales"
)

const (
	createdLayout = "2006-01-02 15:04:05"
	Suffix        = ".sticky.md"
	Template      = "# 便签集\n"
	prefix        = "<!-- gonotes-sticky "
	end           = "<!-- /gonotes-sticky -->"
	escape        = "<!-- gonotes-sticky-escape -->"
)

type createdConflictError struct{}

func (createdConflictError) Error() string { return locales.StickyTimeConflict() }

var ErrCreatedConflict error = createdConflictError{}

type formatError struct {
	line    int
	message string
}

func (e formatError) Error() string   { return e.message }
func (e formatError) LineNumber() int { return e.line }

type Metadata struct {
	Created string `json:"created"`
	Source  string `json:"source,omitempty"`
}

func (m Metadata) ID() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(m.Created)))
}

type Note struct {
	Metadata
	ID                    string
	Body                  string
	Tags                  []string
	Start, BodyStart, End int
}

type Collection struct {
	Notes []Note
	ByID  map[string]int
}

func IsPath(path string) bool { return strings.HasSuffix(strings.ToLower(path), Suffix) }

func Parse(source string) (Collection, error) {
	result := Collection{ByID: make(map[string]int)}
	var note *Note
	offset, lineNumber := 0, 0
	for raw := range strings.SplitSeq(source, "\n") {
		lineNumber++
		line := strings.TrimSuffix(raw, "\r")
		switch {
		case strings.HasPrefix(line, prefix):
			var m Metadata
			data, ok := strings.CutSuffix(strings.TrimPrefix(line, prefix), " -->")
			if note != nil || !ok || json.Unmarshal([]byte(data), &m) != nil {
				return Collection{}, formatError{lineNumber, locales.StickyMetadataInvalid(lineNumber)}
			}
			created, err := time.Parse(createdLayout, m.Created)
			if err != nil || created.Format(createdLayout) != m.Created {
				return Collection{}, formatError{lineNumber, locales.StickyTimeInvalid(lineNumber)}
			}
			id := m.ID()
			if _, found := result.ByID[id]; found {
				return Collection{}, formatError{lineNumber, locales.StickyDuplicateTime(lineNumber)}
			}
			note = &Note{Metadata: m, ID: id, Start: offset, BodyStart: offset + len(raw) + 1}
		case line == end:
			if note == nil {
				return Collection{}, formatError{lineNumber, locales.StickyMissingStart(lineNumber)}
			}
			note.End = min(len(source), offset+len(raw)+1)
			body := strings.ReplaceAll(source[note.BodyStart:offset], "\r\n", "\n")
			if trimmed, ok := strings.CutSuffix(body, "\n\n"); ok {
				body = trimmed
			} else {
				body = strings.TrimSuffix(body, "\n")
			}
			// A blank line after the header separates it from the Markdown.
			body = strings.TrimPrefix(body, "\n")
			note.Body = transformLines(body, false)
			note.Tags = tags(note.Body)
			result.ByID[note.ID] = len(result.Notes)
			result.Notes = append(result.Notes, *note)
			note = nil
		}
		offset += len(raw) + 1
	}
	if note != nil {
		return Collection{}, errors.New(locales.StickyMissingEnd(note.Created))
	}
	return result, nil
}

func (c Collection) Find(id string) (Note, bool) {
	i, ok := c.ByID[id]
	if !ok {
		return Note{}, false
	}
	return c.Notes[i], true
}

func (c Collection) At(offset int) (Note, bool) {
	i, found := slices.BinarySearchFunc(c.Notes, offset, func(n Note, x int) int {
		if x < n.Start {
			return 1
		}
		if x >= n.End {
			return -1
		}
		return 0
	})
	if !found {
		return Note{}, false
	}
	return c.Notes[i], true
}

func Encode(m Metadata, body string) string {
	header, _ := json.Marshal(m)
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	return prefix + string(header) + " -->\n\n" + transformLines(body, true) + "\n\n" + end + "\n"
}

func Append(source string, c Collection, m Metadata, body string) (string, bool, error) {
	if strings.TrimSpace(body) == "" {
		return source, false, nil
	}
	if existing, ok := c.Find(m.ID()); ok {
		body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
		if existing.Body == body && existing.Source == m.Source {
			return source, false, nil
		}
		return source, false, fmt.Errorf("%w: %s", ErrCreatedConflict, m.Created)
	}
	if source != "" {
		if !strings.HasSuffix(source, "\n") {
			source += "\n"
		}
		if !strings.HasSuffix(source, "\n\n") {
			source += "\n"
		}
	}
	return source + Encode(m, body), true, nil
}

func NewMetadata(created time.Time, source string) Metadata {
	return Metadata{Created: created.Local().Format(createdLayout), Source: source}
}

func transformLines(body string, encode bool) string {
	if !strings.Contains(body, "<!--") {
		return body
	}
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		if encode {
			if strings.HasPrefix(line, prefix) || line == end || strings.HasPrefix(line, escape) {
				lines[i] = escape + line
			}
		} else {
			lines[i] = strings.TrimPrefix(line, escape)
		}
	}
	return strings.Join(lines, "\n")
}

func tags(body string) []string {
	if !strings.Contains(body, "#") {
		return nil
	}
	source := []byte(body)
	root := goldmark.DefaultParser().Parse(text.NewReader(source))
	var out []string
	seen := map[string]bool{}
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.CodeSpan, *ast.CodeBlock, *ast.FencedCodeBlock, *ast.RawHTML, *ast.HTMLBlock, *ast.AutoLink:
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			segment := v.Segment
			for i, r := range source[segment.Start:segment.Stop] {
				if r != '#' {
					continue
				}
				at := segment.Start + i
				if at > 0 {
					prev, _ := utf8.DecodeLastRune(source[:at])
					if !unicode.IsSpace(prev) && !strings.ContainsRune("([{>*‘“（【「『，。；：、", prev) {
						continue
					}
				}
				tag := tagPath(string(source[at+1 : segment.Stop]))
				if tag != "" && !seen[tag] {
					seen[tag] = true
					out = append(out, tag)
				}
			}
		}
		return ast.WalkContinue, nil
	})
	return out
}

func tagPath(s string) string {
	part := false
	stop := 0
	for i, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_' || r == '-':
			part = true
			stop = i + utf8.RuneLen(r)
		case r == '/' && part:
			part = false
		default:
			return s[:stop]
		}
	}
	return s[:stop]
}

func (n Note) HasTag(path string) bool {
	if path == "" {
		return true
	}
	for _, tag := range n.Tags {
		if tag == path || strings.HasPrefix(tag, path+"/") {
			return true
		}
	}
	return false
}

// TagParagraph reports a paragraph made entirely of hashtag tokens.
func TagParagraph(source string) bool {
	seen := false
	for token := range strings.FieldsSeq(source) {
		name, ok := strings.CutPrefix(token, "#")
		if !ok || name == "" || tagPath(name) != name {
			return false
		}
		seen = true
	}
	return seen
}

// BodyInTag keeps a new entry within the selected branch without adding
// a redundant parent tag when the text already names a descendant.
func BodyInTag(body, path string) string {
	if path == "" || (Note{Tags: tags(body)}).HasTag(path) {
		return body
	}
	return "#" + path + "\n\n" + body
}

type Tag struct {
	Name, Path string
	Count      int
	Children   []*Tag
}

func (c Collection) TagTree() []*Tag {
	nodes := make(map[string]*Tag)
	var roots []*Tag
	for _, note := range c.Notes {
		counted := make(map[*Tag]bool)
		for _, tag := range note.Tags {
			path := ""
			children := &roots
			for name := range strings.SplitSeq(tag, "/") {
				if path != "" {
					path += "/"
				}
				path += name
				node := nodes[path]
				if node == nil {
					node = &Tag{Name: name, Path: path}
					nodes[path] = node
					*children = append(*children, node)
				}
				if !counted[node] {
					node.Count++
					counted[node] = true
				}
				children = &node.Children
			}
		}
	}
	var sortTree func([]*Tag)
	sortTree = func(tree []*Tag) {
		slices.SortFunc(tree, func(a, b *Tag) int { return strings.Compare(a.Name, b.Name) })
		for _, node := range tree {
			sortTree(node.Children)
		}
	}
	sortTree(roots)
	return roots
}

func WebSource(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}

// BodyOffset maps source positions into the editor's decoded body.
func (n Note) BodyOffset(source string, absolute int) int {
	if absolute <= n.BodyStart {
		return 0
	}
	if absolute >= n.End {
		return len(n.Body)
	}
	position := 0
	offset := n.BodyStart
	if source[offset] == '\n' {
		offset++
	}
	for line := range strings.SplitSeq(source[offset:absolute], "\n") {
		if strings.HasPrefix(source[offset:], escape) {
			position += max(0, len(line)-len(escape))
		} else {
			position += len(line)
		}
		offset += len(line) + 1
		if offset <= absolute {
			position++
		}
	}
	return min(position, len(n.Body))
}

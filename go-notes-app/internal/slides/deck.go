// Package slides reads Marp Markdown and keeps byte ranges for source edits.
package slides

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
	"go.yaml.in/yaml/v3"

	"go-notes-app/locales"
)

const Suffix = ".slides.md"
const Template = "---\nmarp: true\ntheme: default\nsize: '16:9'\n---\n\n# 新建幻灯片\n"

func IsPath(path string) bool { return strings.HasSuffix(strings.ToLower(path), Suffix) }

type Span struct{ Start, End int }

type Comment struct {
	Span
	Text       string
	Directives map[string]string
}

type Background struct {
	URL, Side, Fit string
	Percent        float32
}

type Page struct {
	Span
	Title, Markdown string
	Comments        []Comment
	Background      Background
	Style           map[string]string
	Number          int
	Warning         func() string
	previewGaps     []previewGap
	backgroundSpans []Span
}

type Deck struct {
	Source      string
	Front       Span
	Pages       []Page
	Theme, Size string
	Warning     func() string
	separators  []Span
	global      map[string]string
}

type FormatError struct {
	Line    int
	Message string
}

func (e *FormatError) LineNumber() int { return e.Line }

func (e *FormatError) Error() string { return locales.SlideErrorLine(e.Line, e.Message) }

func Parse(source string) (*Deck, error) {
	d := &Deck{Source: source, Theme: "default", Size: "16:9"}
	front, header, err := frontMatter(source)
	if err != nil {
		return nil, err
	}
	d.Front = front
	d.global = make(map[string]string)
	local, spot := make(map[string]string), make(map[string]string)
	p := Page{Span: Span{Start: front.End}}
	body := source[front.End:]
	apply := func(fields map[string]string, offset int) error {
		for k, value := range fields {
			switch {
			case k == "headingDivider" && value != "" && value != "false" && value != "0" && value != "[]":
				return &FormatError{strings.Count(source[:offset], "\n") + 1, locales.SlideHeadingDividerUnsupported()}
			case isGlobal(k):
				d.global[k] = value
			case isLocal(k):
				local[k] = value
			case strings.HasPrefix(k, "_") && isLocal(k[1:]):
				spot[k[1:]] = value
			}
		}
		return nil
	}
	if err := apply(header, 0); err != nil {
		return nil, err
	}
	counter := 0
	var backgroundsForPage []Span
	finish := func(end int) error {
		p.End = end
		var hidden []Span
		for _, comment := range p.Comments {
			if err := apply(comment.Directives, comment.Start); err != nil {
				return err
			}
			hidden = append(hidden, comment.Span)
		}
		p.Style = make(map[string]string, len(local)+len(spot))
		for k, v := range local {
			p.Style[k] = v
		}
		for k, v := range spot {
			p.Style[k] = v
		}
		clear(spot)
		paginate := p.Style["paginate"]
		if paginate != "hold" && paginate != "skip" {
			counter++
		}
		if paginate == "true" || paginate == "hold" {
			p.Number = counter
		}
		for _, key := range []string{"backgroundImage", "backgroundPosition", "backgroundRepeat", "backgroundSize"} {
			if p.Style[key] != "" {
				p.Warning = locales.SlideBackgroundUnsupported
			}
		}
		p.Markdown, p.previewGaps = withoutSpans(source, p.Span, append(hidden, backgroundsForPage...))
		p.backgroundSpans, backgroundsForPage = backgroundsForPage, nil
		d.Pages = append(d.Pages, p)
		return nil
	}
	doc := parser.Parse(body)
	for i := 1; i < doc.Len(); i++ {
		b := doc.Block(i)
		start, end := front.End+b.Start, min(front.End+b.End, len(source))
		if b.Kind == parser.ThematicBreak && b.Parent == 0 {
			lineStart := strings.LastIndexByte(source[:start], '\n') + 1
			lineEnd := afterLine(source, start)
			if err := finish(lineStart); err != nil {
				return nil, err
			}
			d.separators = append(d.separators, Span{lineStart, lineEnd})
			p = Page{Span: Span{Start: lineEnd}}
			continue
		}
		switch b.Kind {
		case parser.HTMLBlock:
			raw := source[start:end]
			for {
				rest := strings.TrimLeft(raw, " \r\n\t")
				start += len(raw) - len(rest)
				if !strings.HasPrefix(rest, "<!--") {
					break
				}
				n := strings.Index(rest, "-->")
				if n < 0 {
					break
				}
				stop := start + n + 3
				p.Comments = append(p.Comments, readComment(source, Span{start, stop}))
				raw, start = source[stop:end], stop
			}
			if strings.TrimSpace(raw) != "" {
				p.Warning = locales.SlideHTMLUnsupported
			}
		case parser.Heading, parser.Paragraph, parser.TableCell:
			in := doc.Inlines(i)
			if b.Kind == parser.Heading && p.Title == "" {
				p.Title = strings.TrimSpace(plain(in))
			}
			for index, token := range in {
				span := Span{token.Start + front.End, token.End + front.End}
				if span.Start < p.Start || span.End > len(source) || span.Start >= span.End {
					continue
				}
				if token.Kind == parser.HTML && strings.HasPrefix(token.Text, "<!--") && strings.HasSuffix(token.Text, "-->") {
					p.Comments = append(p.Comments, readComment(source, span))
				}
				if token.Kind != parser.Image {
					continue
				}
				if bg, ok := readBackground(token.Dest, plain(in[index+1:max(index+1, token.Next)])); ok {
					if p.Background.URL != "" {
						p.Warning = locales.SlideFirstBackgroundOnly
					} else {
						p.Background = bg
					}
					backgroundsForPage = append(backgroundsForPage, span)
				}
			}
		}
	}
	if err := finish(len(source)); err != nil {
		return nil, err
	}
	if theme := d.global["theme"]; theme != "" {
		switch theme {
		case "default", "gaia", "uncover":
			d.Theme = theme
		default:
			d.Warning = locales.SlideDefaultThemePreview
		}
	}
	if size := d.global["size"]; size != "" {
		switch size {
		case "16:9", "4:3":
			d.Size = size
		default:
			d.Warning = locales.SlideDefaultSizePreview
		}
	}
	if d.global["style"] != "" {
		d.Warning = locales.SlideCSSInSource
	}
	return d, nil
}

func afterLine(s string, at int) int {
	if n := strings.IndexByte(s[at:], '\n'); n >= 0 {
		return at + n + 1
	}
	return len(s)
}

func frontMatter(s string) (Span, map[string]string, error) {
	first := afterLine(s, 0)
	if strings.TrimRight(strings.TrimPrefix(s[:first], "\uFEFF"), "\r\n \t") != "---" {
		return Span{}, nil, nil
	}
	for start := first; start < len(s); {
		end := afterLine(s, start)
		if strings.TrimRight(s[start:end], "\r\n \t") == "---" {
			fields, err := readYAML(s[first:start])
			if err != nil {
				return Span{}, nil, &FormatError{2, locales.SlideInvalidMarpYAML()}
			}
			return Span{0, end}, fields, nil
		}
		start = end
	}
	return Span{}, nil, nil
}

func readYAML(s string) (map[string]string, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(s), &doc); err != nil {
		return nil, err
	}
	out := make(map[string]string)
	if len(doc.Content) == 0 || doc.Content[0].Tag == "!!null" {
		return out, nil
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("expected a mapping")
	}
	nodes := doc.Content[0].Content
	for i := 0; i < len(nodes); i += 2 {
		k, v := nodes[i], nodes[i+1]
		if k.Kind != yaml.ScalarNode {
			continue
		}
		switch v.Kind {
		case yaml.ScalarNode:
			if v.Tag != "!!null" {
				out[k.Value] = v.Value
			}
		case yaml.SequenceNode:
			items := make([]string, 0, len(v.Content))
			for _, item := range v.Content {
				items = append(items, item.Value)
			}
			out[k.Value] = strings.Join(items, " ")
		}
	}
	return out, nil
}

func readComment(src string, span Span) Comment {
	content := strings.TrimSpace(src[span.Start+4 : span.End-3])
	values, _ := readYAML(content)
	for k := range values {
		if isGlobal(k) || isLocal(strings.TrimPrefix(k, "_")) {
			return Comment{span, content, values}
		}
	}
	return Comment{Span: span, Text: content}
}

func isGlobal(k string) bool {
	switch k {
	case "theme", "size", "headingDivider", "lang", "style", "math":
		return true
	}
	return false
}
func isLocal(k string) bool {
	switch k {
	case "paginate", "header", "footer", "class", "backgroundColor", "color", "backgroundImage", "backgroundPosition", "backgroundRepeat", "backgroundSize":
		return true
	}
	return false
}

func plain(in []parser.Inline) string {
	var out strings.Builder
	for _, t := range in {
		switch t.Kind {
		case parser.Text, parser.Code:
			out.WriteString(t.Text)
		case parser.SoftBreak, parser.LineBreak:
			out.WriteByte(' ')
		}
	}
	return out.String()
}
func readBackground(url, alt string) (Background, bool) {
	tokens := strings.Fields(alt)
	bg := Background{URL: url, Percent: 50, Fit: "cover"}
	found := false
	for _, t := range tokens {
		side, value, _ := strings.Cut(t, ":")
		switch side {
		case "bg":
			found = true
		case "cover", "contain", "auto":
			bg.Fit = side
		case "left", "right":
			bg.Side = side
			if n, err := strconv.ParseFloat(strings.TrimSuffix(value, "%"), 32); strings.HasSuffix(value, "%") && err == nil && n > 0 && n < 100 {
				bg.Percent = float32(n)
			}
		}
	}
	return bg, found
}

type previewGap struct{ at, retained, removed int }

// SourceOffset maps a byte offset from the rendered Markdown to the original
// document. The start of a block after a hidden range maps past that range.
func (p Page) SourceOffset(offset int) int {
	removed := 0
	for _, gap := range p.previewGaps {
		if offset < gap.at {
			break
		}
		if offset < gap.at+gap.retained {
			return min(p.End, p.Start+gap.at+removed)
		}
		removed += gap.removed
	}
	return min(p.End, p.Start+max(0, offset)+removed)
}

func withoutSpans(source string, within Span, spans []Span) (string, []previewGap) {
	sort.Slice(spans, func(i, j int) bool { return spans[i].Start < spans[j].Start })
	var out strings.Builder
	at := within.Start
	var gaps []previewGap
	for _, s := range spans {
		if s.Start >= at && s.End <= within.End {
			out.WriteString(source[at:s.Start])
			// Preserve line boundaries around multiline comments.
			retained := strings.Count(source[s.Start:s.End], "\n")
			gaps = append(gaps, previewGap{out.Len(), retained, s.End - s.Start - retained})
			out.WriteString(strings.Repeat("\n", retained))
			at = s.End
		}
	}
	out.WriteString(source[at:within.End])
	return out.String(), gaps
}

func (d *Deck) At(offset int) int {
	return max(0, sort.Search(len(d.Pages), func(i int) bool { return d.Pages[i].Start > offset })-1)
}

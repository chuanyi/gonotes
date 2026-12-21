package slides

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

func (d *Deck) ReplacePage(page int, markdown string) (string, error) {
	p := d.Pages[page]
	for _, suffix := range []string{"", "\n", "\n\n"} {
		src := d.Source[:p.Start] + markdown + suffix + d.Source[p.End:]
		next, err := Parse(src)
		if err != nil {
			return "", err
		}
		if d.samePageBoundaries(page, next) {
			return src, nil
		}
		if page == len(d.Pages)-1 || strings.HasSuffix(markdown+suffix, "\n\n") {
			break
		}
	}
	return "", fmt.Errorf("此编辑会改变分页，请在整份源码中修改")
}

func (d *Deck) samePageBoundaries(page int, next *Deck) bool {
	if len(next.Pages) != len(d.Pages) || next.Front != d.Front {
		return false
	}
	for i, sep := range d.separators {
		n := next.separators[i]
		if d.Source[sep.Start:sep.End] != next.Source[n.Start:n.End] ||
			(i < page && sep.Start != n.Start) ||
			(i >= page && sep.Start+len(next.Source)-len(d.Source) != n.Start) {
			return false
		}
	}
	return true
}

func (d *Deck) SetDirective(page int, key, value string) (string, error) {
	i := page
	if isGlobal(key) {
		i = len(d.Pages) - 1
		for j, p := range d.Pages {
			if slices.ContainsFunc(p.Comments, func(c Comment) bool {
				_, ok := c.Directives[key]
				return ok
			}) {
				i = j
			}
		}
		if !slices.ContainsFunc(d.Pages[i].Comments, func(c Comment) bool {
			_, ok := c.Directives[key]
			return ok
		}) && !strings.Contains(value, "-->") {
			if src, ok := d.setFrontGlobal(key, value); ok {
				return src, nil
			}
		}
	}
	line := "<!-- " + key + ": " + strconv.Quote(value) + " -->"
	if strings.Contains(value, "-->") {
		return "", fmt.Errorf("属性值不能包含 HTML 注释结束符")
	}
	p := d.Pages[i]
	for j := len(p.Comments) - 1; j >= 0; j-- {
		c := p.Comments[j]
		if _, ok := c.Directives[key]; !ok {
			continue
		}
		raw := d.Source[c.Start:c.End]
		if raw == "<!-- "+key+": "+strconv.Quote(c.Directives[key])+" -->" {
			return d.ReplacePage(i, d.Source[p.Start:c.Start]+line+d.Source[c.End:p.End])
		}
		break
	}
	src, err := d.ReplacePage(i, appendBlock(d.Source[p.Start:p.End], line))
	if err != nil {
		return "", err
	}
	next, err := Parse(src)
	if err != nil {
		return "", err
	}
	if !slices.ContainsFunc(next.Pages[i].Comments, func(c Comment) bool {
		return c.Start >= p.End && c.Directives[key] == value && next.Source[c.Start:c.End] == line
	}) {
		return "", fmt.Errorf("无法在本页插入 Marp 指令，请检查未闭合的代码块或注释")
	}
	return src, nil
}

func (d *Deck) setFrontGlobal(key, value string) (string, bool) {
	line := key + ": " + strconv.Quote(value)
	src := "---\nmarp: true\n" + line + "\n---\n\n" + d.Source
	if d.Front.End > 0 {
		first := afterLine(d.Source, 0)
		closing := strings.LastIndexByte(strings.TrimRight(d.Source[:d.Front.End], "\r\n"), '\n') + 1
		raw := d.Source[first:closing]
		var node yaml.Node
		if err := yaml.Unmarshal([]byte(raw), &node); err != nil {
			return "", false
		}
		start, end := closing, closing
		if len(node.Content) != 0 && node.Content[0].Kind == yaml.MappingNode {
			fields := node.Content[0].Content
			for k := len(fields) - 2; k >= 0; k -= 2 {
				name, existing := fields[k], fields[k+1]
				if name.Value != key {
					continue
				}
				if name.Column != 1 || existing.Kind != yaml.ScalarNode || existing.Line != name.Line ||
					strings.ContainsAny(existing.Value, "\r\n") || existing.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
					return "", false
				}
				start = first
				for n := 1; n < name.Line; n++ {
					start = afterLine(d.Source, start)
				}
				end = afterLine(d.Source, start)
				if existing.LineComment != "" {
					line += " " + existing.LineComment
				}
				break
			}
		}
		src = d.Source[:start] + line + "\n" + d.Source[end:]
	}
	next, err := Parse(src)
	return src, err == nil && len(next.Pages) == len(d.Pages) && next.global[key] == value
}

func (d *Deck) SetNote(page int, existing *Comment, value string) (string, error) {
	if strings.Contains(value, "-->") {
		return "", fmt.Errorf("备注不能包含 HTML 注释结束符")
	}
	p := d.Pages[page]
	value = strings.TrimSpace(value)
	block := "<!--\n" + value + "\n-->"
	if value != "" {
		if c := readComment(block, Span{0, len(block)}); c.Directives != nil {
			return "", fmt.Errorf("Marp 会把这段备注识别为页面指令")
		}
	}
	if existing == nil {
		if value == "" {
			return d.Source, nil
		}
		return d.ReplacePage(page, appendBlock(d.Source[p.Start:p.End], block))
	}
	if value == "" {
		block = ""
	}
	return d.ReplacePage(page, d.Source[p.Start:existing.Start]+block+d.Source[existing.End:p.End])
}

func appendBlock(src, block string) string {
	if src == "" || strings.HasSuffix(src, "\n\n") {
		return src + block + "\n"
	}
	if strings.HasSuffix(src, "\n") {
		return src + "\n" + block + "\n"
	}
	return src + "\n\n" + block + "\n"
}

// Arrange edits page order. An index of -1 inserts a new page. Repeating
// an index copies its source. The caller can confirm changes in inherited
// appearance before committing the result.
func (d *Deck) Arrange(order []int) (source string, restyled bool, err error) {
	if len(order) == 0 {
		return "", false, fmt.Errorf("至少保留一页幻灯片")
	}
	if len(order) == len(d.Pages) && slices.IsSorted(order) {
		unchanged := true
		for i, j := range order {
			unchanged = unchanged && i == j
		}
		if unchanged {
			return d.Source, false, nil
		}
	}
	var out strings.Builder
	out.WriteString(d.Source[:d.Front.End])
	for i, id := range order {
		if i > 0 {
			separator := "---\n"
			if i-1 < len(d.separators) {
				s := d.separators[i-1]
				separator = d.Source[s.Start:s.End]
			}
			if !strings.HasSuffix(separator, "\n") {
				separator += "\n"
			}
			out.WriteString(separator)
		}
		body := "\n# 新建幻灯片\n"
		if id >= 0 {
			p := d.Pages[id]
			body = d.Source[p.Start:p.End]
		}
		if i < len(order)-1 {
			switch {
			case strings.HasSuffix(body, "\n\n"):
			case strings.HasSuffix(body, "\n"), body == "":
				body += "\n"
			default:
				body += "\n\n"
			}
		}
		out.WriteString(body)
	}
	src := out.String()
	next, err := Parse(src)
	if err != nil {
		return "", false, err
	}
	if len(next.Pages) != len(order) || next.Front != d.Front {
		return "", false, fmt.Errorf("操作会改变 Markdown 页界，请在源码中调整")
	}
	for i, id := range order {
		if id < 0 {
			continue
		}
		old := d.Pages[id]
		p := next.Pages[i]
		if strings.TrimSpace(d.Source[old.Start:old.End]) != strings.TrimSpace(src[p.Start:p.End]) {
			return "", false, fmt.Errorf("操作会改变 Markdown 页界，请在源码中调整")
		}
		restyled = restyled || !maps.Equal(p.Style, old.Style)
	}
	return src, restyled || next.Theme != d.Theme || next.Size != d.Size || !maps.Equal(next.global, d.global), nil
}

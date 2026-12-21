package slides

import (
	"fmt"
	"slices"
	"strings"
)

type Layout int

const (
	LayoutBody Layout = iota
	LayoutCover
	LayoutImageLeft
	LayoutImageRight
	LayoutImageBackground
)

func (p Page) Layout(theme string) Layout {
	if p.Background.URL != "" {
		switch p.Background.Side {
		case "left":
			return LayoutImageLeft
		case "right":
			return LayoutImageRight
		default:
			return LayoutImageBackground
		}
	}
	if theme == "gaia" && slices.Contains(strings.Fields(p.Style["class"]), "lead") {
		return LayoutCover
	}
	return LayoutBody
}

func (l Layout) UsesImage() bool {
	return l == LayoutImageLeft || l == LayoutImageRight || l == LayoutImageBackground
}

// SetLayout applies a single-image Marp preset and the Gaia lead class.
// It leaves ordinary images, notes and unrelated directives in the source.
func (d *Deck) SetLayout(page int, layout Layout, reference string) (string, error) {
	p := d.Pages[page]
	if layout == LayoutCover && d.Theme != "gaia" {
		return "", fmt.Errorf("封面版式需要 Gaia 主题")
	}
	if len(p.backgroundSpans) > 1 {
		return "", fmt.Errorf("此页有多张背景图，可在源码中调整")
	}
	body := d.Source[p.Start:p.End]
	if layout.UsesImage() {
		if reference == "" {
			reference = p.Background.URL
		}
		if reference == "" || strings.ContainsAny(reference, "\r\n") {
			return "", fmt.Errorf("请选择背景图片")
		}
		option := "bg"
		switch layout {
		case LayoutImageLeft:
			option += " left:45%"
		case LayoutImageRight:
			option += " right:45%"
		}
		ref := strings.NewReplacer("<", "%3C", ">", "%3E", "\\", "/").Replace(reference)
		image := "![" + option + "](<" + ref + ">)"
		if len(p.backgroundSpans) == 1 {
			span := p.backgroundSpans[0]
			body = d.Source[p.Start:span.Start] + image + d.Source[span.End:p.End]
		} else {
			// Put the image in its own block before the current content.
			// This also works for a slide ending in an open code fence.
			body = image + "\n\n" + body
		}
	} else if len(p.backgroundSpans) == 1 {
		span := p.backgroundSpans[0]
		start := max(p.Start, strings.LastIndexByte(d.Source[:span.Start], '\n')+1)
		end := min(p.End, afterLine(d.Source, span.End))
		if strings.TrimSpace(d.Source[start:span.Start]) == "" &&
			strings.TrimSpace(d.Source[span.End:end]) == "" {
			span = Span{start, end}
		}
		body = d.Source[p.Start:span.Start] + d.Source[span.End:p.End]
	}
	source, err := d.ReplacePage(page, body)
	if err != nil {
		return "", err
	}
	next, err := Parse(source)
	if err != nil {
		return "", err
	}
	if layout.UsesImage() && next.Pages[page].Layout(next.Theme) != layout {
		return "", fmt.Errorf("无法插入背景图，请检查本页源码")
	}
	classes := strings.Fields(p.Style["class"])
	hasLead := slices.Contains(classes, "lead")
	if layout == LayoutCover && !hasLead {
		classes = append(classes, "lead")
	} else if layout != LayoutCover && hasLead {
		classes = slices.DeleteFunc(classes, func(class string) bool { return class == "lead" })
	} else {
		return source, nil
	}
	return next.SetDirective(page, "_class", strings.Join(classes, " "))
}

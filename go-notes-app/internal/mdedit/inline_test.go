package mdedit

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInlinePreviewStylesAndSourceMapping(t *testing.T) {
	var previews InlinePreviews
	previews.Prepare(ui.LightTheme(), 16, 1.75, 0)
	const src = "💡***加粗斜体*** ~~删除~~ `code` [链接](https://example.org) <u>下划线</u> ==高亮== \\* &amp;"
	line := previews.Line(src)
	if got, want := line.display.text, "💡加粗斜体 删除 code 链接 下划线 高亮 * &"; got != want {
		t.Fatalf("display = %q, want %q", got, want)
	}
	checks := map[string]func(ui.Span) bool{
		"加粗斜体": func(s ui.Span) bool { return s.Weight == 700 && s.Italic },
		"删除":   func(s ui.Span) bool { return s.Strikethrough },
		"code": func(s ui.Span) bool { return s.Font == "monospace" },
		"链接":   func(s ui.Span) bool { return s.Color == ui.LightTheme().Accent },
		"下划线":  func(s ui.Span) bool { return s.Underline },
		"高亮":   func(s ui.Span) bool { return s.Background.A > 0 },
	}
	for _, span := range line.spans {
		if check := checks[span.Text]; check != nil {
			if !check(span) {
				t.Errorf("style of %q: %+v", span.Text, span)
			}
			delete(checks, span.Text)
		}
	}
	if len(checks) != 0 {
		t.Errorf("missing styled runs: %v", checks)
	}

	const width = 160
	layout := ui.ShapeRichTextWith(line.spans, line.font, ui.TextShape{Width: width})
	if len(layout.Lines()) < 2 {
		t.Fatal("expected the single source line to wrap")
	}
	point := layout.Caret(ui.UTF16Len("💡加粗斜体 删除 code 链"))
	at, link := line.At(point.X, point.Y+point.H/2, width)
	if src[at:] != "接](https://example.org) <u>下划线</u> ==高亮== \\* &amp;" || link != "https://example.org" {
		t.Fatalf("hit at %d: %q, link %q", at, src[at:], link)
	}
}

package slides

import (
	"strings"
	"testing"
)

func TestMarpBoundariesAndDirectives(t *testing.T) {
	const source = "---\nmarp: true\nsize: '4:3'\nunknown: keep\npaginate: true\n---\n\n" +
		"<!-- backgroundColor: navy -->\n<!-- _paginate: skip -->\n# 首页\n\n正文 <!-- 演讲备注 -->\n\n" +
		"标题\n---\n\n> ---\n\n正文\n\n" + "~~~markdown\n---\n~~~\n\n***\n\n" +
		"<!--\ntheme: gaia\n_class: [lead, invert]\n-->\n# 二页\n\n![bg right:45%](架构.png)\n\n" + "___\n\n# 三页\n<!-- _paginate: hold -->\n"
	d, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Pages) != 3 || d.Theme != "gaia" || d.Size != "4:3" {
		t.Fatalf("%+v", d)
	}
	first, second, third := d.Pages[0], d.Pages[1], d.Pages[2]
	if first.Title != "首页" || first.Number != 0 || second.Number != 1 || third.Number != 1 {
		t.Fatalf("titles or numbers: %q %d %d %d", first.Title, first.Number, second.Number, third.Number)
	}
	if third.Style["backgroundColor"] != "navy" || third.Style["class"] != "" || second.Style["class"] != "lead invert" {
		t.Fatalf("style resolution: %+v", d.Pages)
	}
	if second.Background.URL != "架构.png" || second.Background.Side != "right" || second.Background.Percent != 45 ||
		strings.Contains(second.Markdown, "![bg") || strings.Contains(first.Markdown, "演讲备注") {
		t.Fatalf("background or comment not extracted: %+v, %+v", second, first)
	}
	if len(first.Comments) != 3 || first.Comments[2].Text != "演讲备注" {
		t.Fatalf("notes: %+v", first.Comments)
	}
	src, err := d.ReplacePage(1, strings.ReplaceAll(source[second.Start:second.End], "# 二页", "# 中文二页"))
	if err != nil || src != strings.ReplaceAll(source, "# 二页", "# 中文二页") {
		t.Fatalf("nonlocal edit: %v %q", err, src)
	}
	if _, err = d.ReplacePage(1, "# 新页\n\n---\n\n另起一页\n"); err == nil {
		t.Fatal("accepted page break as a local edit")
	}
	upd, err := d.SetDirective(1, "_color", "#ffffff")
	if err != nil {
		t.Fatal(err)
	}
	changed, err := Parse(upd)
	if err != nil || changed.Pages[1].Style["color"] != "#ffffff" || changed.Pages[2].Style["color"] != "" {
		t.Fatalf("updated spot directive: %v %q", err, upd)
	}
}

func TestArrangeSlidesPreservesSourceAndReportsInheritedChanges(t *testing.T) {
	const input = "---\nmarp: true\nextra: something\n---\n\n# One\n<!-- color: red -->\n\n***\n\n# Two\n<!-- Speaker's note -->\n\n___\n\n# Three"
	d, err := Parse(input)
	if err != nil {
		t.Fatal(err)
	}
	src, styles, err := d.Arrange([]int{1, 0, 2, 1, -1})
	if err != nil || !styles {
		t.Fatalf("expected inherited color to change: %v %v", styles, err)
	}
	parsed, err := Parse(src)
	if err != nil || len(parsed.Pages) != 5 || parsed.Pages[0].Title != "Two" || parsed.Pages[1].Title != "One" ||
		parsed.Pages[2].Title != "Three" || parsed.Pages[3].Title != "Two" ||
		!strings.Contains(src, "***") || !strings.Contains(src, "___") || !strings.Contains(src, "extra: something") ||
		strings.Count(src, "<!-- Speaker's note -->") != 2 {
		t.Fatalf("rewritten source: %v %q", err, src)
	}
}

func TestHeadingDividerSourceFallback(t *testing.T) {
	for _, src := range []string{
		"---\nmarp: true\nheadingDivider: [1, 2]\n---\n\n# One",
		"# One\n\n<!-- headingDivider: 2 -->\n\n## Two",
	} {
		if _, err := Parse(src); err == nil {
			t.Fatalf("accepted unsupported page boundaries: %q", src)
		}
	}
}

func TestEmptyPagesAndNoteEditing(t *testing.T) {
	source := "# One\n\n---\n---\n\n# Three\n\n<!-- 演讲笔记 -->\n"
	d, err := Parse(source)
	if err != nil || len(d.Pages) != 3 {
		t.Fatalf("consecutive rules: %v %+v", err, d)
	}
	note := d.Pages[2].Comments[0]
	s, err := d.SetNote(2, &note, "中英文 mixed")
	if err != nil || s != strings.Replace(source, "<!-- 演讲笔记 -->", "<!--\n中英文 mixed\n-->", 1) {
		t.Fatalf("note edit: %v %q", err, s)
	}
	if _, err = d.SetNote(2, &note, "color: red"); err == nil {
		t.Fatal("would have written a directive as a note")
	}
}

func TestThemeEditStaysInFrontMatter(t *testing.T) {
	const source = "---\nmarp: true\ntheme: default # keep this comment\nunknown: [a, b]\n---\n\n# One\n\n---\n\n# Two\n"
	d, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	src, err := d.SetDirective(1, "theme", "gaia")
	if err != nil || src != strings.Replace(source, "theme: default", "theme: \"gaia\"", 1) {
		t.Fatalf("theme edit was not localized: %v, %s", err, src)
	}
	d, err = Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	_, changed, err := d.Arrange([]int{0})
	if err != nil || changed {
		t.Fatalf("deleting a page changed a deck-level directive: %t %v", changed, err)
	}
}

func TestThemeEditRespectsLaterMarpDirective(t *testing.T) {
	const source = "---\nmarp: true\ntheme: default\n---\n\n# One\n\n---\n\n# Two\n\n<!-- theme: uncover -->\n"
	d, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	src, err := d.SetDirective(0, "theme", "gaia")
	if err != nil || !strings.HasPrefix(src, source) {
		t.Fatalf("manual directive lost: %v, %s", err, src)
	}
	d, err = Parse(src)
	if err != nil || d.Theme != "gaia" {
		t.Fatalf("theme override failed: %v, %+v", err, d)
	}
}

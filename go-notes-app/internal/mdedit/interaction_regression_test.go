package mdedit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func TestImportedTableColumnCommands(t *testing.T) {
	for _, prefix := range []string{"", "> ", "  > "} {
		src := prefix + "AA | BB\n" + prefix + "--- | ---\n" + prefix + "CC \\| cc | DD\n"
		for _, c := range []struct {
			cmd           string
			columns       int
			first, second string
		}{
			{"colLeft", 3, "", "AA"},
			{"colRight", 3, "AA", ""},
			{"deleteCol", 1, "BB", ""},
			{"alignLeft", 2, "AA", "BB"},
			{"colMoveRight", 2, "BB", "AA"},
		} {
			t.Run(prefix+c.cmd, func(t *testing.T) {
				h := newHarness(t, src)
				h.caretAt(len(prefix) + 1)
				h.e.TableCommand(c.cmd)
				h.frame()
				d := parser.Parse(h.e.Source())
				tableID := 0
				for i := 1; i < d.Len(); i++ {
					if d.Block(i).Kind == parser.Table {
						tableID = i
						break
					}
				}
				if tableID == 0 || len(d.Block(tableID).Align) != c.columns {
					t.Fatalf("table dimensions were damaged: %q", h.e.Source())
				}
				if c.cmd == "alignLeft" && d.Block(tableID).Align[0] != parser.AlignLeft {
					t.Fatalf("alignment unchanged: %q", h.e.Source())
				}
				for row := range d.Children(tableID) {
					var values []string
					for cell := range d.Children(row) {
						b := d.Block(cell)
						values = append(values, h.e.Source()[b.Start:b.End])
					}
					if values[0] != c.first || len(values) > 1 && values[1] != c.second {
						t.Fatalf("header is %q, want %q and %q", values, c.first, c.second)
					}
					break
				}
				if c.cmd != "deleteCol" && !strings.Contains(h.e.Source(), "CC \\| cc") {
					t.Fatalf("escaped cell was damaged: %q", h.e.Source())
				}
				if !h.e.Undo() {
					t.Fatal("no undo")
				}
				h.want(src)
			})
		}
	}
}

func TestEnterSelectionIsOneEdit(t *testing.T) {
	for _, c := range []struct {
		src, selected, replaced string
		mods                    ui.Modifiers
	}{
		{"甲乙丙", "乙", "甲\n\n丙", 0},
		{"甲乙丙", "乙", "甲\n丙", ui.Shift},
		{"- 甲乙丙", "乙", "- 甲\n- 丙", 0},
		{"甲乙\n\n丙丁", "乙\n\n丙", "甲\n\n丁", 0},
	} {
		h := newHarness(t, c.src)
		changes := 0
		h.e.opts.OnChange = func() { changes++ }
		lo := strings.Index(c.src, c.selected)
		start, end := lo, lo+len(c.selected)
		h.e.anchor, h.e.caret = end, start
		h.frame()
		h.key(c.mods, ui.KeyEnter)
		h.want(c.replaced)
		if changes != 1 {
			t.Fatalf("one Enter reported %d changes", changes)
		}
		if !h.e.Undo() || h.e.CanUndo() {
			t.Fatal("Enter must make one undo step")
		}
		h.want(c.src)
		if h.e.anchor != end || h.e.caret != start {
			t.Fatal("Undo did not restore the reverse selection")
		}
		if !h.e.Redo() {
			t.Fatal("no redo")
		}
		h.want(c.replaced)
	}
}

func TestCopyPartialFormattedSelection(t *testing.T) {
	for _, tc := range []struct{ src, selected, html string }{
		{"这是 **粗体** 文本", "粗体", "<strong>粗体</strong>"},
		{"**粗体和 *斜体***", "斜体", "<strong><em>斜体</em></strong>"},
		{"**甲乙** 之后 *丙丁*", "乙** 之后 *丙", "<strong>乙</strong> 之后 <em>丙</em>"},
		{"[访问网页](https://example.com)", "访问", "<a href=\"https://example.com\">访问</a>"},
		{"文字 ~~甲乙~~ 更多", "甲", "<del>甲</del>"},
		{"文字 `abc` 更多", "bc", "<code>bc</code>"},
	} {
		h := newHarness(t, tc.src)
		at := strings.Index(tc.src, tc.selected)
		h.e.Select(at, at+len(tc.selected))
		h.key(ui.Cmd, ui.KeyC)
		plain, _ := h.clip.Read(transfer.Text)
		html, _ := h.clip.Read(transfer.HTML)
		if string(plain) != tc.selected || !strings.Contains(string(html), tc.html) {
			t.Fatalf("clipboard plain=%q html=%q, want %q and %q", plain, html, tc.selected, tc.html)
		}
	}
	h := newHarness(t, "**粗体**")
	h.e.Select(2, len("**粗体"))
	h.key(ui.Cmd|ui.Shift, ui.KeyC)
	if plain, _ := h.clip.Read(transfer.Text); string(plain) != "**粗体**" {
		t.Fatalf("Markdown copy returned %q", plain)
	}
}

func TestFormatCodeWithLiteralBackticks(t *testing.T) {
	for _, raw := range []string{"a`b", "`a", "a`", " a`b ", "``a``"} {
		src := "x " + raw + " y"
		h := newHarness(t, src)
		h.e.Select(2, 2+len(raw))
		h.e.wrapInline("`", "`")
		html := h.e.doc.HTML()
		if !strings.Contains(html, "<code>"+raw+"</code>") {
			t.Fatalf("format %q -> %q", raw, html)
		}
		h.e.ToggleCode()
		h.want(src)
	}
}

func TestEditLinkWithComplexDestination(t *testing.T) {
	for _, tc := range []struct{ src, dest string }{
		{"[图片](<./a b.png> \"title\")", "./a b.png"},
		{"[a \\] b](./p(a)/b 'title')", "./p(a)/b"},
		{"[![icon](icon.png)](./actual)", "./actual"},
		{"[x][label]\n\n[label]: ./path", "label"},
	} {
		h := newHarness(t, tc.src)
		h.caretAt(2)
		h.key(ui.Cmd, ui.KeyK)
		if got := h.e.SelectedText(); got != tc.dest {
			t.Fatalf("%q selected %q, want %q", tc.src, got, tc.dest)
		}
		h.want(tc.src)
	}
}

func TestImageDropReportsPartialFailureAndEscapesPath(t *testing.T) {
	h := newHarness(t, "")
	f := filepath.Join(t.TempDir(), "test [picture]%#.png")
	if err := os.WriteFile(f, []byte("image"), 0600); err != nil {
		t.Fatal(err)
	}
	h.e.opts.SaveImage = func(b []byte, ext string) (string, error) {
		if string(b) != "image" {
			return "", errors.New("bad image")
		}
		return "assets/test [picture]%#.png", nil
	}
	var notice string
	h.e.opts.OnNotice = func(s string) { notice = s }
	h.e.dropFiles([]string{filepath.Join(filepath.Dir(f), "missing.png"), f})
	h.want(`![test \[picture\]%#](<assets/test [picture]%25%23.png>)`)
	if notice != "1 张图片未能插入" {
		t.Fatalf("notice = %q", notice)
	}
}

func TestPasteEscapedPipesAndCRLFInTable(t *testing.T) {
	h := newHarness(t, "| a | b |\n| --- | --- |\n| x | y |")
	from := strings.Index(h.e.Source(), "x")
	h.e.Select(from, from+1)
	h.clip = textData("甲\\|乙|丙\r\n丁")
	h.key(ui.Cmd|ui.Shift, ui.KeyV)
	h.want("| a | b |\n| --- | --- |\n| 甲\\|乙\\|丙 丁 | y |")
}

func TestTableToolbarMovesRowAsOneEdit(t *testing.T) {
	const original = "> AA | BB\n> --- | ---\n> 1 | short\n> 20 | long text\n"
	h := newHarness(t, original)
	h.caretAt(strings.Index(original, "short") + 1)
	if err := h.tt.Click("表格操作"); err != nil {
		t.Fatal(err)
	}
	h.frame()
	if err := h.tt.ChooseMenuItem("下移行"); err != nil {
		t.Fatal(err)
	}
	h.frame()
	h.want("> AA | BB\n> --- | ---\n> 20 | long text\n> 1 | short\n")
	if !h.e.Undo() {
		t.Fatal("row movement was not undoable")
	}
	h.want(original)
}

func TestFootnoteJumpAndReturn(t *testing.T) {
	const src = "文字[^note]\n\n后文\n\n[^note]: 脚注内容\n"
	h := newHarness(t, src)
	from := strings.Index(src, "[^note]")
	h.caretAt(from + 2)
	label := h.e.footnoteAt(h.e.Caret())
	if label != "note" {
		t.Fatalf("footnote at caret = %q", label)
	}
	h.e.followFootnote(label, h.e.Caret())
	h.frame()
	to := strings.Index(src, "脚注")
	if h.e.Caret() < to || h.e.Caret() > len(src) {
		t.Fatalf("expected caret in definition, got %d (target = %d)", h.e.Caret(), to)
	}
	x, y, ok := h.e.WindowPoint(h.e.Caret())
	if !ok {
		t.Fatal("definition is outside the viewport")
	}
	h.tt.RightClickAt(x, y)
	if err := h.tt.ChooseMenuItem("返回脚注引用"); err != nil {
		t.Fatal(err)
	}
	h.frame()
	if h.e.Caret() < from || h.e.Caret() > from+len("[^note]") {
		t.Fatalf("returned to %d, expected the reference at %d", h.e.Caret(), from)
	}
	h.want(src)
}

func TestIndentSelectedSiblingListItems(t *testing.T) {
	const original = "- 主项\n- 第二\n- 第三\n"
	h := newHarness(t, original)
	h.e.Select(strings.Index(original, "第二"), strings.Index(original, "第三")+len("第三"))
	h.key(0, ui.KeyTab)
	h.want("- 主项\n  - 第二\n  - 第三\n")
	h.key(ui.Shift, ui.KeyTab)
	h.want(original)
}

func TestClearInlineStylesKeepsLinkAndPartialFormatting(t *testing.T) {
	const original = "**完整** *局部选中* [链接](./file.md) <u>下划线</u> ==高亮=="
	h := newHarness(t, original)
	h.e.Select(2, strings.Index(original, "选中"))
	h.key(ui.Cmd, ui.KeyBackslash)
	h.want("完整 *局部选中* [链接](./file.md) <u>下划线</u> ==高亮==")
	h.e.Select(0, len(h.e.Source()))
	h.key(ui.Cmd, ui.KeyBackslash)
	h.want("完整 局部选中 [链接](./file.md) 下划线 高亮")
	if !h.e.Undo() {
		t.Fatal("clear styles was not undoable")
	}
	h.want("完整 *局部选中* [链接](./file.md) <u>下划线</u> ==高亮==")
}

func TestImportedSparseTableKeepsCellOrderAndSurplusText(t *testing.T) {
	const source = "AA | BB | CC\n--- | --- | ---\nfirst |\none | two | three | extra\n"
	h := newHarness(t, source)
	h.caretAt(strings.Index(source, "BB"))
	h.e.TableCommand("colLeft")
	h.frame()
	html := h.e.doc.HTML()
	if !strings.Contains(html, "<td>first</td>\n<td></td>\n<td></td>\n<td></td>") ||
		!strings.Contains(html, "<td>one</td>\n<td></td>\n<td>two</td>\n<td>three</td>") ||
		!strings.Contains(h.e.Source(), "extra") || strings.Contains(html, "<td>extra</td>") {
		t.Fatalf("column insertion changed old cell values: %s\n%s", h.e.Source(), html)
	}
	h.e.Undo()
	h.want(source)
}

func TestFinishMathBlockKeepsSource(t *testing.T) {
	const src = "$$\nx^2\n$$\n\n下一段"
	h := newHarness(t, src)
	h.caretAt(strings.Index(src, "x^2"))
	h.key(ui.Cmd, ui.KeyEnter)
	if h.e.Caret() < strings.Index(src, "下一段") {
		t.Fatalf("caret remained in the formula: %d", h.e.Caret())
	}
	h.want(src)
}

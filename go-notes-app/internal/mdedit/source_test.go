package mdedit

import (
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func TestSourceModeRoundTrip(t *testing.T) {
	src := "---\ntitle: 元数据\n---\n\n# 标题  \n\n<!-- 原样 -->\n\n" +
		"| a\\|b | x |\n| --- | -- |\n\n~~~go\n\tprintln(\"🙂\")\n~~~\n\n" +
		"![图片](photo.png)\n\n$$\nx^2\n$$\n\n"
	h := newHarness(t, src)
	ed := h.e
	wantHeadings := ed.Headings()
	changes := 0
	ed.opts.OnChange = func() { changes++ }

	ed.ToggleSourceMode()
	h.frame()
	var visible []string
	for _, l := range ed.leaves {
		if l.kind != kSource || l.view == nil || l.view.hasBitmapObjects() || l.view.diagram != nil {
			t.Fatalf("source leaf was rendered as Markdown: %+v", l)
		}
		visible = append(visible, l.view.disp.text)
	}
	if got := strings.Join(visible, "\n"); got != strings.ReplaceAll(src, "\t", "    ") {
		t.Fatalf("displayed source = %q", got)
	}
	if got := ed.Headings(); !reflect.DeepEqual(got, wantHeadings) {
		t.Fatalf("source headings = %+v, rich headings = %+v", got, wantHeadings)
	}
	marker := strings.Index(src, "# 标题")
	ed.anchor, ed.caret = marker+len("# 标题"), marker
	ed.ToggleSourceMode()
	h.frame()
	ed.ToggleSourceMode()
	h.frame()
	if ed.anchor != marker+len("# 标题") || ed.caret != marker {
		t.Fatalf("reverse source selection lost: %d, %d", ed.anchor, ed.caret)
	}
	if changes != 0 || ed.CanUndo() {
		t.Fatalf("switch changed edit state: notifications=%d, undo=%v", changes, ed.CanUndo())
	}
	h.want(src)
	h.shot("source-mode")
}

func TestSourceModeLiteralEditingAndSharedHistory(t *testing.T) {
	h := newHarness(t, "# 标题")
	h.caretAt(len(h.e.src))
	h.typ("🙂")
	h.e.ToggleSourceMode()
	h.frame()
	h.key(0, ui.KeyEnter)
	h.typ("- [")
	h.key(0, ui.KeyTab)
	h.want("# 标题🙂\n- [\t")
	h.key(ui.Shift, ui.KeyTab)
	h.want("# 标题🙂\n- [\t") // Shift-Tab removes indentation at the line start only.
	h.clip = transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.HTML, []byte("<strong>忽略</strong>")),
		transfer.Bytes(transfer.Text, []byte("原文\r\n# 下一行  ")),
	))
	h.key(ui.Cmd, ui.KeyV)
	h.want("# 标题🙂\n- [\t原文\n# 下一行  ")
	h.e.ToggleSourceMode()
	h.frame()
	for i := 0; i < 5; i++ {
		if !h.e.Undo() {
			t.Fatalf("missing undo at %d", i)
		}
	}
	h.want("# 标题")
	h.e.ToggleSourceMode()
	h.frame()
	for i := 0; i < 5; i++ {
		if !h.e.Redo() {
			t.Fatalf("missing redo at %d", i)
		}
	}
	h.want("# 标题🙂\n- [\t原文\n# 下一行  ")

	ed := h.e
	ed.Select(0, strings.Index(ed.src, "\n# 下一行")+1)
	ed.sourceTab(false)
	h.want("\t# 标题🙂\n\t- [\t原文\n# 下一行  ")
	ed.sourceTab(true)
	h.want("# 标题🙂\n- [\t原文\n# 下一行  ")
}

func TestSourceModeCompositionAndGraphemes(t *testing.T) {
	family := "👩‍👩‍👦"
	h := newHarness(t, "# 标题"+family)
	ed := h.e
	ed.ToggleSourceMode()
	h.caretAt(len(ed.src))
	h.key(0, ui.KeyBackspace)
	h.want("# 标题")

	ed.SetMarkedText(nil, "中文", ui.TextInputRange{Start: 2, End: 2})
	h.frame()
	if z := ed.leaves[0].view.disp.text; z != "# 标题中文" {
		t.Fatalf("composition display = %q", z)
	}
	rangeAtCaret, ok := ed.MarkedRange()
	if !ok || rangeAtCaret.Start != ui.UTF16Len("# 标题") {
		t.Fatalf("marked range = %+v, %v", rangeAtCaret, ok)
	}
	ed.ToggleSourceMode()
	if !ed.SourceMode() {
		t.Fatal("changed mode during composition")
	}
	h.want("# 标题")
	ed.ReplaceText(nil, "中文")
	h.frame()
	h.want("# 标题中文")
	if ed.SourceMode() || !ed.Undo() {
		t.Fatal("commit did not switch modes or was not undoable")
	}
	h.want("# 标题")
}

func TestSourceModeEmptyDocumentAndHistory(t *testing.T) {
	h := newHarness(t, "")
	opts := h.e.Options()
	opts.TitlePlaceholder = "标题"
	h.e.SetOptions(opts)
	h.e.SetSource("")
	h.e.ToggleSourceMode()
	h.frame()
	if h.e.phantom != nil || len(h.e.leaves) != 1 {
		t.Fatal("empty source must have one real line")
	}
	h.typ("字")
	h.key(0, ui.KeyEnter)
	h.want("字\n")
	start, ok1 := h.e.caretRect(0)
	end, ok2 := h.e.caretRect(len(h.e.src))
	if !ok1 || !ok2 || end.Y <= start.Y {
		t.Fatalf("terminal newline has no editable row: first=%+v, last=%+v", start, end)
	}
	h.e.ToggleSourceMode()
	h.e.Undo()
	h.e.Undo()
	h.want("")
	if h.e.phantom == nil || !h.e.phantom.title {
		t.Fatal("undoing source edits in rich mode did not restore the title placeholder")
	}
}

func TestSourceModeLongDocumentLayoutAndFenceState(t *testing.T) {
	body := strings.Repeat("0123456789 中文中的长文档滚动\n", 14500) // >480 KB
	src := "~~~go\n" + strings.Repeat("var x = 1\n", sourceBlockLines) + "~~~\n" + body
	ed := New(src, Options{FontSize: 16})
	ed.ToggleSourceMode()
	tt := ui.NewTester(func(c *ui.Context) { ed.View(c) }, 1000, 700)
	tt.Frame()
	tt.Frame()
	if !ed.virtualLayout() || len(ed.leaves) < 500 || shapedLeaves(ed) > 12 {
		t.Fatalf("large source: %d blocks, %d shaped", len(ed.leaves), shapedLeaves(ed))
	}
	if ed.leaves[1].lexStart == 0 || ed.leaves[2].lexStart != 0 {
		t.Fatal("fence state did not propagate across blocks")
	}
	old := ed.leaves[0].view
	off := ed.leaves[1].start
	ed.Select(off, off)
	ed.backspace(false)
	if got := ed.Source(); got != src[:off-1]+src[off:] {
		t.Fatal("backspace across block boundary removed the wrong byte")
	}
	ed.Undo()
	ed.Replace(0, 1, " ")
	tt.Frame()
	if ed.leaves[1].lexStart != 0 {
		t.Fatal("changed fence did not invalidate later lexical state")
	}
	ed.Undo()
	if got := ed.leaves[1].lexStart; got == 0 {
		t.Fatal("undo did not restore downstream lexical state")
	}

	mid := ed.leaves[len(ed.leaves)/2].start
	ed.ScrollToOffset(mid)
	tt.Frame()
	tt.Frame()
	if ed.scroll.Y < 500 || ed.leafAt(mid).view == nil || shapedLeaves(ed) > 12 {
		t.Fatalf("jump did not stay virtual: scroll=%.0f, shaped=%d", ed.scroll.Y, shapedLeaves(ed))
	}
	if ed.leaves[0].view != nil || old == nil {
		t.Fatal("off-screen source layout remained retained")
	}
	for range 4 {
		ed.ToggleSourceMode()
		tt.Frame()
		ed.ToggleSourceMode()
		tt.Frame()
		pos := ed.hitTest(ed.colX, ed.scroll.Y)
		if pos < mid-1000 || pos > mid+1000 || shapedLeaves(ed) > 12 {
			t.Fatalf("unstable source viewport after toggling: offset=%d target=%d shaped=%d", pos, mid, shapedLeaves(ed))
		}
	}
}

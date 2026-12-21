package mdedit

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRichViewSkipsSourceSeparators(t *testing.T) {
	for _, src := range []string{
		"hello\n\nworld", "hello\n \n world", "hello\n\t\n\nworld",
		"hello\r\n \r\nworld", "\nhello\n", "> hello\n>\n> world",
		">\n> hello\n>\n\nworld", "- hello\n\n- world", "12. hello\n\n    world",
		"hello\n\n[ref]: /test\n\nworld", "```text\nhello\n\nworld\n```",
	} {
		t.Run(src, func(t *testing.T) {
			h := newHarness(t, src)
			for _, l := range h.e.leaves {
				if l.kind == kBlank {
					t.Fatalf("visible separator at source byte %d", l.start)
				}
			}
			h.want(src)
		})
	}
}

func TestEnterAtPhysicalLineEndUpgradesExistingBreak(t *testing.T) {
	for _, tt := range []struct {
		src, want  string
		off, caret int
	}{
		{"hello\nworld", "hello\n\nworld", 5, 7},
		{"hello\nworld\nagain", "hello\nworld\n\nagain", 11, 13},
		{"hello  \nworld", "hello  \n\nworld", 7, 9},
		{"hello\r\nworld", "hello\r\n\r\nworld", 5, 9},
		{"> hello\n> world", "> hello\n>\n> world", 7, 12},
	} {
		t.Run(tt.src, func(t *testing.T) {
			h := newHarness(t, tt.src)
			contractClick(t, h, tt.off)
			before := h.e.ViewPosition()
			h.key(0, ui.KeyEnter)
			h.want(tt.want)
			if h.e.phantom != nil || h.e.Caret() != tt.caret {
				t.Fatalf("caret landed at %d, want next visible text at %d", h.e.Caret(), tt.caret)
			}
			contractUndoRedo(t, h, tt.src, before)
		})
	}
}

func TestCodeEnterThenBackspaceKeepsEarlierLines(t *testing.T) {
	for _, indent := range []string{"\t", "\t\t", "    ", ""} {
		t.Run(strings.ReplaceAll(indent, "\t", "tab"), func(t *testing.T) {
			before := "# title\n\nhello\n\n```go\nimport \"fmt\"\n\nfunc main() {\n" + indent + "fmt.Println(\"Hello world!\")"
			after := "\n}\n```\n\nhello"
			src := before + after
			h := newHarness(t, src)
			line, ok := h.e.caretRect(len(before))
			if !ok {
				t.Fatal("cannot locate the code row")
			}
			h.tt.ClickAt(line.X+12, line.Y+line.H/2)
			if h.e.Caret() != len(before) {
				t.Fatalf("clicked at %d, want %d", h.e.Caret(), len(before))
			}
			h.key(0, ui.KeyEnter)
			h.want(before + "\n" + indent + after)
			h.key(0, ui.KeyBackspace)
			want := src
			if len(indent) > 0 {
				want = before + "\n" + indent[:len(indent)-1] + after
			}
			h.want(want)
			h.e.Undo()
			h.want(before + "\n" + indent + after)
			if indent != "" {
				at := len(before) + 1
				h.caretAt(at)
				h.key(0, ui.KeyRight)
				if h.e.Caret() != at+1 {
					t.Fatalf("Right moved to %d, want %d", h.e.Caret(), at+1)
				}
				h.key(0, ui.KeyLeft)
				if h.e.Caret() != at {
					t.Fatalf("Left moved to %d, want %d", h.e.Caret(), at)
				}
				h.key(0, ui.KeyDelete)
				h.want(before + "\n" + indent[1:] + after)
			}
		})
	}
}

func TestSpaceAtStartOfParagraphKeepsCaretX(t *testing.T) {
	for _, src := range []string{"hello", "hello\nworld", "hello\n\nworld"} {
		t.Run(src, func(t *testing.T) {
			h := newHarness(t, src)
			off := strings.LastIndex(src, "\n") + 1
			before, _ := h.e.caretRect(off)
			h.tt.ClickAt(before.X, before.Y+before.H/2)
			h.typ(" ")
			h.want(src[:off] + " " + src[off:])
			after, ok := h.e.caretRect(h.e.Caret())
			if !ok || after.X != before.X || h.e.Caret() != off+1 {
				t.Fatalf("leading space moved the visual caret: caret at %d, x %.1f -> %.1f", h.e.Caret(), before.X, after.X)
			}
		})
	}
}

func TestDashInBlankRowDoesNotMakePreviousParagraphAHeading(t *testing.T) {
	h := newHarness(t, "hello\nworld\n\nafter")
	contractClick(t, h, len("hello\nworld"))
	h.key(0, ui.KeyEnter)
	h.typ("-")
	for _, row := range h.e.leaves {
		if row.kind == kHeading {
			t.Fatalf("typing a dash turned the preceding paragraph into a heading: %q", h.e.Source())
		}
	}
	h.want("hello\nworld\n\n-\n\nafter")
	h.typ(" ")
	h.want("hello\nworld\n\n- \n\nafter")
}

func TestFillLastBlankRowInPlace(t *testing.T) {
	for _, src := range []string{"hello\n\n", "hello\n\n\n", "hello\n \n"} {
		t.Run(src, func(t *testing.T) {
			h := newHarness(t, src)
			row := h.e.leaves[len(h.e.leaves)-1]
			h.tt.ClickAt(row.x+1, row.y+row.h/2)
			h.typ("x")
			start := len(src) - 1
			h.want(src[:start] + "\nx" + src[start:])
		})
	}
}

func TestParagraphGapCounts(t *testing.T) {
	for _, br := range []string{"\n", "\r\n"} {
		for n := 1; n <= 9; n++ {
			gap := strings.Repeat(br, n)
			for _, tc := range []struct {
				src   string
				count int
			}{
				{"a" + gap + "b", max(0, n/2-1)}, {gap + "b", n / 2}, {"a" + gap, n / 2},
			} {
				h := newHarness(t, tc.src)
				count := 0
				for _, l := range h.e.leaves {
					if l.kind == kBlank {
						count++
					}
				}
				if count != tc.count {
					t.Errorf("%q blanks=%d want %d", tc.src, count, tc.count)
				}
				h.want(tc.src)
			}
		}
	}
}
func TestParagraphGapStructures(t *testing.T) {
	for _, src := range []string{"## Head\n\n\n\nBody", "- One\n\n\n\n- Two", "> Q\n>\n>\n>\n> R", "|a|b|\n|---|---|\n|1|2|\n\n\n\nEnd", "a\n \n\t\n \nb"} {
		h := newHarness(t, src)
		if len(h.e.leaves) != 3 || h.e.leaves[1].kind != kBlank {
			t.Errorf("%q leaves=%d", src, len(h.e.leaves))
			continue
		}
		l := h.e.leaves[1]
		h.tt.ClickAt(l.x+1, l.y+l.h/2)
		if h.e.Caret() != l.start {
			t.Errorf("%q click=%d want %d", src, h.e.Caret(), l.start)
		}
		h.want(src)
	}
}
func TestParagraphGapMotion(t *testing.T) {
	for _, soft := range []bool{false, true} {
		h := newHarness(t, "abc")
		h.caretAt(3)
		prev, _ := h.e.caretRect(3)
		for range 3 {
			if soft {
				h.key(ui.Shift, ui.KeyEnter)
			} else {
				h.key(0, ui.KeyEnter)
			}
			r, _ := h.e.caretRect(h.e.Caret())
			dy := r.Y - prev.Y
			want := h.e.lk.size * h.e.lk.lh
			if !soft {
				_, bottom := h.e.margins(h.e.leaves[0])
				want += bottom
			}
			if d := dy - want; d < -0.1 || d > 0.1 {
				t.Fatalf("soft=%v dy=%v src=%q", soft, dy, h.e.src)
			}
			h.typ("文")
			prev, _ = h.e.caretRect(h.e.Caret())
			if d := prev.Y - r.Y; d < -0.1 || d > 0.1 {
				t.Errorf("first character moved by %v", d)
			}
		}
	}
}
func TestPersistedParagraphEditing(t *testing.T) {
	src := "a\n\n\n\n\n\nb"
	h := newHarness(t, src)
	h.caretAt(1)
	h.key(0, ui.KeyDown)
	if h.e.Caret() != 3 {
		t.Errorf("down=%d", h.e.Caret())
	}
	h.key(0, ui.KeyDown)
	if h.e.Caret() != 5 {
		t.Errorf("down2=%d", h.e.Caret())
	}
	h.key(0, ui.KeyUp)
	before := h.e.ViewPosition()
	h.typ("x")
	h.want("a\n\nx\n\n\n\nb")
	contractUndoRedo(t, h, src, before)
	for _, off := range []int{1, 3, 5, 7} {
		h = newHarness(t, src)
		h.caretAt(off)
		if off == 1 {
			h.key(0, ui.KeyDelete)
		} else {
			h.key(0, ui.KeyBackspace)
		}
		h.want("a\n\n\n\nb")
	}
}

func TestGapRepeatedEnterAndDelete(t *testing.T) {
	for _, src := range []string{"a", "a\n", "a\n\nb", "a\n\n\nb", "a\n\n\n\nb", ""} {
		h := newHarness(t, src)
		if src != "" {
			h.caretAt(1)
		}
		count := len(h.e.leaves)
		for i := 1; i <= 3; i++ {
			h.key(0, ui.KeyEnter)
			if len(h.e.leaves) != count+i {
				t.Errorf("enter %q got %d want %d", h.e.src, len(h.e.leaves), count+i)
			}
		}
		for i := 2; i >= 0; i-- {
			h.key(0, ui.KeyBackspace)
			if len(h.e.leaves) != count+i {
				t.Errorf("backspace %q got %d want %d", h.e.src, len(h.e.leaves), count+i)
			}
		}
	}
}
func TestGapEnterThenType(t *testing.T) {
	for _, tc := range []struct {
		src  string
		off  int
		want string
	}{
		{"a\n\n", 2, "a\n\n\n\nx"}, {"a\n\n\n\n", 4, "a\n\n\n\n\n\nx"},
		{"a\n\nb", 3, "a\n\n\n\nxb"},
		{"a\r\n\r\nb", 1, "a\r\n\r\nx\r\n\r\nb"},
		{"a\n\n\n\nb", 3, "a\n\n\n\nx\n\nb"},
	} {
		h := newHarness(t, tc.src)
		h.caretAt(tc.off)
		n := len(h.e.leaves)
		h.key(0, ui.KeyEnter)
		if len(h.e.leaves) != n+1 {
			t.Errorf("enter %q unexpected leaves %d", tc.src, len(h.e.leaves))
		}
		h.typ("x")
		if h.e.src != tc.want {
			t.Errorf("%q got %q want %q", tc.src, h.e.src, tc.want)
		}
	}
}

func TestBlankDeletionCaret(t *testing.T) {
	// The bar marks a source boundary, including offsets after UTF-8 text.
	for _, tc := range []struct {
		before, after string
		key           ui.Key
	}{
		{"hello\n\n\n\n¦world", "hello\n\n¦world", ui.KeyBackspace},
		{"hello¦\n\n\n\nworld", "hello¦\n\nworld", ui.KeyDelete},
		{"hello\n\n¦\n\nworld", "hello¦\n\nworld", ui.KeyBackspace},
		{"hello\n\n¦\n\nworld", "hello\n\n¦world", ui.KeyDelete},
		{"a\n\n¦\n\n\n\nb", "a\n\n¦\n\nb", ui.KeyDelete},
		{"a\n\n\n\n¦\n\nb", "a\n\n¦\n\nb", ui.KeyBackspace},
		{"a\n\n\n\n¦\n\nb", "a\n\n\n\n¦b", ui.KeyDelete},
		{"a\n\n\n\n\n¦b", "a\n\n\n¦b", ui.KeyBackspace},
		{"a\r\n\r\n\r\n\r\n¦b", "a\r\n\r\n¦b", ui.KeyBackspace},
		{"你好😀\n \n\t\n \n¦世界", "你好😀\n \n¦世界", ui.KeyBackspace},
		{"¦\n\nb", "¦b", ui.KeyBackspace},
		{"¦\n\nb", "¦b", ui.KeyDelete},
		{"\n\n\n\n¦b", "\n\n¦b", ui.KeyBackspace},
		{"a\n¦\n", "a¦\n", ui.KeyBackspace},
		{"a\n\n\n¦\n", "a\n¦\n", ui.KeyBackspace},
		{"a\n\n¦\n\n", "a\n¦\n", ui.KeyDelete},
		{"## Head\n\n¦\n\nb", "## Head¦\n\nb", ui.KeyBackspace},
		{"> hello\n>\n>¦\n>\n> world", "> hello\n>\n> ¦world", ui.KeyDelete},
		{"> hello\n>\n>\n>\n> ¦world", "> hello\n>\n> ¦world", ui.KeyBackspace},
		{"a\n\n¦\n\n- item", "a\n\n- ¦item", ui.KeyDelete},
		{"a\n\n¦\n\n## title", "a\n\n## ¦title", ui.KeyDelete},
	} {
		t.Run(tc.before+tc.after, func(t *testing.T) {
			src := strings.Replace(tc.before, "¦", "", 1)
			h := newHarness(t, src)
			h.caretAt(strings.Index(tc.before, "¦"))
			before := h.e.ViewPosition()
			h.key(0, tc.key)
			pos := strings.Index(tc.after, "¦")
			want := strings.Replace(tc.after, "¦", "", 1)
			h.want(want)
			if h.e.caret != pos || h.e.anchor != pos {
				t.Fatalf("got %d:%d want %d", h.e.anchor, h.e.caret, pos)
			}
			if _, ok := h.e.caretRect(pos); !ok {
				t.Fatal("invisible caret")
			}
			contractUndoRedo(t, h, src, before)
			h.typ("X")
			if tc.after == "a\n¦\n" {
				// Filling the terminal slot preserves the last line ending.
				h.want("a\n\nX\n")
			} else {
				h.want(strings.Replace(tc.after, "¦", "X", 1))
			}
		})
	}
}

func TestBlankAfterBlockBackspace(t *testing.T) {
	for _, block := range []string{"## head", "- list", "1. item", "- [ ] task", "> quote", "> > nested", "~~~\na\n~~~", "|h|k|\n|---|---|\n|a|b|", "$$\nx\n$$", "---", "<div>hi</div>", "![alt](a.png)", "[text](url)", "**bold**"} {
		t.Run(block, func(t *testing.T) {
			h := newHarness(t, block+"\n\n\n\n\n\nworld")
			h.caretAt(len(block) + 6)
			for _, n := range []int{4, 2} {
				h.key(0, ui.KeyBackspace)
				h.want(block + strings.Repeat("\n", n) + "world")
				if h.e.Caret() != len(block)+n {
					t.Fatalf("caret %d", h.e.Caret())
				}
			}
			h.typ("X")
			h.want(block + "\n\nXworld")
		})
	}
}

func TestNewBlankDeletionCaret(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyBackspace, ui.KeyDelete} {
		for _, off := range []int{5, 7} {
			h := newHarness(t, "hello\n\nworld")
			h.caretAt(off)
			h.key(0, ui.KeyEnter)
			if off == 7 {
				contractExpect(t, h.e, "hello\n\n\n\nworld", "paragraph paragraph", 9)
				h.key(0, ui.KeyUp)
			}
			before := h.e.ViewPosition()
			h.key(0, key)
			pos := 5
			if key == ui.KeyDelete {
				pos = 7
			}
			contractExpect(t, h.e, "hello\n\nworld", "paragraph paragraph", pos)
			contractUndoRedo(t, h, "hello\n\n\n\nworld", before)
		}
	}
	h := newHarness(t, "hello")
	h.caretAt(5)
	h.key(0, ui.KeyEnter)
	h.key(0, ui.KeyDelete)
	contractExpect(t, h.e, "hello\n\n", "paragraph", 7)
	h.typ("X")
	h.want("hello\n\nX")
}

func TestBlankDeletionPaths(t *testing.T) {
	const src = "hello\n\n\n\nworld"
	for _, tc := range []struct {
		off  int
		key  ui.Key
		want int
	}{
		{9, ui.KeyBackspace, 7}, {5, ui.KeyDelete, 5}, {7, ui.KeyBackspace, 5}, {7, ui.KeyDelete, 7},
	} {
		h := newHarness(t, src)
		contractClick(t, h, tc.off)
		h.key(ui.Ctrl, tc.key)
		contractExpect(t, h.e, "hello\n\nworld", "paragraph paragraph", tc.want)
	}
	for _, key := range []ui.Key{ui.KeyBackspace, ui.KeyDelete} {
		for _, sel := range [][2]int{{7, 9}, {9, 7}} {
			h := newHarness(t, src)
			h.caretAt(sel[0])
			h.e.setCaret(sel[1], true)
			h.frame()
			before := h.e.ViewPosition()
			h.key(0, key)
			contractExpect(t, h.e, "hello\n\nworld", "paragraph paragraph", 7)
			contractUndoRedo(t, h, src, before)
		}
	}
	h := newHarness(t, src)
	contractClick(t, h, 9)
	h.key(0, ui.KeyBackspace)
	h.e.SetSourceMode(true)
	h.frame()
	h.e.SetSourceMode(false)
	h.frame()
	contractExpect(t, h.e, "hello\n\nworld", "paragraph paragraph", 7)
	h.key(0, ui.KeyBackspace)
	contractExpect(t, h.e, "helloworld", "paragraph", 5)
}

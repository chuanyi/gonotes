package mdedit

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func contractTree(e *Editor) string {
	parts := make([]string, 0, e.doc.Block(0).Next-1)
	for i := 1; i < e.doc.Block(0).Next; i++ {
		b := e.doc.Block(i)
		depth := 0
		for p := b.Parent; p > 0; p = e.doc.Block(p).Parent {
			depth++
		}
		parts = append(parts, strings.Repeat(".", depth)+b.Kind.String())
	}
	return strings.Join(parts, " ")
}

func contractExpect(t *testing.T, e *Editor, source, tree string, caret int) {
	t.Helper()
	if got := e.Source(); got != source {
		t.Errorf("source = %q, want %q", got, source)
	}
	if got := contractTree(e); got != tree {
		t.Errorf("block tree = %q, want %q", got, tree)
	}
	if p := e.ViewPosition(); p.Caret != caret || p.Anchor != caret {
		t.Errorf("selection = %d:%d, want caret at %d", p.Anchor, p.Caret, caret)
	}
	if _, ok := e.caretRect(e.Caret()); !ok {
		t.Error("caret has no visible position")
	}
}

func contractClick(t *testing.T, h *harness, off int) {
	t.Helper()
	x, y, ok := h.e.WindowPoint(off)
	if !ok {
		t.Fatalf("no clickable position for source byte %d", off)
	}
	h.tt.ClickAt(x, y)
	h.frame()
	if got := h.e.Caret(); got != off {
		t.Errorf("click caret = %d, want source byte %d", got, off)
	}
}

func contractUndoRedo(t *testing.T, h *harness, before string, selection ViewPosition) {
	t.Helper()
	after, afterSelection := h.e.Source(), h.e.ViewPosition()
	if !h.e.Undo() {
		t.Error("no undo for the edit")
		return
	}
	h.frame()
	p := h.e.ViewPosition()
	if h.e.Source() != before || p.Anchor != selection.Anchor || p.Caret != selection.Caret {
		t.Errorf("undo = %q at %d:%d, want %q at %d:%d", h.e.Source(), p.Anchor, p.Caret, before, selection.Anchor, selection.Caret)
	}
	if !h.e.Redo() {
		t.Error("no redo for the edit")
		return
	}
	h.frame()
	p = h.e.ViewPosition()
	if h.e.Source() != after || p.Anchor != afterSelection.Anchor || p.Caret != afterSelection.Caret {
		t.Errorf("redo = %q at %d:%d, want %q at %d:%d", h.e.Source(), p.Anchor, p.Caret, after, afterSelection.Anchor, afterSelection.Caret)
	}
}

func TestMarkdownInteractionContractEnter(t *testing.T) {
	t.Run("split_mid_paragraph", func(t *testing.T) {
		h := newHarness(t, "alphabeta")
		contractClick(t, h, 5)
		before := h.e.ViewPosition()
		h.key(0, ui.KeyEnter)
		contractExpect(t, h.e, "alpha\n\nbeta", "paragraph paragraph", 7)
		contractUndoRedo(t, h, "alphabeta", before)
	})
	t.Run("enter_at_existing_line_break", func(t *testing.T) {
		h := newHarness(t, "alpha\nbeta")
		contractClick(t, h, 5)
		before := h.e.ViewPosition()
		h.key(0, ui.KeyEnter)
		contractExpect(t, h.e, "alpha\n\nbeta", "paragraph paragraph", 7)
		contractUndoRedo(t, h, "alpha\nbeta", before)
	})
	t.Run("type_after_enter_at_existing_line_break", func(t *testing.T) {
		h := newHarness(t, "alpha\nbeta")
		contractClick(t, h, 5)
		h.key(0, ui.KeyEnter)
		h.typ("x")
		contractExpect(t, h.e, "alpha\n\nxbeta", "paragraph paragraph", len("alpha\n\nx"))
	})
	t.Run("enter_at_end_creates_paragraph", func(t *testing.T) {
		h := newHarness(t, "alpha")
		contractClick(t, h, 5)
		before := h.e.ViewPosition()
		line, _ := h.e.caretRect(5)
		h.key(0, ui.KeyEnter)
		contractExpect(t, h.e, "alpha\n\n", "paragraph", 7)
		next, _ := h.e.caretRect(h.e.Caret())
		_, margin := h.e.margins(h.e.leaves[0])
		if dy, row := next.Y-line.Y, h.e.lk.size*h.e.lk.lh+margin; math.Abs(float64(dy-row)) > 0.1 {
			t.Errorf("new input position is %.1f px below the preceding row, want %.1f px", dy, row)
		}
		contractUndoRedo(t, h, "alpha", before)
		h.typ("x")
		contractExpect(t, h.e, "alpha\n\nx", "paragraph paragraph", 8)
	})
	t.Run("shift_enter_at_end_continues_paragraph", func(t *testing.T) {
		h := newHarness(t, "alpha")
		contractClick(t, h, 5)
		h.key(ui.Shift, ui.KeyEnter)
		contractExpect(t, h.e, "alpha\n", "paragraph", 6)
		h.typ("x")
		contractExpect(t, h.e, "alpha\nx", "paragraph", 7)
	})
	t.Run("backspace_removes_a_new_terminal_soft_break", func(t *testing.T) {
		h := newHarness(t, "alpha")
		contractClick(t, h, 5)
		h.key(ui.Shift, ui.KeyEnter)
		contractExpect(t, h.e, "alpha\n", "paragraph", 6)
		h.key(0, ui.KeyBackspace)
		contractExpect(t, h.e, "alpha", "paragraph", 5)
	})
	t.Run("ordered_item_continues_numbering", func(t *testing.T) {
		h := newHarness(t, "3. alpha")
		contractClick(t, h, len("3. alpha"))
		h.key(0, ui.KeyEnter)
		h.typ("x")
		h.key(0, ui.KeyEnter)
		h.typ("y")
		const want = "3. alpha\n3. x\n3. y"
		contractExpect(t, h.e, want, "list .item ..paragraph .item ..paragraph .item ..paragraph", len(want))
		for i, leaf := range h.e.leaves {
			if item, ok := leaf.innerItem(); !ok || item.num != 3+i {
				t.Errorf("displayed number on item %d = %d", i, item.num)
			}
		}
	})
}

func TestMarkdownInteractionContractBlankPositions(t *testing.T) {
	for _, tc := range []struct {
		before, next, want, tree string
	}{
		{"alpha", "\n\n\nbeta", "alpha\n\n\nxbeta", "paragraph paragraph"},
		{"> alpha", "\n>\n> beta", "> alpha\n>\n> xbeta", "quote .paragraph .paragraph"},
		{"- alpha", "\n\n  beta", "- alpha\n\n  xbeta", "list .item ..paragraph ..paragraph"},
		{"> alpha", "\n\nbeta", "> alpha\n\nxbeta", "quote .paragraph paragraph"},
	} {
		t.Run(tc.before+tc.next, func(t *testing.T) {
			h := newHarness(t, tc.before+tc.next)
			contractClick(t, h, len(tc.before))
			h.key(0, ui.KeyRight)
			h.typ("x")
			contractExpect(t, h.e, tc.want, tc.tree, strings.Index(tc.want, "x")+1)
		})
	}
	t.Run("click_between_paragraphs", func(t *testing.T) {
		h := newHarness(t, "alpha\n\n\nbeta")
		prev, next := h.e.leaves[0], h.e.leaves[1]
		h.tt.ClickAt(next.x, next.y-(next.y-prev.y-prev.h)/4)
		h.typ("x")
		contractExpect(t, h.e, "alpha\n\n\nxbeta", "paragraph paragraph", 9)
	})
	t.Run("empty_paragraph_from_enter", func(t *testing.T) {
		h := newHarness(t, "alpha\n\nbeta")
		contractClick(t, h, 5)
		before := h.e.ViewPosition()
		h.key(0, ui.KeyEnter)
		contractExpect(t, h.e, "alpha\n\n\n\nbeta", "paragraph paragraph", 7)
		contractUndoRedo(t, h, "alpha\n\nbeta", before)
		h.typ("x")
		contractExpect(t, h.e, "alpha\n\nx\n\nbeta", "paragraph paragraph paragraph", 8)
	})
	t.Run("terminal_empty_paragraph", func(t *testing.T) {
		h := newHarness(t, "alpha\n\n")
		contractClick(t, h, 6)
		h.typ("x")
		contractExpect(t, h.e, "alpha\n\nx\n", "paragraph paragraph", 8)
	})
}

func TestMarkdownInteractionContractInputPaths(t *testing.T) {
	for _, tc := range []struct {
		name, want, tree, caretText string
		edit                        func(*harness)
	}{
		{"keyboard_quote", "alpha\n\n> x\n\nbeta", "paragraph quote .paragraph paragraph", "> x", func(h *harness) {
			h.typ("> x")
		}},
		{"paste_list", "alpha\n\n- x\n\nbeta", "paragraph list .item ..paragraph paragraph", "- x", func(h *harness) {
			h.clip = transfer.New(transfer.NewItem(transfer.Bytes(transfer.Text, []byte("- x"))))
			h.key(ui.Cmd, ui.KeyV)
		}},
		{"ranged_IME_quote", "alpha\n\n> 中\n\nbeta", "paragraph quote .paragraph paragraph", "> 中", func(h *harness) {
			at := len("alpha\n\n")
			h.e.SetMarkedText(nil, "zhong", ui.TextInputRange{Start: 5, End: 5})
			h.e.ReplaceText(&ui.TextInputRange{Start: at, End: at + 5}, "> 中")
			h.frame()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const source = "alpha\n\nbeta"
			h := newHarness(t, source)
			contractClick(t, h, len("alpha"))
			h.key(0, ui.KeyEnter)
			before := h.e.ViewPosition()
			tc.edit(h)
			contractExpect(t, h.e, tc.want, tc.tree, strings.Index(tc.want, tc.caretText)+len(tc.caretText))
			contractUndoRedo(t, h, "alpha\n\n\n\nbeta", before)
		})
	}
	t.Run("dash_can_continue_as_list", func(t *testing.T) {
		h := newHarness(t, "alpha\n\nbeta")
		contractClick(t, h, len("alpha"))
		h.key(0, ui.KeyEnter)
		h.typ("-")
		if got := contractTree(h.e); strings.Contains(got, "heading") {
			t.Errorf("standalone dash made a heading: %s", got)
		}
		h.typ(" x")
		contractExpect(t, h.e, "alpha\n\n- x\n\nbeta", "paragraph list .item ..paragraph paragraph", len("alpha\n\n- x"))
	})
	t.Run("quote_format_on_blank", func(t *testing.T) {
		h := newHarness(t, "alpha\n\nbeta")
		contractClick(t, h, len("alpha"))
		h.key(0, ui.KeyEnter)
		h.e.ToggleQuote()
		h.frame()
		h.typ("x")
		contractExpect(t, h.e, "alpha\n\n> x\n\nbeta", "paragraph quote .paragraph paragraph", len("alpha\n\n> x"))
	})
	t.Run("list_format_on_blank", func(t *testing.T) {
		h := newHarness(t, "alpha\n\nbeta")
		contractClick(t, h, len("alpha"))
		h.key(0, ui.KeyEnter)
		h.e.ToggleList("-")
		h.frame()
		h.typ("x")
		contractExpect(t, h.e, "alpha\n\n- x\n\nbeta", "paragraph list .item ..paragraph paragraph", len("alpha\n\n- x"))
	})
}

func TestMarkdownInteractionContractDelete(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		off, caret int
		key        ui.Key
	}{
		{"backspace_joins_paragraphs", "alphabeta", 8, 5, ui.KeyBackspace},
		{"delete_joins_paragraphs", "alphabeta", 5, 5, ui.KeyDelete},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const source = "alpha\n\n\nbeta"
			h := newHarness(t, source)
			contractClick(t, h, tc.off)
			before := h.e.ViewPosition()
			h.key(0, tc.key)
			contractExpect(t, h.e, tc.want, "paragraph", tc.caret)
			contractUndoRedo(t, h, source, before)
		})
	}
	t.Run("code_tab_then_newline", func(t *testing.T) {
		const before = "intro\n\n\x60\x60\x60go\n\tprintln(1)"
		const after = "\n}\n\x60\x60\x60\n"
		for _, indent := range []struct{ name, value string }{{"tab", "\t"}, {"space", " "}} {
			t.Run(indent.name, func(t *testing.T) {
				start := strings.Replace(before, "\t", indent.value, 1)
				h := newHarness(t, start+after)
				contractClick(t, h, len(start))
				h.key(0, ui.KeyEnter)
				contractExpect(t, h.e, start+"\n"+indent.value+after, "paragraph code block", len(start)+2)
				h.key(0, ui.KeyBackspace)
				contractExpect(t, h.e, start+"\n"+after, "paragraph code block", len(start)+1)
				h.key(0, ui.KeyBackspace)
				contractExpect(t, h.e, start+after, "paragraph code block", len(start))
			})
		}
	})
}

func TestMarkdownInteractionContractVisibleSpaceAndModes(t *testing.T) {
	t.Run("leading_space_keeps_caret_x", func(t *testing.T) {
		h := newHarness(t, "alpha\nbeta")
		contractClick(t, h, 6)
		before, _ := h.e.caretRect(6)
		h.typ(" ")
		contractExpect(t, h.e, "alpha\n beta", "paragraph", 7)
		after, _ := h.e.caretRect(h.e.Caret())
		if after.X != before.X || math.Abs(float64(after.Y-before.Y)) > 0.1 {
			t.Errorf("caret moved (%.1f, %.1f) to (%.1f, %.1f), want the same visual position", before.X, before.Y, after.X, after.Y)
		}
	})
	t.Run("source_separator_is_editable_only_in_source_mode", func(t *testing.T) {
		h := newHarness(t, "alpha\n\n\nbeta")
		h.e.SetSourceMode(true)
		h.frame()
		contractClick(t, h, 7)
		h.key(0, ui.KeyBackspace)
		contractExpect(t, h.e, "alpha\n\nbeta", "paragraph paragraph", 6)
		h.e.Undo()
		h.frame()
		contractExpect(t, h.e, "alpha\n\n\nbeta", "paragraph paragraph", 7)
		h.e.SetSourceMode(false)
		h.frame()
		contractExpect(t, h.e, "alpha\n\n\nbeta", "paragraph paragraph", 8)
		if h.e.CanUndo() || !h.e.CanRedo() {
			t.Error("mode switch changed undo history")
		}
	})
	t.Run("enter_replaces_selection_in_one_step", func(t *testing.T) {
		h := newHarness(t, "alpha middle beta")
		h.e.Select(6, 12)
		h.frame()
		before := h.e.ViewPosition()
		h.key(0, ui.KeyEnter)
		contractExpect(t, h.e, "alpha\n\nbeta", "paragraph paragraph", 7)
		contractUndoRedo(t, h, "alpha middle beta", before)
	})
}

func TestMarkdownInteractionContractParagraphConversion(t *testing.T) {
	for _, marker := range []string{">", "-"} {
		t.Run(marker, func(t *testing.T) {
			const src = "alpha\n\n\nbeta"
			h := newHarness(t, src)
			contractClick(t, h, 8)
			h.typ(marker)
			h.typ(" ")
			h.typ("x")
			h.want("alpha\n\n" + marker + " xbeta")
			for _, want := range []string{"alpha\n\n" + marker + " beta", "alpha\n\n\n" + marker + "beta", src} {
				if !h.e.Undo() {
					t.Fatal("missing undo step")
				}
				h.want(want)
			}
		})
	}
	t.Run("paste_at_paragraph_start", func(t *testing.T) {
		h := newHarness(t, "alpha\n\n\nbeta")
		contractClick(t, h, 8)
		before := h.e.ViewPosition()
		h.clip = transfer.New(transfer.NewItem(transfer.Bytes(transfer.Text, []byte("- item"))))
		h.key(ui.Cmd, ui.KeyV)
		contractExpect(t, h.e, "alpha\n\n- itembeta", "paragraph list .item ..paragraph", 13)
		contractUndoRedo(t, h, "alpha\n\n\nbeta", before)
	})
}

func TestMarkdownInteractionContractExitBlocks(t *testing.T) {
	for _, tc := range []struct{ source, want, tree string }{
		{"- alpha", "- alpha\n\nx", "list .item ..paragraph paragraph"},
		{"> alpha", "> alpha\n\nx", "quote .paragraph paragraph"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			h := newHarness(t, tc.source)
			contractClick(t, h, len(tc.source))
			h.key(0, ui.KeyEnter)
			emptyBlock, before := h.e.Source(), h.e.ViewPosition()
			h.key(0, ui.KeyEnter)
			contractUndoRedo(t, h, emptyBlock, before)
			h.typ("x")
			contractExpect(t, h.e, tc.want, tc.tree, len(tc.want))
		})
	}
	for _, tc := range []struct{ name, code, want string }{
		{"plain", "code", "code\n"},
		{"indented", "\tcode", "\u200b\tcode\n"},
	} {
		t.Run("backspace_unwraps_code_"+tc.name, func(t *testing.T) {
			src := "```\n" + tc.code + "\n```"
			h := newHarness(t, src)
			contractClick(t, h, 4)
			before := h.e.ViewPosition()
			h.key(0, ui.KeyBackspace)
			contractExpect(t, h.e, tc.want, "paragraph", len(tc.want)-len(tc.code)-1)
			contractUndoRedo(t, h, src, before)
		})
	}
	for _, key := range []ui.Key{ui.KeyBackspace, ui.KeyDelete} {
		h := newHarness(t, "alpha\n\n")
		contractClick(t, h, 6)
		h.key(0, key)
		if key == ui.KeyDelete {
			contractExpect(t, h.e, "alpha\n\n", "paragraph", 6)
			continue
		}
		contractExpect(t, h.e, "alpha\n", "paragraph", 5)
	}
}

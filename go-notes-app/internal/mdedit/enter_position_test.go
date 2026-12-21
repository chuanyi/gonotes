package mdedit

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestEnterFollowsOriginalText(t *testing.T) {
	for _, tc := range []struct {
		before, after string
		shift         bool
	}{
		{"¦First", "\n\n¦First", false},
		{"hello\n\n¦world", "hello\n\n\n\n¦world", false},
		{"hello\n\n¦world", "hello\n\n\n¦world", true},
		{"hello\n\n¦中文", "hello\n\n\n\n¦中文", false},
		{"hello\n\n¦**bold**", "hello\n\n\n\n¦**bold**", false},
		{"hello\n\n¦[link](url)", "hello\n\n\n¦[link](url)", true},
		{"hello\n\n¦\n\nworld", "hello\n\n\n¦\n\nworld", true},
		{"A\n¦B", "A\n\n¦B", false},
		{"A\n¦B", "A\n\n¦B", true},
		{"A\r\n¦B", "A\r\n\r\n¦B", false},
		{"A\r\n¦B", "A\r\n\r\n¦B", true},
		{"A\r\n\r\n¦B", "A\r\n\r\n\r\n\r\n¦B", false},
		{"A\r\n\r\n¦B", "A\r\n\r\n\r\n¦B", true},
		{"## ¦Head", "\n\n## ¦Head", false},
		{"## ¦Head", "\n\n## ¦Head", true},
		{"> ¦Quote", "> \n>\n> ¦Quote", false},
		{"> > ¦Quote", "> > \n> >\n> > ¦Quote", false},
		{"> A\n> ¦B", "> A\n>\n> ¦B", false},
		{"> ¦Quote", "> \n> ¦Quote", true},
		{"- ¦Beta", "- \n- ¦Beta", false},
		{"- ¦Beta", "- \n  ¦Beta", true},
		{"1. First\n2. ¦Second", "1. First\n2. \n2. ¦Second", false},
		{"- [ ] ¦Task", "- [ ] \n- [ ] ¦Task", false},
		{"~~~\n¦code\n~~~", "~~~\n\n¦code\n~~~", false},
	} {
		t.Run(tc.before, func(t *testing.T) {
			src := strings.Replace(tc.before, "¦", "", 1)
			h := newHarness(t, src)
			h.caretAt(strings.Index(tc.before, "¦"))
			before := h.e.ViewPosition()
			old, _ := h.e.caretRect(h.e.Caret())
			if tc.shift {
				h.key(ui.Shift, ui.KeyEnter)
			} else {
				h.key(0, ui.KeyEnter)
			}
			h.want(strings.Replace(tc.after, "¦", "", 1))
			pos := strings.Index(tc.after, "¦")
			r, ok := h.e.caretRect(h.e.Caret())
			if !ok || h.e.Caret() != pos || h.e.anchor != pos || r.Y <= old.Y {
				t.Fatalf("caret=%d want %d, y %.2f -> %.2f", h.e.Caret(), pos, old.Y, r.Y)
			}
			contractUndoRedo(t, h, src, before)
			h.typ("X")
			h.want(strings.Replace(tc.after, "¦", "X", 1))
			after, ok := h.e.caretRect(h.e.Caret())
			if !ok || math.Abs(float64(after.Y-r.Y)) > 0.1 {
				t.Fatalf("first input moved from %.2f to %.2f", r.Y, after.Y)
			}
		})
	}
}

func TestEnterRepeatedAndMixed(t *testing.T) {
	for _, src := range []string{"¦abc", "a\n\n¦b", "a\n\n\n¦b", "a\n\n\n\n¦b", "a\n\n¦\n\nb", "a¦", "¦", "> ¦quote", "- ¦item"} {
		for _, seq := range []string{"sss", "sese", "ess"} {
			if strings.HasPrefix(src, "-") && seq != "sss" {
				continue
			}
			t.Run(src+seq, func(t *testing.T) {
				original := strings.Replace(src, "¦", "", 1)
				h := newHarness(t, original)
				off := strings.Index(src, "¦")
				if original != "" {
					h.caretAt(off)
				}
				check := func(step byte, dir float32) {
					t.Helper()
					a, _ := h.e.caretRect(h.e.Caret())
					dy := h.e.lk.size * h.e.lk.lh
					if step == 'e' {
						dy += h.e.lk.size * 0.7
					}
					if dir < 0 {
						h.key(0, ui.KeyBackspace)
					} else if step == 's' {
						h.key(ui.Shift, ui.KeyEnter)
					} else {
						h.key(0, ui.KeyEnter)
					}
					b, ok := h.e.caretRect(h.e.Caret())
					if !ok || math.Abs(float64(b.Y-a.Y-dir*dy)) > 0.11 {
						t.Fatalf("%q %c dy %.1f want %.1f", h.e.src, step, b.Y-a.Y, dir*dy)
					}
				}
				for i := range seq {
					check(seq[i], 1)
				}
				h.typ("X")
				h.key(0, ui.KeyBackspace)
				for i := len(seq) - 1; i >= 0; i-- {
					check(seq[i], -1)
				}
				// A normal terminal Enter retains one line terminator
				// when its last paragraph is removed.
				if src == "a¦" && seq[0] == 'e' {
					h.want("a\n")
				} else {
					h.want(original)
				}
				if h.e.Caret() != off {
					t.Errorf("caret %d want %d", h.e.Caret(), off)
				}
			})
		}
	}
}

func TestLeadingContinuationSession(t *testing.T) {
	h := newHarness(t, "a\n\nb")
	h.caretAt(3)
	h.key(ui.Shift, ui.KeyEnter)
	h.typ("新")
	h.e.SetSourceMode(true)
	h.frame()
	h.want("a\n\n\n新b")
	h.e.SetSourceMode(false)
	h.frame()
	if len(h.e.leaves) != 3 {
		t.Fatal("lost editing row")
	}
	h.e.SetSource(h.e.Source())
	h.frame()
	if len(h.e.leaves) != 2 {
		t.Fatal("editing row persisted across reload")
	}
	h = newHarness(t, "- A\n- Beta")
	h.caretAt(6)
	h.key(ui.Shift, ui.KeyEnter)
	if !h.e.leaves[1].opensItem() || h.e.leaves[2].opensItem() {
		t.Fatal("bullet must stay on the first line")
	}
	h.key(0, ui.KeyEnter)
	h.want("- A\n- \n- Beta")
}

package nativeui

import "testing"

func TestDocumentCountsFollowLoadEditAndUndo(t *testing.T) {
	a := New()
	check := func(chars, lines int) {
		t.Helper()
		if a.docChars != chars || a.docLines != lines {
			t.Fatalf("counts for %q = (%d, %d), want (%d, %d)", a.source, a.docChars, a.docLines, chars, lines)
		}
	}
	check(0, 1)
	a.loadDoc("中文 🌱\r\nGo\t\r\n")
	check(5, 3)
	a.editDoc("新内容\n第二行")
	check(6, 2)
	a.ed.Undo()
	check(5, 3)
}

package mdoc

import (
	"testing"
	"unicode/utf8"
)

func TestCJKFriendlyKeepsOffsets(t *testing.T) {
	src := "**注意：**内容，**（括号）**中文，`**代码：**中`\n\n```\n**注意：**中文\n```\n"
	got := CJKFriendly(src)
	if len(got) != len(src) || got == src {
		t.Fatalf("CJKFriendly(%q) = %q", src, got)
	}
	for i := 0; i < len(src); {
		r, n := utf8.DecodeRuneInString(src[i:])
		if r < utf8.RuneSelf && got[i] != src[i] {
			t.Fatalf("ASCII at %d changed: %q", i, got[i])
		}
		if g, gn := utf8.DecodeRuneInString(got[i:]); gn != n || g == utf8.RuneError {
			t.Fatalf("character at %d changed length: %q for %q", i, g, r)
		}
		i += n
	}
	if plain := "No CJK here: **bold** and *em*."; CJKFriendly(plain) != plain {
		t.Fatal("text without CJK changed")
	}
}

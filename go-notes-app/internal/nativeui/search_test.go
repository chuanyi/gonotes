package nativeui

import (
	"strings"
	"testing"
)

func TestFindHitsPreserveSourceOffsets(t *testing.T) {
	const source = "GoNotes 是原生 Markdown 编辑器  K / k"
	for _, tc := range []struct {
		query string
		want  []string
	}{
		{"markdown", []string{"Markdown"}},
		{"  ", []string{"  "}},
		{"k", []string{"k", "K", "k"}},
		{"", nil},
	} {
		match, err := compileSearch(tc.query, searchOptions{})
		if err != nil {
			t.Fatal(err)
		}
		hits := findHits(source, match, searchOptions{})
		if len(hits) != len(tc.want) {
			t.Fatalf("%q: got %d matches, want %d", tc.query, len(hits), len(tc.want))
		}
		for i, h := range hits {
			_, hit, _ := h.snippet(source)
			if hit != tc.want[i] {
				t.Fatalf("%q match %d: %q, want %q", tc.query, i, hit, tc.want[i])
			}
		}
	}
}

func TestFindHitsDoesNotTruncate(t *testing.T) {
	const count = 1200
	src := strings.Repeat("待修\n", count)
	a := New()
	a.loadDoc(src)
	a.query, a.replaceWith = "待修", "完成"
	a.replaceAllHits()
	if got := a.ed.Source(); got != strings.Repeat("完成\n", count) {
		t.Fatalf("replace all left %d matches", strings.Count(got, "待修"))
	}
	if !a.ed.Undo() || a.ed.Source() != src {
		t.Fatal("replace all was not a single undoable command")
	}
}

func TestSearchOptionsAndCaptureReplacement(t *testing.T) {
	a := New()
	a.loadDoc("Go GO Going _go go\nID:42\nID:21\n")
	a.query = "Go"
	a.searchOptions = searchOptions{matchCase: true, wholeWord: true}
	a.refreshSearch()
	if a.matches != 1 {
		t.Fatalf("case-sensitive whole word: %d matches", a.matches)
	}
	a.query, a.replaceWith = "(?m)^ID:([0-9]+)$", "编号 ${1}"
	a.searchOptions = searchOptions{regex: true}
	a.replaceAllHits()
	if got := a.ed.Source(); got != "Go GO Going _go go\n编号 42\n编号 21\n" {
		t.Fatalf("capture replacement wrote %q", got)
	}
	a.query = "("
	a.refreshSearch()
	if a.searchError == nil || a.matches != 0 {
		t.Fatal("invalid expression left stale matches")
	}
}

func TestSearchOpensHiddenTargetInMarkdownSource(t *testing.T) {
	a := New()
	a.loadDoc("到 [站点](https://example.com)")
	a.query = "example.com"
	a.goToHit(0)
	if a.ed.SourceMode() {
		t.Fatal("selecting a hit changed the editing mode")
	}
	a.selectSearchSource(0)
	if !a.ed.SourceMode() || a.ed.SelectedText() != "example.com" {
		t.Fatalf("did not select the exact source: mode=%v text=%q", a.ed.SourceMode(), a.ed.SelectedText())
	}
}

package nativeui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMarkdownInteractionContractSaveReopen(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	for _, tc := range []struct {
		name, initial, wantLF, wantDisk string
		enter                           bool
		caret                           int
	}{
		{"new_paragraph_CRLF", "alpha\r\n", "alpha\n\nx\n", "alpha\r\n\r\nx\r\n", true, 8},
		{"existing_blank_CRLF", "alpha\r\n\r\n", "alpha\n\nx\n", "alpha\r\n\r\nx\r\n", false, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "note.md")
			if err := os.WriteFile(path, []byte(tc.initial), 0o644); err != nil {
				t.Fatal(err)
			}
			a := New()
			if !a.openPathNow(path) {
				t.Fatal("open note failed")
			}
			tt := ui.NewTester(a.View, 1200, 800)
			tt.Frame()
			if tc.enter {
				clickSource(t, a, tt, "alpha")
				tt.Key(0, ui.KeyEnd)
				tt.Key(0, ui.KeyEnter)
			} else {
				x, y, ok := a.ed.WindowPoint(len("alpha\n"))
				if !ok {
					t.Fatal("existing blank row has no clickable position")
				}
				tt.ClickAt(x, y)
			}
			tt.Frame()
			tt.Type("x")
			tt.Frame()
			if got := a.ed.Caret(); got != tc.caret {
				t.Errorf("caret = %d, want %d", got, tc.caret)
			}
			a.save()
			tt.Frame()
			if got := waitFileContains(t, path, "x"); got != tc.wantDisk {
				t.Errorf("saved bytes = %q, want %q", got, tc.wantDisk)
			}
			reopened := New()
			if !reopened.openPathNow(path) {
				t.Fatal("reopen note failed")
			}
			if got := reopened.ed.Source(); got != tc.wantLF {
				t.Errorf("reopened source = %q, want %q", got, tc.wantLF)
			}
		})
	}
}

func TestMultipleEmptyParagraphsSaveReopen(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "gaps.md")
	const initial = "\r\n\r\nA\r\n\r\n\r\n\r\n\r\n\r\n\r\nB\r\n\r\n\r\n\r\n"
	if err := os.WriteFile(path, []byte(initial), 0644); err != nil {
		t.Fatal(err)
	}
	a := New()
	if !a.openPathNow(path) {
		t.Fatal("open failed")
	}
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	a.ed.SetSourceMode(true)
	tt.Frame()
	a.ed.SetSourceMode(false)
	tt.Frame()
	x, y, ok := a.ed.WindowPoint(len("\n\nA\n\n\n\n"))
	if !ok {
		t.Fatal("second empty paragraph missing")
	}
	tt.ClickAt(x, y)
	tt.Type("x")
	tt.Frame()
	a.save()
	tt.Frame()
	const want = "\r\n\r\nA\r\n\r\n\r\n\r\nx\r\n\r\n\r\nB\r\n\r\n\r\n\r\n"
	if got := waitFileContains(t, path, "x"); got != want {
		t.Fatalf("saved %q want %q", got, want)
	}
	b := New()
	if !b.openPathNow(path) {
		t.Fatal("reopen failed")
	}
	ui.NewTester(b.View, 1200, 800).Frame()
	if b.ed.Source() != "\n\nA\n\n\n\nx\n\n\nB\n\n\n\n" {
		t.Fatalf("reopen %q", b.ed.Source())
	}
	for _, off := range []int{0, 5, 14, 15} {
		if _, _, ok := b.ed.WindowPoint(off); !ok {
			t.Errorf("reopened empty paragraph at %d missing", off)
		}
	}
}

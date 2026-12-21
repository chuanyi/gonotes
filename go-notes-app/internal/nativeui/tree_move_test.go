package nativeui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTreeSortsSiblingFilesByModificationTime(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	root := t.TempDir()
	folder := filepath.Join(root, "folder")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	older := time.Now().Add(-2 * time.Hour)
	newer := older.Add(time.Hour)
	for name, stamp := range map[string]time.Time{"a-old.md": older, "b-new.md": newer, "c-new.md": newer} {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte("text"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	a := New()
	a.setWorkspace(root)
	oldPath, newPath, tiedPath := filepath.Join(root, "a-old.md"), filepath.Join(root, "b-new.md"), filepath.Join(root, "c-new.md")
	if got, want := a.children(root), []string{folder, newPath, tiedPath, oldPath}; !slices.Equal(got, want) {
		t.Fatalf("order = %q, want %q", got, want)
	}
	a.openPathNow(oldPath)
	a.save()
	if got, want := a.children(root), []string{folder, oldPath, newPath, tiedPath}; !slices.Equal(got, want) {
		t.Fatalf("order after save = %q, want %q", got, want)
	}
}

func TestDragFileAndFolderFollowsOpenDocument(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	root := t.TempDir()
	for _, name := range []string{"from", "target", "archive"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, "from", "note.md")
	if err := os.WriteFile(path, []byte("initial"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.setWorkspace(root)
	a.expanded[filepath.Dir(path)] = true
	a.openPathNow(path)
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	clickSource(t, a, tt, "initial")
	tt.Key(0, ui.KeyEnd)
	tt.Type(" draft")
	drag := func(source, destination string) {
		t.Helper()
		start, foundStart := tt.Find(source)
		end, foundEnd := tt.Find(destination)
		if !foundStart || !foundEnd {
			t.Fatalf("cannot find drop rows %q → %q", source, destination)
		}
		sx, sy := start.X+start.W/2, start.Y+start.H/2
		ex, ey := end.X+end.W/2, end.Y+end.H/2
		tt.Press(sx, sy)
		tt.Move(sx+8, sy)
		tt.Move(ex, ey)
		tt.Release(ex, ey)
		tt.Frame()
	}
	checkMoved := func(want string) {
		t.Helper()
		if a.path != want || !a.dirty || a.ed.Source() != "initial draft" {
			t.Fatalf("open document after drop: path=%q dirty=%t source=%q", a.path, a.dirty, a.ed.Source())
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("old path still exists: %v", err)
		}
		if got, err := os.ReadFile(want); err != nil || string(got) != "initial" {
			t.Fatalf("moved file before save: %q, %v", got, err)
		}
		path = want
	}
	drag("note.md", "target")
	checkMoved(filepath.Join(root, "target", "note.md"))
	drag("target", "archive")
	checkMoved(filepath.Join(root, "archive", "target", "note.md"))
	drag("target", "根目录")
	checkMoved(filepath.Join(root, "target", "note.md"))
	a.save()
	if got, err := os.ReadFile(path); err != nil || string(got) != "initial draft" {
		t.Fatalf("saved file at new path: %q, %v", got, err)
	}
}

func TestTreeMoveRejectsConflictsAndDescendants(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	root := t.TempDir()
	parent := filepath.Join(root, "parent")
	child := filepath.Join(parent, "child")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	from, into := filepath.Join(parent, "note.md"), filepath.Join(child, "note.md")
	for path, content := range map[string]string{from: "source", into: "destination"} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := New()
	a.setWorkspace(root)
	a.moveTreeEntry(treeMove{parent, child})
	a.moveTreeEntry(treeMove{from, child})
	for path, content := range map[string]string{from: "source", into: "destination"} {
		if got, err := os.ReadFile(path); err != nil || string(got) != content {
			t.Fatalf("invalid drop changed %q: %q, %v", path, got, err)
		}
	}
}

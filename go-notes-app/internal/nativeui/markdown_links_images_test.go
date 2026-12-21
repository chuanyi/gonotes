package nativeui

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenLinkToRepeatedHeadingInAnotherNote(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "其他 #笔记.md")
	src := "# 章节 同名\n\n前文\n\n## 章节 同名\n\n后文\n"
	if err := os.WriteFile(target, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.path = filepath.Join(dir, "origin.md")
	a.openLink(url.PathEscape(filepath.Base(target)) + "#" + url.PathEscape("章节-同名-1"))
	if a.path != target || a.ed.Caret() < strings.Index(src, "## 章节 同名") {
		t.Fatalf("openLink landed on %q:%d", a.path, a.ed.Caret())
	}
	a.openLink("#" + url.PathEscape("章节-同名"))
	if a.ed.Caret() >= strings.Index(src, "## 章节 同名") {
		t.Fatalf("first heading was skipped: %d", a.ed.Caret())
	}
}

func TestSaveDraftCopiesManagedImagesAndKeepsNewerEdits(t *testing.T) {
	t.Setenv("TMP", t.TempDir())
	t.Setenv("TEMP", os.Getenv("TMP"))
	t.Setenv("TMPDIR", os.Getenv("TMP"))
	a := New()
	temp, err := a.saveImage([]byte("image"), ".png")
	if err != nil {
		t.Fatal(err)
	}
	written := "![](<" + temp + "> 'caption')"
	base := "前文\n\n" + written + "\n\n```markdown\n" + written + "\n```\n"
	a.loadDoc(base)
	a.crlf = true
	target := filepath.Join(t.TempDir(), "saved.md")
	saved, images, err := a.noteSnapshot().saveWithImages(target)
	if err != nil {
		t.Fatal(err)
	}
	relative := "assets/" + filepath.Base(temp)
	want := strings.Replace(base, temp, relative, 1)
	if got := saved.source; got != strings.ReplaceAll(want, "\n", "\r\n") {
		t.Fatalf("saved source = %q", got)
	}
	a.ed.AppendBlock("新增内容")
	if a.acceptSavedWithImages(saved, target, images) || !a.dirty {
		t.Fatal("save incorrectly consumed newer edits")
	}
	if got := a.ed.Source(); !strings.Contains(got, relative) || !strings.Contains(got, "新增内容") {
		t.Fatalf("buffer lost a link rewrite or newer edit: %q", got)
	}
	if got, err := os.ReadFile(filepath.Join(filepath.Dir(target), relative)); err != nil || string(got) != "image" {
		t.Fatalf("copied attachment = %q, %v", got, err)
	}
}

func TestSaveAsKeepsRelativeAssetsAndRejectsConflicts(t *testing.T) {
	sourceDir, targetDir := t.TempDir(), t.TempDir()
	path := filepath.Join(sourceDir, "old.md")
	target := filepath.Join(targetDir, "new.md")
	const attachment = "assets/image-sample.png"
	if _, err := publishImageAsset(sourceDir, attachment, []byte("original")); err != nil {
		t.Fatal(err)
	}
	if _, err := publishImageAsset(targetDir, attachment, []byte("conflict")); err != nil {
		t.Fatal(err)
	}
	const src = "![图](assets/image-sample.png)\n"
	s := noteSnapshot{path: path, source: src}
	if _, _, err := s.saveWithImages(target); err == nil {
		t.Fatal("Save As accepted a conflicting attachment")
	}
	if got, err := os.ReadFile(filepath.Join(targetDir, attachment)); err != nil || string(got) != "conflict" {
		t.Fatalf("existing attachment changed: %q, %v", got, err)
	}
	target = filepath.Join(t.TempDir(), "new.md")
	saved, changes, err := s.saveWithImages(target)
	if err != nil || saved.source != src || len(changes) != 0 {
		t.Fatalf("save = %q, %v, %v", saved.source, changes, err)
	}
	if got, err := os.ReadFile(filepath.Join(filepath.Dir(target), attachment)); err != nil || string(got) != "original" {
		t.Fatalf("new note did not receive its attachment: %q, %v", got, err)
	}
}

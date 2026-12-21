package nativeui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestGlobalStickyInboxAndFileMenu(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	a.prepareStickyDefault()
	inbox := a.stickyPath()
	if want := filepath.Join(home, "Documents", "GoNotes", "inbox.sticky.md"); !sameSavePath(inbox, want) {
		t.Fatalf("inbox = %q, want %q (%s)", inbox, want, a.capture.pathError)
	}
	const content = "# Existing inbox\n"
	if err := os.WriteFile(inbox, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	custom := filepath.Join(root, "custom.sticky.md")
	if err := os.WriteFile(custom, []byte("# Custom\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.setWorkspace(root)
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("custom.sticky.md"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("设置为全局笔记集"); err != nil {
		t.Fatal(err)
	}
	if !sameSavePath(a.stickyPath(), custom) {
		t.Fatalf("configured path = %q", a.stickyPath())
	}
	if err := tt.Click("打开全局便签集"); err != nil {
		t.Fatal(err)
	}
	if !sameSavePath(a.path, custom) || a.root != root {
		t.Fatalf("opened path = %q, workspace = %q", a.path, a.root)
	}
	a.setDefaultSticky("")
	if !sameSavePath(a.stickyPath(), inbox) {
		t.Fatalf("reset path = %q", a.stickyPath())
	}
	if data, err := os.ReadFile(inbox); err != nil || string(data) != content {
		t.Fatalf("reset altered the inbox: %q, %v", data, err)
	}
}

func TestGlobalClippingDirectoryNavigation(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	base := t.TempDir()
	root := filepath.Join(base, "work")
	nested := filepath.Join(root, "notes", "Clippings")
	outside := filepath.Join(base, "workspace-other")
	for _, dir := range []string{nested, outside} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	a := New()
	a.setWorkspace(root)
	a.ed.SetSource("unsaved text")
	a.dirty = true
	a.showClippingDirectory(nested)
	if a.root != root || !a.expanded[nested] || !a.expanded[filepath.Dir(nested)] || a.selectedPath != nested {
		t.Fatalf("nested clips not revealed: root=%q expanded=%v selected=%q", a.root, a.expanded, a.selectedPath)
	}
	if len(a.recents) != 1 || a.recents[0].Path != root {
		t.Fatalf("expanding an existing workspace added history: %v", a.recents)
	}
	a.showClippingDirectory(root)
	if !a.expanded[nested] {
		t.Fatal("showing the current root reset its expansion state")
	}
	a.showClippingDirectory(outside)
	if a.root != outside || a.recents[0].Path != outside || a.ed.Source() != "unsaved text" || !a.dirty {
		t.Fatalf("workspace switch did not preserve the editor: root=%q history=%v", a.root, a.recents)
	}
}

func TestRecentFileAndFolderMenus(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	for i := range 8 {
		folder := filepath.Join(root, fmt.Sprintf("folder-%d", i))
		file := filepath.Join(root, fmt.Sprintf("note-%d.md", i))
		if err := os.Mkdir(folder, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("# Note\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		a.setWorkspace(folder)
		a.openPathNow(file)
	}
	if got := loadRecents(); len(got) != 12 || !slices.Equal(got, a.recents) {
		t.Fatalf("expected 6 files and 6 folders in persisted order: %v", got)
	}
	a = New()
	a.setWorkspace(root)
	if err := os.Remove(filepath.Join(root, "note-7.md")); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	if err := tt.Click("文件"); err != nil {
		t.Fatal(err)
	}
	items := tt.Menu()
	open := slices.Index(items, "打开文件…")
	if open < 1 || open+3 >= len(items) || !slices.Equal(items[open-1:open+4],
		[]string{"-", "打开文件…", "最近打开的文件", "打开文件夹…", "最近打开的文件夹"}) {
		t.Fatalf("unexpected open group: %q", items)
	}
	if err := tt.ChooseMenuItem("最近打开的文件", "note-7.md"); err == nil {
		t.Fatal("deleted file still appears in the submenu")
	}
	if err := tt.ChooseMenuItem("最近打开的文件", "folder-5"); err == nil {
		t.Fatal("folder appears in the recent files submenu")
	}
	if err := tt.ChooseMenuItem("最近打开的文件", "note-5.md"); err != nil {
		t.Fatal(err)
	}
	if a.path != filepath.Join(root, "note-5.md") || a.recents[0].Path != a.path {
		t.Fatalf("recent file did not open and move to the front: %q", a.path)
	}
	if err := tt.Click("文件"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("最近打开的文件夹", "folder-5"); err != nil {
		t.Fatal(err)
	}
	if a.root != filepath.Join(root, "folder-5") || a.recents[0].Path != a.root {
		t.Fatalf("recent folder did not open and move to the front: %q", a.root)
	}
}

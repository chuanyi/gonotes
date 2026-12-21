package nativeui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 新建文件（面板工具栏）→ 文件落盘 → 自动打开：整条链路一次走通。
func TestNewFileToolbarCreatesAndOpens(t *testing.T) {
	dir := t.TempDir()
	a := New()
	a.root = dir

	tt := ui.NewTester(a.View, 1200, 800)
	if err := tt.Click("新建文件"); err != nil {
		t.Fatalf("点击新建文件失败: %v", err)
	}

	created := filepath.Join(dir, "未命名.md")
	if _, err := os.Stat(created); err != nil {
		t.Fatalf("文件未创建: %v", err)
	}
	if a.path != created {
		t.Fatalf("新文件未自动打开: path=%q", a.path)
	}
	if a.source != "" {
		t.Fatalf("新文件应为空内容, got %q", a.source)
	}
	if a.renameOpen {
		t.Fatal("toolbar creation should not show the rename dialog")
	}

	// 再点新建文件夹
	if err := tt.Click("新建文件夹"); err != nil {
		t.Fatalf("点击新建文件夹失败: %v", err)
	}
	if info, err := os.Stat(filepath.Join(dir, "新建文件夹")); err != nil || !info.IsDir() {
		t.Fatalf("文件夹未创建: %v", err)
	}
}

func TestFolderMenuCreatesOpensAndRenamesNote(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	root := t.TempDir()
	folder := filepath.Join(root, "notes")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.setWorkspace(root)
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("notes"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("新建文件"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	created := filepath.Join(folder, "未命名.md")
	if a.path != created || !a.renameOpen || a.renamePath != created ||
		a.renameValue != "未命名" || !tt.Focused("新名称") {
		t.Fatalf("new note or rename dialog not ready: path=%q renamePath=%q name=%q open=%v", a.path, a.renamePath, a.renameValue, a.renameOpen)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("我的笔记")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	target := filepath.Join(folder, "我的笔记.md")
	if a.path != target || a.renameOpen {
		t.Fatalf("rename failed: path=%q dialog=%v error=%q", a.path, a.renameOpen, a.renameError)
	}
	if data, err := os.ReadFile(target); err != nil || len(data) != 0 {
		t.Fatalf("expected a new empty note at %q, got %q, %v", target, data, err)
	}
	if _, err := os.Stat(created); !os.IsNotExist(err) {
		t.Fatalf("unexpected original file: %v", err)
	}
}

func TestFileNameHeadingSetting(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	if a.fileNameHeading {
		t.Fatal("expected opt-in")
	}
	a.openSettings()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	for _, label := range []string{"外观与编辑", "自动填写标题开关"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if !New().fileNameHeading {
		t.Fatal("setting did not persist")
	}
	if err := tt.Click("自动填写标题开关"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if New().fileNameHeading {
		t.Fatal("setting stayed enabled")
	}
}

func TestFileNameHeadingBody(t *testing.T) {
	for _, entry := range []string{"toolbar", "folder", "palette"} {
		t.Run(entry, func(t *testing.T) {
			t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
			a := New()
			a.fileNameHeading = true
			a.setWorkspace(t.TempDir())
			tt := ui.NewTester(a.View, 1200, 800)
			tt.Frame()
			switch entry {
			case "toolbar":
				if err := tt.Click("新建文件"); err != nil {
					t.Fatal(err)
				}
			case "folder":
				a.newFileIn(a.root, true)
			case "palette":
				for _, cmd := range a.paletteCommands() {
					if cmd.id == "new-file" {
						cmd.run()
						break
					}
				}
			}
			tt.Frame()
			tt.Frame()
			if !tt.Focused("新名称") {
				t.Fatal("missing rename focus")
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Type("我的笔记.md")
			if entry == "folder" {
				// The dialog heading and the primary button share the same label.
				cancel, ok := tt.Find("取消")
				if !ok {
					t.Fatal("missing dialog buttons")
				}
				tt.ClickAt(cancel.X+cancel.W+38, cancel.Y+cancel.H/2)
			} else {
				tt.Key(0, ui.KeyEnter)
			}
			assertBodyCaret(t, tt)
			const want = "# 我的笔记\n\n"
			if data, err := os.ReadFile(filepath.Join(a.root, "我的笔记.md")); err != nil || string(data) != want || a.dirty {
				t.Fatalf("file %q, %v dirty %v", data, err, a.dirty)
			}
			if entry == "palette" {
				tt.Compose("zheng", 5)
				if !a.ed.Composing() || a.source != want {
					t.Fatal("composition changed saved heading")
				}
			}
			tt.Type("正文")
			if a.source != want+"正文" {
				t.Fatalf("got %q", a.source)
			}
		})
	}
}

func TestFileNameHeadingBoundaries(t *testing.T) {
	for _, scenario := range []string{"cancel", "unchanged", "existing", "conflict", "extension", "external", "retry"} {
		t.Run(scenario, func(t *testing.T) {
			t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
			a := New()
			dir := t.TempDir()
			a.fileNameHeading = true
			if scenario == "extension" {
				a.newKanbanIn(dir, true)
			} else {
				a.newFileIn(dir, false)
			}
			old := a.path
			want := a.source
			switch scenario {
			case "cancel":
				tt := ui.NewTester(a.View, 1200, 800)
				tt.Frame()
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
				if a.renameOpen {
					t.Fatal("still open")
				}
				a.beginRename(old)
			case "unchanged":
				a.applyRename()
				a.beginRename(old)
			case "existing":
				a.beginRename(old)
			case "external":
				want = "外部内容"
				if err := os.WriteFile(old, []byte(want), 0600); err != nil {
					t.Fatal(err)
				}
			case "conflict", "retry":
				if err := os.WriteFile(filepath.Join(dir, "重复.md"), []byte("原文"), 0600); err != nil {
					t.Fatal(err)
				}
				a.renameValue = "重复"
				a.applyRename()
				if !a.renameOpen || a.source != "" || a.path != old {
					t.Fatal("conflict mishandled")
				}
				if scenario == "conflict" {
					return
				}
				want = "# 笔记\n\n"
			}
			a.renameValue = "笔记"
			a.applyRename()
			if data, err := os.ReadFile(a.path); err != nil || string(data) != want || a.renameOpen {
				t.Fatalf("got %q want %q err %v", data, want, err)
			}
		})
	}
}

func TestFileNameHeadingLiteral(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	a.fileNameHeading = true
	a.newFileIn(t.TempDir(), false)
	const name = "周报 [第一期](链接) _重点_ & 结尾 #"
	a.renameValue = name
	a.applyRename()
	if len(a.headings) != 1 || a.headings[0].text != name {
		t.Fatalf("headings %+v source %q", a.headings, a.source)
	}
}

// Check the first rendered frame, before any typing can create a paragraph.
func assertBodyCaret(t *testing.T, tt *ui.Tester) {
	t.Helper()
	doc, ok := tt.Find("文档")
	if !ok || !tt.Focused("文档") {
		t.Fatal("editor did not receive focus")
	}
	first := tt.Image()
	first.Pix = append([]byte(nil), first.Pix...)
	tt.Advance(700 * time.Millisecond)
	tt.Frame()
	off := tt.Image()
	// A blinking vertical stroke below the heading must be present on the first frame.
	longest := 0
	for x := int(doc.X); x < int(doc.X+doc.W/2); x++ {
		run := 0
		for y := int(doc.Y + 60); y < int(doc.Y+160); y++ {
			c, bg := first.RGBAAt(x, y), off.RGBAAt(x, y)
			if int(c.B)-int(c.R) > 30 && c != bg {
				run++
				longest = max(longest, run)
			} else {
				run = 0
			}
		}
	}
	if longest < 10 {
		t.Fatalf("no blinking body caret: stroke %d, document %+v", longest, doc)
	}
}

func TestHeadingUndoAndRedo(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	for _, source := range []bool{false, true} {
		a := New()
		a.fileNameHeading = true
		a.newFileIn(t.TempDir(), false)
		a.ed.SetSourceMode(source)
		a.ed.StartWithHeading("# 周报")
		const want = "# 周报\n\n"
		if !a.ed.Undo() || a.ed.Source() != "" || !a.ed.Redo() || a.ed.Source() != want || a.ed.Caret() != len(want) {
			t.Fatalf("source mode %v: got %q at %d", source, a.ed.Source(), a.ed.Caret())
		}
	}
}

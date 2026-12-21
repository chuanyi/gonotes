package nativeui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestToastExpiresAndDeduplicates(t *testing.T) {
	a := New()
	tt := ui.NewTester(a.View, 900, 620)
	a.notice("已复制相对路径")
	a.notice("已复制相对路径")
	tt.Frame()
	count := 0
	for _, line := range tt.Texts() {
		if line == "已复制相对路径" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected a single toast, got %d: %q", count, tt.Texts())
	}
	tt.Advance(2900 * time.Millisecond)
	if !tt.HasText("已复制相对路径") {
		t.Fatal("toast disappeared before three seconds")
	}
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("已复制相对路径") {
		t.Fatal("toast remained after its timeout")
	}
}

func TestActionToastExpiresAfterFourSeconds(t *testing.T) {
	a := New()
	tt := ui.NewTester(a.View, 900, 620)
	a.enqueueToast(ui.Toast{Title: "已删除便签", Action: "撤销", OnAction: func() {}})
	tt.Frame()
	tt.Advance(3900 * time.Millisecond)
	if !tt.HasText("已删除便签") || !tt.HasText("撤销") {
		t.Fatal("action toast disappeared before four seconds")
	}
	tt.Advance(250 * time.Millisecond)
	if tt.HasText("已删除便签") {
		t.Fatal("action toast remained after its timeout")
	}
}

func TestClippingCanceledSwitchShowsSavedResult(t *testing.T) {
	_, existing := e2eWorkspace(t)
	clipped := filepath.Join(t.TempDir(), "clipped.md")
	if err := os.WriteFile(clipped, []byte("# Clipped"), 0600); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.requestOpen(existing)
	a.editDoc("# Unsaved")
	old := messageDialog
	t.Cleanup(func() { messageDialog = old })
	messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		return mygo.MessageResult{Button: 2}, nil
	}
	a.startBusy()
	a.openAfterConfirmation(clipped, nil, func() { a.fileResult("剪藏已保存", clipped) })
	tt := ui.NewTester(a.View, 900, 620)
	tt.Frame()
	if a.path != existing || a.source != "# Unsaved" || !a.dirty {
		t.Fatal("canceling the switch changed the current note")
	}
	if !tt.HasText("剪藏已保存") || !tt.HasText("在文件夹中显示") {
		t.Fatalf("the saved clipping was not reported: %q", tt.Texts())
	}
}

func TestInvalidVisualDocumentsShowSourceToast(t *testing.T) {
	tests := []struct {
		view, suffix, source string
	}{
		{"看板", ".kanban.md", "# Board\n\nNot a card\n"},
		{"脑图", ".mind.md", "# Root\n\nNot a branch\n"},
		{"幻灯片", ".slides.md", "---\nmarp: true\nheadingDivider: 1\n---\n# Slide\n"},
		{"白板", ".whiteboard.md", "# Missing format declaration\n"},
		{"便签集", ".sticky.md", "# Notes\n<!-- gonotes-sticky {} -->\n"},
	}
	for _, tc := range tests {
		t.Run(tc.view, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "invalid"+tc.suffix)
			a := New()
			a.applyOpen(path, tc.source)
			tt := ui.NewTester(a.View, 960, 620)
			tt.Frame()
			if !tt.HasText("已用源码打开" + tc.view) {
				t.Fatalf("opening did not explain the fallback: %q", tt.Texts())
			}
			a.toggleSourceMode()
			tt.Frame()
			if a.source != tc.source || !tt.HasText("无法切回"+tc.view) {
				t.Fatalf("attempted switch did not preserve and explain the invalid source: %q", tt.Texts())
			}
			if !tt.HasText("定位源码") {
				t.Fatal("format toast did not offer a source location")
			}
		})
	}
}

package nativeui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestSourceModeShortcutsSaveAndOutline(t *testing.T) {
	_, path := e2eWorkspace(t)
	original := "---\r\nkind: test\r\n---\r\n\r\n# 第一章\r\n\r\n<!-- 原文 -->\r\n\r\n## 下一章\r\n\r\n" +
		"~~~text\r\n  trailing  \r\n~~~\r\n\r\n| a\\|b | c |\r\n| -- | -- |\r\n\r\n- 要替换  \r\n\r\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.requestOpen(path)
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	revision, docID, diskVersion := a.docRevision, a.docID, a.diskVersion
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if !a.ed.SourceMode() || len(a.headings) != 2 {
		t.Fatalf("source shortcut or outline failed: source=%v, headings=%+v", a.ed.SourceMode(), a.headings)
	}
	tt.KeyRepeat(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if !a.ed.SourceMode() {
		t.Fatal("holding the shortcut toggled the mode more than once")
	}
	if a.docRevision != revision || a.docID != docID || a.diskVersion != diskVersion || a.dirty || a.diskSource() != original {
		t.Fatalf("switch modified the document: %q", a.diskSource())
	}

	a.showPanel(panelOutline)
	tt.Frame()
	if err := tt.Click("下一章"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.ed.Caret(); got != strings.Index(a.source, "下一章") {
		t.Fatalf("outline caret = %d", got)
	}

	a.query, a.replaceWith = "要替换", "已替换"
	a.refreshSearch()
	a.goToHit(0)
	if got := a.ed.SelectedText(); got != "要替换" {
		t.Fatalf("selected search hit = %q", got)
	}
	a.replaceHit()
	want := strings.Replace(original, "要替换", "已替换", 1)
	a.save()
	if got := waitFileContains(t, path, "已替换"); got != want || a.dirty {
		t.Fatalf("save lost source formatting: %q", got)
	}

	a.openCommandPalette()
	a.cmdValue = "源码"
	a.applyCommandPalette()
	tt.Frame()
	if a.ed.SourceMode() || a.dirty || a.diskSource() != want {
		t.Fatal("returning to rich mode changed saved state")
	}
	if err := tt.Click("进入源码编辑模式"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.ed.SourceMode() {
		t.Fatal("header could not reenter source mode")
	}

	target := filepath.Join(t.TempDir(), "另存.md")
	oldSave := saveDialog
	t.Cleanup(func() { saveDialog = oldSave })
	saveDialog = func(mygo.SaveDialogOptions) (string, error) { return target, nil }
	a.ed.InsertAtCaret("源代码输入")
	a.saveAs()
	deadline := time.Now().Add(3 * time.Second)
	for {
		var ready bool
		a.onMain(func() { ready = !a.busy && a.path == target })
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("Save As did not complete")
		}
		time.Sleep(time.Millisecond)
	}
	if got := waitFileContains(t, target, "源代码输入"); got != a.diskSource() || !a.ed.SourceMode() {
		t.Fatalf("Save As did not preserve current document: %q", got)
	}

	a.ed.InsertAtCaret("草稿")
	external := "外部版本\r\n"
	if err := os.WriteFile(target, []byte(external), 0o600); err != nil {
		t.Fatal(err)
	}
	a.save()
	if got := waitFileContains(t, target, "外部版本"); got != external || !a.dirty {
		t.Fatal("external version or draft lost")
	}
	if err := a.noteSnapshot().saveTo(target); !errors.Is(err, errFileChanged) {
		t.Fatalf("Save As over externally changed file: %v", err)
	}

	oldMessage := messageDialog
	t.Cleanup(func() { messageDialog = oldMessage })
	prompted := false
	messageDialog = func(mygo.MessageOptions) (mygo.MessageResult, error) {
		prompted = true
		return mygo.MessageResult{Button: 2}, nil
	}
	a.startBusy()
	a.openAfterConfirmation(path, nil, nil)
	if !prompted || !a.dirty || a.path != target || !a.ed.SourceMode() || !strings.Contains(a.source, "草稿") {
		t.Fatal("canceling the open did not preserve the source-mode draft")
	}
}

func TestSourceModeOnlyAppliesToMarkdown(t *testing.T) {
	a := New()
	a.toggleSourceMode()
	a.applyOpen(filepath.Join(t.TempDir(), "main.go"), "package main\n")
	a.toggleSourceMode()
	if a.ed.SourceMode() || a.ed.Options().Code == "" {
		t.Fatal("opening a code file did not switch back to the existing code view")
	}
	a.openCommandPalette()
	a.cmdValue = "源码"
	if len(a.paletteCandidates()) != 0 {
		t.Fatal("code file exposed a Markdown source-mode command")
	}
}

func TestSourceModeButtonDefersDuringComposition(t *testing.T) {
	a := New()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	a.toggleSourceMode()
	tt.Frame()
	a.ed.SetMarkedText(nil, "中文", ui.TextInputRange{Start: 2, End: 2})
	tt.Frame()
	if err := tt.Click("退出源码编辑模式"); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.ed.MarkedRange(); !ok || !a.ed.SourceMode() || a.dirty {
		t.Fatal("mode button changed or committed the active composition")
	}
	a.ed.ReplaceText(nil, "中文")
	tt.Frame()
	if a.ed.SourceMode() || a.source != "中文" || !a.dirty {
		t.Fatalf("mode button did not switch after commit: source=%q mode=%v", a.source, a.ed.SourceMode())
	}
}

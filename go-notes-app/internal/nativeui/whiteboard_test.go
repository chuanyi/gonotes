package nativeui

import (
	"bytes"
	"errors"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/whiteboard"
	"go-notes-app/internal/whiteboard/godraw/geo"
)

func openTestWhiteboard(t *testing.T, source string) (*App, *ui.Tester, string) {
	t.Helper()
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "Test.WHITEBOARD.md")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	a := New()
	if !a.openPathNow(path) {
		t.Fatal("could not open whiteboard")
	}
	t.Cleanup(func() { a.onMain(a.settleVisualSave) })
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	tt.Frame()
	return a, tt, path
}

func whiteboardSample(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../whiteboard/testdata/release-v2.whiteboard.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestWhiteboardImageAttachments(t *testing.T) {
	png := stickyClipboardImage(t, color.RGBA{R: 13, G: 147, B: 160, A: 255})
	imageBytes, err := png.Read(transfer.PNG)
	if err != nil {
		t.Fatal(err)
	}
	checkAsset := func(t *testing.T, source, path string) {
		t.Helper()
		files, err := os.ReadDir(filepath.Join(filepath.Dir(path), "assets"))
		if err != nil || len(files) != 1 {
			t.Fatalf("expected one image beside the board: %v, %v", files, err)
		}
		ref := "assets/" + files[0].Name()
		if !strings.Contains(source, ref) || strings.Contains(source, "data:image/") {
			t.Fatalf("expected a relative attachment in %s", path)
		}
		data, err := whiteboard.ReadAttachment(path, "", ref)
		if err != nil || !bytes.Equal(data, imageBytes) {
			t.Fatalf("attachment data was not readable: %v", err)
		}
	}
	original := whiteboardSample(t)
	t.Run("paste and save", func(t *testing.T) {
		a, tt, path := openTestWhiteboard(t, original)
		tt.SetClipboardData(png)
		tt.Key(ui.Cmd, ui.KeyV)
		tt.Frame()
		checkAsset(t, a.source, path)
		tt.Key(ui.Cmd, ui.KeyC)
		copied := tt.ClipboardData()
		tt.Key(ui.Cmd, ui.KeyZ)
		if a.source != original {
			t.Fatal("undo did not remove the image reference")
		}
		tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		a.flushVisualSave()
		saved, err := os.ReadFile(path)
		if err != nil || string(saved) != a.source {
			t.Fatalf("whiteboard did not save the image reference: %v", err)
		}
		checkAsset(t, string(saved), path)
		b, other, target := openTestWhiteboard(t, original)
		other.SetClipboardData(copied)
		other.Key(ui.Cmd, ui.KeyV)
		checkAsset(t, b.source, target)

		newPath := filepath.Join(t.TempDir(), filepath.Base(target))
		if _, _, err := b.noteSnapshot().saveWithImages(newPath); err != nil {
			t.Fatal(err)
		}
		checkAsset(t, b.source, newPath)
	})
	t.Run("drag and move", func(t *testing.T) {
		a, tt, path := openTestWhiteboard(t, original)
		canvas, ok := tt.Find("画布")
		if !ok {
			t.Fatal("whiteboard canvas is missing")
		}
		imagePath := filepath.Join(t.TempDir(), "image.png")
		if err := os.WriteFile(imagePath, imageBytes, 0o600); err != nil {
			t.Fatal(err)
		}
		a.whiteboardDrop(&mygo.FileDropEvent{
			Paths: []string{imagePath}, X: int(canvas.X + canvas.W/2), Y: int(canvas.Y + canvas.H/2),
		})
		source := waitFileContains(t, path, whiteboardImagePrefix)
		checkAsset(t, source, path)
		root := filepath.Dir(path)
		into := filepath.Join(root, "moved")
		if err := os.Mkdir(into, 0o700); err != nil {
			t.Fatal(err)
		}
		a.setWorkspace(root)
		if err := a.applyTreeMove(treeMove{path, into}); err != nil {
			t.Fatal(err)
		}
		moved := filepath.Join(into, filepath.Base(path))
		if !sameSavePath(a.path, moved) {
			t.Fatalf("the open board did not follow the move: %s", a.path)
		}
		checkAsset(t, source, moved)
	})
}

func TestWhiteboardDragSourceAndSharedHistory(t *testing.T) {
	original := whiteboardSample(t)
	a, tt, path := openTestWhiteboard(t, strings.ReplaceAll(original, "\n", "\r\n"))
	canvas, ok := tt.Find("画布")
	if !a.whiteboardVisible() || !ok || canvas.W < 400 || canvas.H < 400 {
		t.Fatalf("whiteboard canvas did not fill its editor pane: %+v", canvas)
	}
	ed := a.whiteboard.canvas.Editor()
	p := ed.ToScreen(geo.V(120, 75))
	x, y := canvas.X+float32(p.X), canvas.Y+float32(p.Y)
	tt.Press(x, y)
	tt.Move(x+38, y+100)
	if a.source != original {
		t.Fatal("an active drag rewrote Markdown")
	}
	tt.Release(x+38, y+100)
	tt.Frame()
	moved := a.source
	if moved == original || !strings.Contains(moved, "- at: 38,100") || !a.ed.CanUndo() || ed.CanUndo() {
		t.Fatal("the committed drag did not enter the Markdown history only")
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	if a.whiteboardVisible() || !a.ed.SourceMode() {
		t.Fatal("did not switch to source")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if a.source != original {
		t.Fatal("source Undo did not revert the canvas operation")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if a.source != moved {
		t.Fatal("source Redo did not restore the canvas operation")
	}
	revised := strings.Replace(moved, "提交评审", "批准后提交", 1)
	a.editDoc(revised)
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if !a.whiteboardVisible() || !strings.HasPrefix(a.whiteboard.canvas.Editor().Doc.Shapes["shape:review"].Text, "批准后提交") {
		t.Fatal("source change did not reload the canvas")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if a.source != moved || !strings.HasPrefix(a.whiteboard.canvas.Editor().Doc.Shapes["shape:review"].Text, "提交评审") {
		t.Fatal("canvas Undo did not revert the source operation")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if a.source != revised {
		t.Fatal("canvas Redo did not restore the source operation")
	}
	a.flushVisualSave()
	actual, err := os.ReadFile(path)
	if err != nil || string(actual) != strings.ReplaceAll(revised, "\n", "\r\n") {
		t.Fatalf("save did not preserve the Markdown and its line endings: %v", err)
	}
	if !a.openPathNow(path) || !a.whiteboardVisible() || a.source != revised {
		t.Fatal("reopen lost the whiteboard")
	}
}

func TestWhiteboardValidationAndFileLifecycle(t *testing.T) {
	original := whiteboardSample(t)
	a, tt, path := openTestWhiteboard(t, original)
	if got := markdownExtension(path); got != ".WHITEBOARD.md" {
		t.Fatalf("rename suffix is %q", got)
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	bad := strings.Replace(original, "- at: 0,0", "- at: NaN,0", 1)
	a.editDoc(bad)
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if a.whiteboardVisible() || a.whiteboard.problem == nil ||
		!strings.Contains(a.whiteboard.problem.Error(), "comma-separated") ||
		!strings.HasPrefix(a.source[a.ed.Caret():], "### box @review") {
		t.Fatalf("invalid whiteboard did not keep the source and point at its object: %v, %d", a.whiteboard.problem, a.ed.Caret())
	}
	a.editDoc(original)
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if !a.whiteboardVisible() {
		t.Fatal("valid source did not reopen the canvas")
	}

	external := original + "\n外部编辑\n"
	if err := os.WriteFile(path, []byte(external), 0o600); err != nil {
		t.Fatal(err)
	}
	e := a.whiteboard.canvas.Editor()
	e.Select("shape:review")
	e.Nudge(geo.V(16, 24))
	a.flushVisualSave()
	if !errors.Is(a.visualSaveError, errFileChanged) || !a.dirty || a.source == original {
		t.Fatal("the save conflict did not retain the edited whiteboard")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != external {
		t.Fatal("whiteboard save overwrote an external change")
	}

	b := New()
	dir := t.TempDir()
	b.setWorkspace(dir)
	b.newWhiteboardIn(dir, false)
	if !b.whiteboardVisible() || filepath.Base(b.path) != "新建白板.whiteboard.md" || !strings.Contains(b.source, "第 1 页") || !strings.HasPrefix(b.source, "<!-- whiteboard:2 -->") {
		t.Fatalf("new whiteboard did not open: %q, %v", b.path, b.whiteboard.problem)
	}
	board := b.whiteboard.canvas
	moved := filepath.Join(dir, "移动后的白板.whiteboard.md")
	b.followRenamedPath(b.path, moved)
	if b.path != moved || b.whiteboard.canvas != board {
		t.Fatal("rename did not keep the active board")
	}
}

func TestWhiteboardShortcutsStayInCanvas(t *testing.T) {
	a, tt, _ := openTestWhiteboard(t, whiteboardSample(t))
	canvas := a.whiteboard.canvas
	a.openCommandPalette()
	tt.Frame()
	tt.Key(0, ui.KeyD)
	tt.Frame()
	if canvas.Editor().Tool != "select" {
		t.Fatal("typing outside the whiteboard changed its tool")
	}
}

func TestWhiteboardCompositionAndNarrowControls(t *testing.T) {
	a, _, _ := openTestWhiteboard(t, whiteboardSample(t))
	tt := ui.NewTester(a.View, 760, 620)
	tt.Frame()
	tt.Frame()
	draw, ok := tt.Find("画笔 — D")
	zoom, zoomOK := tt.Find("缩放")
	if !ok || !zoomOK || zoom.Y+zoom.H >= draw.Y {
		t.Fatalf("narrow layout overlaps zoom and tools: draw=%+v zoom=%+v", draw, zoom)
	}
	if err := tt.Click("样式"); err != nil {
		t.Fatal("narrow whiteboard has no style menu", err)
	}
	if _, visible := tt.Find("不透明度"); !visible {
		t.Fatal("the narrow style menu did not show the drawing controls")
	}
	if err := tt.Click("样式"); err != nil {
		t.Fatal(err)
	}
	e := a.whiteboard.canvas.Editor()
	e.StartEditing("shape:review")
	tt.Frame()
	tt.Compose("shen", 4)
	tt.Frame()
	if !a.whiteboard.canvas.Composing() {
		t.Fatal("whiteboard did not see the active composition")
	}
	if err := tt.Click("查看白板源码"); err != nil {
		t.Fatal(err)
	}
	if !a.whiteboardVisible() || !a.whiteboard.pendingToggle {
		t.Fatal("switching interrupted incomplete input")
	}
	tt.Type("审核")
	tt.Frame()
	tt.Frame()
	if a.whiteboardVisible() || !strings.Contains(a.source, "审核") {
		t.Fatal("composition did not commit before switching to source")
	}
}

func TestWhiteboardLinksAndSearchUseTheSourceBuffer(t *testing.T) {
	a, tt, path := openTestWhiteboard(t, whiteboardSample(t))
	note := filepath.Join(filepath.Dir(path), "index.md")
	if err := os.WriteFile(note, []byte("# 索引\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	host := a.whiteboard.host
	oldDrawing := a.whiteboard.canvas.Editor().Doc.Snapshot()
	if !a.openPathNow(note) {
		t.Fatal("could not switch to an ordinary note")
	}
	host.Changed(oldDrawing)
	if a.whiteboard.canvas != nil || a.ed.SourceMode() || a.source != "# 索引\n" {
		t.Fatal("ordinary note retained whiteboard state")
	}
	a.openLink(filepath.Base(path))
	tt.Frame()
	if !a.whiteboardVisible() || a.path != path {
		t.Fatal("Markdown relative link did not open the whiteboard")
	}
	a.query, a.replaceWith = "提交评审", "检查并评审"
	a.replaceAllHits()
	tt.Frame()
	if a.whiteboardVisible() || !strings.Contains(a.source, "检查并评审") {
		t.Fatal("replace from the canvas did not show the updated source")
	}
	a.toggleWhiteboardSource()
	if !a.whiteboardVisible() ||
		!strings.Contains(a.whiteboard.canvas.Editor().Doc.Shapes["shape:review"].Text, "检查并评审") {
		t.Fatal("canvas did not display the replacement")
	}
}

// Exercise v2 through the production canvas, source editor, history and save.
func TestWhiteboardV2DragAndSource(t *testing.T) {
	original := whiteboardSample(t)
	a, tt, path := openTestWhiteboard(t, original)
	canvas, ok := tt.Find("画布")
	if !a.whiteboardVisible() || !ok {
		t.Fatal("v2 did not open on the canvas")
	}
	ed := a.whiteboard.canvas.Editor()
	review := ed.Doc.Shapes["shape:review"]
	edge := ed.Doc.Shapes["shape:approval"]
	rawBefore := ed.PageMat(edge.ID).Apply(ed.Arrow(edge).RawStart)
	p := ed.ToScreen(geo.V(120, 75))
	x, y := canvas.X+float32(p.X), canvas.Y+float32(p.Y)
	tt.Press(x, y)
	tt.Move(x+38, y+100)
	tt.Release(x+38, y+100)
	tt.Frame()
	moved := a.source
	if moved == original ||
		strings.Replace(moved, "- at: 38,100", "- at: 0,0", 1) != original {
		t.Fatalf("v2 drag did not make a local Markdown edit:\n%s", moved)
	}
	review = ed.Doc.Shapes["shape:review"]
	rawAfter := ed.PageMat(edge.ID).Apply(ed.Arrow(edge).RawStart)
	if rawAfter.Sub(rawBefore).Dist(geo.V(review.X, review.Y)) > 0.001 {
		t.Fatal("attached arrow did not follow the box")
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Key(ui.Cmd, ui.KeyZ)
	if a.source != original {
		t.Fatal("source undo did not restore the prior Markdown")
	}
	a.editDoc(strings.Replace(moved, "- at: 38,100", "- at: NaN,100", 1))
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if a.whiteboardVisible() || a.whiteboard.problem == nil ||
		!strings.Contains(a.whiteboard.problem.Error(), "comma-separated") {
		t.Fatalf("invalid v2 source did not keep the source open: %v", a.whiteboard.problem)
	}
	a.editDoc(strings.Replace(moved, "提交评审", "批准后提交", 1))
	tt.Key(ui.Cmd, ui.KeySlash)
	tt.Frame()
	if !a.whiteboardVisible() || !strings.HasPrefix(a.whiteboard.canvas.Editor().Doc.Shapes["shape:review"].Text, "批准后提交") {
		t.Fatal("source edit did not update the v2 canvas")
	}
	a.flushVisualSave()
	onDisk, err := os.ReadFile(path)
	if err != nil || string(onDisk) != a.source {
		t.Fatalf("v2 was not saved: %v", err)
	}
}

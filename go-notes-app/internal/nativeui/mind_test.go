package nativeui

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"go-notes-app/internal/mindmap"
)

func openTestMind(t *testing.T, source string) (*App, string, *ui.Tester) {
	t.Helper()
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "Plan.MIND.md")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	a := New()
	if !a.openPathNow(path) {
		t.Fatal("could not open mind map")
	}
	t.Cleanup(func() { a.onMain(a.settleVisualSave) })
	tt := ui.NewTester(a.View, 1150, 690)
	tt.Frame()
	return a, path, tt
}

func mindTestPoint(t *testing.T, a *App, tt *ui.Tester, id int) (float32, float32) {
	t.Helper()
	canvas, ok := tt.Find("脑图画布")
	if !ok || a.mind.layout == nil {
		t.Fatal("mind canvas missing")
	}
	r := a.mind.screen(a.mind.layout.nodes[id].rect)
	return canvas.X + r.X + r.W/2, canvas.Y + r.Y + r.H/2
}

func TestMindKeyboardSourceUndoAndSave(t *testing.T) {
	a, path, tt := openTestMind(t, "# 计划\r\n")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if a.mind.draft == nil {
		t.Fatalf("Tab did not start a child draft: %v", tt.Texts())
	}
	tt.Compose("xiang", 5)
	tt.Key(0, ui.KeyEnter)
	if a.mind.draft == nil || a.source != "# 计划\n" {
		t.Fatal("IME composition submitted a draft")
	}
	tt.Type("想法")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.mind.draft != nil || a.source != "# 计划\n- 想法\n" || a.mind.selected != 1 {
		t.Fatalf("child commit: draft=%+v source=%q selected=%d", a.mind.draft, a.source, a.mind.selected)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Type("下一步")
	tt.Key(0, ui.KeyEnter)
	before := "# 计划\n- 想法\n- 下一步\n"
	if a.source != before {
		t.Fatalf("sibling commit: %q", a.source)
	}
	tt.Key(ui.Cmd, ui.KeySlash)
	if !a.mind.source || a.ed.Caret() != len("# 计划\n- 想法\n- ") {
		t.Fatalf("source focus: source=%v caret=%d", a.mind.source, a.ed.Caret())
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if a.source != "# 计划\n- 想法\n" {
		t.Fatalf("source undo: %q", a.source)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tt.Key(ui.Cmd, ui.KeySlash)
	if a.mind.source || a.source != before || len(a.headings) != 3 {
		t.Fatalf("redo and return: source=%v text=%q outline=%v", a.mind.source, a.source, a.headings)
	}
	a.flushVisualSave()
	if raw, err := os.ReadFile(path); err != nil || string(raw) != "# 计划\r\n- 想法\r\n- 下一步\r\n" {
		t.Fatalf("save: %q %v", raw, err)
	}
	b := New()
	if !b.openPathNow(path) || !b.mindVisible() || b.source != before {
		t.Fatal("reopen lost the saved map")
	}
}

func TestMindDragFoldSearchAndSourceFallback(t *testing.T) {
	const original = "# Root\n- Alpha\n  - 中文查找\n- Beta\n"
	a, _, tt := openTestMind(t, original)
	sx, sy := mindTestPoint(t, a, tt, 1)
	tx, ty := mindTestPoint(t, a, tt, 3)
	tt.Press(sx, sy)
	tt.Move(tx, ty)
	tt.Release(tx, ty)
	tt.Frame()
	const moved = "# Root\n- Beta\n  - Alpha\n    - 中文查找\n"
	if a.source != moved {
		t.Fatalf("move branch: %q, viewport=%+v", a.source, a.mind)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if a.source != original {
		t.Fatalf("undo branch as a unit: %q", a.source)
	}
	a.selectMind(a.mind.tree, 1, true)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !a.mind.isFolded(a.mind.tree, 1) || len(a.mind.layout.visible) != 3 {
		t.Fatal("fold did not hide descendant")
	}
	a.showPanel(panelSearch)
	a.query = "中文"
	tt.Frame()
	a.goToHit(0)
	tt.Frame()
	if a.mind.isFolded(a.mind.tree, 1) || a.mind.match != 2 || a.mind.selected != 2 {
		t.Fatal("search did not reveal folded match")
	}
	if err := tt.Click("在源码中查看"); err != nil {
		t.Fatal(err)
	}
	if !a.mind.source || a.ed.SelectedText() != "中文" {
		t.Fatal("source selection did not match")
	}
	a.editDoc("# Root\n    - 跳级\n")
	tt.Key(ui.Cmd, ui.KeySlash)
	if !a.mind.source || !tt.HasText("第 2 行：主题缩进跨过了上一级") {
		t.Fatalf("missing format error: %q", tt.Texts())
	}
	a.editDoc(original)
	tt.Key(ui.Cmd, ui.KeySlash)
	if a.mind.source {
		t.Fatal("valid source did not return to map")
	}
}

func TestMindSourceValidationWaitsAndRevealsError(t *testing.T) {
	const prefix = "# 中文中心\n- 第一层\n"
	a, _, tt := openTestMind(t, prefix)
	tt.Key(ui.Cmd, ui.KeySlash)
	validated := a.mind.revision
	a.ed.Select(len(prefix), len(prefix))
	tt.Type("    - 尚未完成")
	tt.Frame()
	const message = "第 3 行：主题缩进跨过了上一级"
	if tt.HasText(message) || a.mind.revision != validated {
		t.Fatal("source typing triggered strict validation")
	}
	a.ed.Select(0, 0)
	tt.Key(ui.Cmd, ui.KeySlash)
	if !a.mind.source || !tt.HasText(message) || a.ed.Caret() != len(prefix) {
		t.Fatalf("failed validation should show the first bad line and put the caret there: caret=%d texts=%v", a.ed.Caret(), tt.Texts())
	}
	failedRevision := a.mind.revision
	tt.Type(" ")
	if tt.HasText(message) || a.mind.revision != failedRevision {
		t.Fatal("editing after a failed switch left a stale format warning or validated again")
	}
	a.editDoc(prefix + "- 修好了\n")
	tt.Key(ui.Cmd, ui.KeySlash)
	if a.mind.source || len(a.headings) != 3 {
		t.Fatal("valid source did not restore the map and outline")
	}
}

func TestMindZoomShapesVisibleLabelsAtTheirDisplayedSize(t *testing.T) {
	a, _, tt := openTestMind(t, "# 缩放清晰度\n- 中文与 **Latin**\n")
	v := &a.mind
	layout := v.layout
	root := &layout.nodes[0]
	base := root.text
	_, h := base.Size()
	v.zoomAt(v.panX, v.panY, 10)
	tt.Frame()
	if v.layout != layout || root.textZoom != mindMaxZoom || root.text == base {
		t.Fatalf("zoom should reuse node geometry and shape new text at the displayed size: %g", root.textZoom)
	}
	_, enlarged := root.text.Size()
	if enlarged < 2.5*h {
		t.Fatalf("the shaped text stayed small: before=%g after=%g", h, enlarged)
	}
	v.zoomAt(v.panX, v.panY, 0.01)
	tt.Frame()
	_, reduced := root.text.Size()
	if root.textZoom != mindMinZoom || reduced >= h {
		t.Fatalf("zooming out did not shape smaller glyphs: zoom=%g height=%g", root.textZoom, reduced)
	}
}

func TestMindMultilineTopicRoundTrip(t *testing.T) {
	a, path, tt := openTestMind(t, "# 中心\n")
	tt.Key(0, ui.KeyTab)
	tt.Type("第一行")
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Type("**第二行**")
	tt.Frame()
	if d := a.mind.draft; d == nil || d.value != "第一行\n**第二行**" || d.size.Y < 45 {
		t.Fatalf("multiline draft: %+v", d)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	const source = "# 中心\n- 第一行<br>**第二行**\n"
	if a.source != source || len(a.mind.layout.nodes[1].text.Lines()) != 2 {
		t.Fatalf("saved/plotted multiline node: %q", a.source)
	}
	if a.headings[1].text != "第一行 第二行" {
		t.Fatalf("unexpected outline label: %q", a.headings[1].text)
	}
	tt.Key(0, ui.KeyF2)
	if d := a.mind.draft; d == nil || d.value != "第一行\n**第二行**" {
		t.Fatalf("round-trip draft: %+v", d)
	}
	tt.Key(0, ui.KeyEscape)
	a.flushVisualSave()
	if raw, err := os.ReadFile(path); err != nil || string(raw) != source {
		t.Fatalf("multiline disk source: %q, %v", raw, err)
	}
	if got := mindEditTitle("`literal<br>`<BR />后一行", "\n"); got != "`literal<br>`\n后一行" {
		t.Fatalf("inline code or source break changed unexpectedly: %q", got)
	}
}

func TestMindBilateralLayoutAndPersistentFolds(t *testing.T) {
	const original = "# 中心\n- 右侧\n  - 子节点\n    - 孙节点\n- 左侧\n  - 左侧子节点\n- 右下\n"
	a, path, tt := openTestMind(t, original)
	if err := tt.Click("切换布局"); err != nil {
		t.Fatal(err)
	}
	layout := a.mind.layout
	if !strings.Contains(a.source, "<!-- mind: layout=bilateral -->") ||
		layout.nodes[1].rect.X >= layout.nodes[0].rect.X || layout.nodes[4].rect.X >= layout.nodes[0].rect.X ||
		layout.nodes[5].rect.X >= layout.nodes[4].rect.X || layout.nodes[6].rect.X <= layout.nodes[0].rect.X {
		t.Fatalf("bilateral geometry or source incorrect: %q", a.source)
	}
	tt.Key(0, ui.KeyLeft)
	if a.mind.selected != 1 {
		t.Fatalf("Left should choose the left branch, got %d", a.mind.selected)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	if !a.mind.isFolded(a.mind.tree, 0) || !strings.Contains(a.source, "root=collapsed -->") {
		t.Fatalf("root collapse was not saved alongside the layout: %q", a.source)
	}
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeySpace)
	if !a.mind.isFolded(a.mind.tree, 1) || a.mind.layout.nodes[1].foldLabel != "1" ||
		!strings.Contains(a.source, "\n+ 右侧\n") {
		t.Fatalf("branch collapse did not switch the marker: %q", a.source)
	}
	a.flushVisualSave()
	b := New()
	if !b.openPathNow(path) || b.mind.tree == nil || !b.mind.isFolded(b.mind.tree, 1) || b.mind.tree.Layout != mindmap.Bilateral {
		t.Fatal("reopen did not restore fold and layout")
	}
	if !a.revealMind(a.mind.tree.Nodes[3].TextStart, true) || a.mind.isFolded(a.mind.tree, 1) ||
		!strings.Contains(a.source, "\n+ 右侧\n") {
		t.Fatal("search reveal should leave the saved fold unchanged")
	}
	tt.Frame()
	a.selectMind(a.mind.tree, 1, true)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeySpace)
	if !strings.Contains(a.source, "\n- 右侧\n") {
		t.Fatalf("explicit expansion did not restore the open marker: %q", a.source)
	}
	if err := tt.Click("切换布局"); err != nil {
		t.Fatal(err)
	}
	if a.source != original || a.mind.layout.nodes[4].rect.X <= a.mind.layout.nodes[0].rect.X {
		t.Fatalf("tree layout did not restore the old format or geometry: %q", a.source)
	}
}

func TestMindBilateralOrderAndAlignmentAfterDrag(t *testing.T) {
	const original = "# 中心\n<!-- mind: layout=bilateral -->\n- 一<br>较长的第二行\n- 二\n- 三\n- 四\n"
	a, _, tt := openTestMind(t, original)
	v := &a.mind
	nodes := v.layout.nodes
	if !nodes[1].left || !nodes[2].left || nodes[3].left || nodes[4].left ||
		nodes[1].rect.Y >= nodes[2].rect.Y || nodes[3].rect.Y >= nodes[4].rect.Y {
		t.Fatal("branches should be split into two consecutive groups, each ordered top to bottom")
	}
	lines := nodes[1].text.Lines()
	if len(lines) != 2 || lines[0].Rect.X <= lines[1].Rect.X ||
		math.Abs(float64(lines[0].Rect.X+lines[0].Rect.W-lines[1].Rect.X-lines[1].Rect.W)) > 0.1 {
		t.Fatalf("the two lines of the left topic should share their right edge: %+v", lines)
	}
	canvas, _ := tt.Find("脑图画布")
	for _, id := range []int{1, 3} {
		g := nodes[id]
		r := v.screen(g.rect)
		x := r.X + 5*v.zoom
		if g.left {
			x = r.X + r.W - 5*v.zoom
		}
		if c := tt.Image().RGBAAt(int(canvas.X+x), int(canvas.Y+r.Y+r.H/2)); c.R != mindColors[g.branch].R ||
			c.G != mindColors[g.branch].G || c.B != mindColors[g.branch].B {
			t.Fatalf("topic %d has no color bar on the parent-facing edge: %v", id, c)
		}
	}

	fromX, fromY := mindTestPoint(t, a, tt, 4)
	toX, toY := mindTestPoint(t, a, tt, 1)
	toY -= v.screen(nodes[1].rect).H * 0.4
	tt.Press(fromX, fromY)
	tt.Move(toX, toY)
	tt.Release(toX, toY)
	tt.Frame()
	const moved = "# 中心\n<!-- mind: layout=bilateral -->\n- 四\n- 一<br>较长的第二行\n- 二\n- 三\n"
	if a.source != moved || !v.layout.nodes[1].left || !v.layout.nodes[2].left || v.layout.nodes[3].left {
		t.Fatalf("dragging across the root should reassign sides from the new source order: %q", a.source)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	if a.mind.selected != 3 {
		t.Fatalf("Right should select the first topic on the right: got %d", a.mind.selected)
	}
}

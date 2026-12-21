package nativeui

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSidebarFoldHasOneContinuousPath(t *testing.T) {
	a := New()
	a.panelWidth = 360
	tt := ui.NewTester(a.View, 1200, 800)
	tt.SetTitleBar(ui.TitleBar{Height: 60, Left: 86, Bottom: 37})
	tt.Frame()
	a.collapsePanel()
	tt.Frame()
	for frame := 0; frame < 24; frame++ {
		tt.Advance(10 * time.Millisecond)
		card, ok := tt.Find("编辑器")
		want := canvasPadding + a.panelWidth*a.sidebarProgress
		if !ok || math.Abs(float64(card.X-want)) > 0.6 {
			t.Fatalf("frame %d: editor starts at %.2f, want %.2f", frame, card.X, want)
		}
		for _, label := range []string{"调整侧栏宽度", "文件面板", "关于"} {
			if _, ok := tt.Find(label); ok {
				t.Fatalf("%q remains visible during collapse", label)
			}
		}
	}
	if title, ok := tt.Find("未命名"); !ok || title.X < 86 {
		t.Fatalf("title does not clear the window controls: %+v", title)
	}
}

func TestSidebarDividerMovesBothPanes(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	const width = 720
	tt := ui.NewTester(a.View, width, 480)
	tt.Frame()
	edge, ok := tt.Find("调整侧栏宽度")
	if !ok {
		t.Fatal("no divider")
	}
	x, y := edge.X+edge.W/2, edge.Y+100
	tt.Press(x, y)
	tt.Frame()
	for _, delta := range []float32{35, 50, 90, 180, 45} {
		tt.Move(x+delta, y)
		tt.Frame()
		want := min(panelDefaultWidth+delta, width-cardMinWidth-2*canvasPadding)
		edge, edgeOK := tt.Find("调整侧栏宽度")
		card, cardOK := tt.Find("编辑器")
		if !edgeOK || !cardOK || edge.X != want || a.panelW != want ||
			card.X != want+canvasPadding || card.W != width-want-2*canvasPadding {
			t.Fatalf("drag %.0f: divider %+v, sidebar %.0f, editor %+v, want sidebar %.0f", delta, edge, a.panelW, card, want)
		}
	}
	if got := New().panelWidth; got != panelDefaultWidth {
		t.Fatalf("width persisted before release: %.0f", got)
	}
	tt.Release(x+45, y)
	tt.Frame()
	if got := New().panelWidth; got != panelDefaultWidth+45 {
		t.Fatalf("width was not persisted after release: %.0f", got)
	}
	edge, _ = tt.Find("调整侧栏宽度")
	x = edge.X + edge.W/2
	tt.Advance(time.Second)
	tt.ClickAt(x, y)
	tt.ClickAt(x, y)
	tt.Frame()
	if a.panelWidth != panelDefaultWidth || New().panelWidth != panelDefaultWidth {
		t.Fatalf("double-click did not restore the default width: %.0f", a.panelWidth)
	}
}

func TestPanelDragResizesAndFolds(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	a.loadDoc("# 标题\n\n正文")
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	tt.Frame()
	if !a.panelOpen {
		t.Fatal("panel starts closed")
	}
	r, ok := tt.Find("调整侧栏宽度")
	if !ok || r.W == 0 {
		t.Fatalf("the resize handle is not on screen: %+v", r)
	}
	x, y := r.X+r.W/2, r.Y+40

	// A drag left past the fold: the width clamps at the minimum while the
	// pointer holds, and releasing folds the panel away.
	tt.Press(x, y)
	tt.Frame()
	tt.Move(x-160, y)
	tt.Frame()
	if a.panelWidth != panelMinWidth {
		t.Fatalf("width = %.0f, want the minimum %.0f", a.panelWidth, panelMinWidth)
	}
	tt.Release(x-160, y)
	tt.Frame()
	if a.panelOpen {
		t.Fatal("a drag past the fold kept the panel open")
	}

	// A drag inside the bounds only moves the edge, and the panel stays.
	a2 := New()
	tt2 := ui.NewTester(a2.View, 1200, 800)
	tt2.Frame()
	r2, ok := tt2.Find("调整侧栏宽度")
	if !ok || r2.W == 0 {
		t.Fatalf("the resize handle is not on screen: %+v", r2)
	}
	x, y = r2.X+r2.W/2, r2.Y+40
	tt2.Press(x, y)
	tt2.Frame()
	tt2.Move(x-20, y)
	tt2.Frame()
	tt2.Release(x-20, y)
	tt2.Frame()
	if !a2.panelOpen {
		t.Fatal("a small drag folded the panel")
	}
	if w := a2.panelWidth; w != panelDefaultWidth-20 {
		t.Fatalf("width = %.0f, want %.0f", w, panelDefaultWidth-20)
	}
}

// TestDragFoldedPanelReopensAtTheWidthYouLeftIt 拖过阈值折叠面板，重新打开
// 时必须是折叠前那个宽度，不是被钳住的最小宽度。
func TestDragFoldedPanelReopensAtTheWidthYouLeftIt(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	tt.Frame()

	// 先拖宽到一个认得出的宽度，再一路拖到折叠阈值之外。
	r, ok := tt.Find("调整侧栏宽度")
	if !ok || r.W == 0 {
		t.Fatalf("the resize handle is not on screen: %+v", r)
	}
	x, y := r.X+r.W/2, r.Y+40
	tt.Press(x, y)
	tt.Frame()
	tt.Move(x+80, y) // 拖宽
	tt.Frame()
	tt.Release(x+80, y)
	tt.Frame()
	tt.Advance(time.Second) // 等宽度动画到位，手柄才重新出现
	tt.Frame()
	want := a.panelWidth
	if want <= panelDefaultWidth {
		t.Fatalf("the drag did not widen the panel: %.0f", want)
	}

	// 现在一路拖过阈值，松手折叠。
	r, ok = tt.Find("调整侧栏宽度")
	if !ok {
		t.Fatalf("the resize handle is gone after the widen: %+v", r)
	}
	x, y = r.X+r.W/2, r.Y+40
	tt.Press(x, y)
	tt.Frame()
	tt.Move(x-300, y) // 一路拖到阈值之外
	tt.Frame()
	tt.Release(x-300, y)
	tt.Frame()
	if a.panelOpen {
		t.Fatal("a drag past the fold kept the panel open")
	}

	// 重新打开：折叠前的宽度要还在。
	a.showPanel(a.panel)
	tt.Frame()
	if !a.panelOpen {
		t.Fatal("reopening did not open the panel")
	}
	if a.panelWidth != want {
		t.Fatalf("the panel reopened at %.0f, want the %.0f it had before the fold", a.panelWidth, want)
	}
}

// TestModulesShareOnePanelWidth checks that switching modules never
// resizes the panel: the three views share one width, so the editor beside
// it does not reflow and flicker.
func TestModulesShareOnePanelWidth(t *testing.T) {
	a := New()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	want := a.panelWidth
	if want != panelDefaultWidth {
		t.Fatalf("the panel starts at %.0f, want the one %.0f", want, panelDefaultWidth)
	}
	for _, label := range []string{"大纲面板", "搜索面板", "文件面板"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
		tt.Frame()
		if a.panelWidth != want {
			t.Fatalf("switching to %s set the panel to %.0f, want the shared %.0f", label, a.panelWidth, want)
		}
		if a.panelW != want {
			t.Fatalf("switching to %s drew the panel %.0f wide, want %.0f", label, a.panelW, want)
		}
	}
	// A width the user dragged to stays across a switch as well.
	a.panelWidth = 320
	if err := tt.Click("大纲面板"); err != nil {
		t.Fatalf("click outline: %v", err)
	}
	tt.Frame()
	if a.panelWidth != 320 {
		t.Fatalf("switching to outline set the dragged width to %.0f, want 320", a.panelWidth)
	}
}

func TestCollapsedPanelReopensFromTheHeader(t *testing.T) {
	a := New()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("打开侧栏"); ok {
		t.Fatal("the reopen icon shows while the panel is open")
	}
	a.collapsePanel()
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("打开侧栏"); !ok {
		t.Fatal("no reopen icon while the panel is folded")
	}
	if err := tt.Click("打开侧栏"); err != nil {
		t.Fatalf("click reopen: %v", err)
	}
	if !a.panelOpen {
		t.Fatal("the reopen icon did not bring the panel back")
	}
}

// TestTopBarControlsShareOneLine reads the top bar off the layout: the rail's
// module buttons, the panel header's close and the editor header's title and
// status all centre on the same height, the one the window buttons sit on.
func TestTopBarControlsShareOneLine(t *testing.T) {
	a := New()
	a.loadDoc("# 标题\n\n正文")
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	tt.Frame()
	for _, s := range []string{"收起侧栏", "未命名", "5 字 · 3 行"} {
		r, ok := tt.Find(s)
		if !ok {
			t.Fatalf("%q is not on screen", s)
		}
		if d := r.Y + r.H/2 - topLineCenter; d < -0.5 || d > 0.5 {
			t.Errorf("%q centres at %.2f, want the top line at %.1f", s, r.Y+r.H/2, topLineCenter)
		}
	}
	toolbarY := float32(-1)
	for _, s := range []string{"文件面板", "大纲面板", "搜索面板"} {
		r, ok := tt.Find(s)
		if !ok {
			t.Fatalf("toolbar item %q is not on screen", s)
		}
		if toolbarY < 0 {
			toolbarY = r.Y
		} else if r.Y != toolbarY {
			t.Fatalf("toolbar item %q is at y=%.1f, want %.1f", s, r.Y, toolbarY)
		}
	}
	name, _ := tt.Find("未命名")
	bodyX, _, ok := a.ed.WindowPoint(strings.Index(a.source, "标题"))
	if !ok {
		t.Fatal("document heading is not on screen")
	}
	if name.X != bodyX {
		t.Fatalf("document name starts at %.1f, heading starts at %.1f", name.X, bodyX)
	}
}

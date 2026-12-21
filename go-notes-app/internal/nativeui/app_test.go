package nativeui

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestNativeShellRendersMarkdown(t *testing.T) {
	a := New()
	a.loadDoc("# 标题\n\n正文 **加粗**。\n\n- 一\n- 二\n")
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	tt.Frame()
	if len(a.headings) != 1 || a.headings[0].text != "标题" {
		t.Fatalf("headings = %+v", a.headings)
	}
	// The document is drawn by the editor: each of its blocks has a place
	// on the surface.
	for _, want := range []string{"标题", "正文", "加粗", "一", "二"} {
		off := strings.Index(a.source, want)
		if _, _, ok := a.ed.WindowPoint(off); !ok {
			t.Fatalf("%q has no place in the editor", want)
		}
	}
}

func TestOpenWorkspaceAndFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "one.md"), []byte("# One\n\nFirst.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "two.md"), []byte("# Two\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := New()
	a.setWorkspace(dir)
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	if !tt.HasText("one.md") {
		t.Fatalf("file tree missing one.md; texts = %q", tt.Texts())
	}
	if err := tt.Click("one.md"); err != nil {
		t.Fatalf("click file: %v", err)
	}
	if a.path != filepath.Join(dir, "one.md") {
		t.Fatalf("opened %q, want one.md", a.path)
	}
	if a.source != "# One\n\nFirst.\n" {
		t.Fatalf("source = %q", a.source)
	}
	if err := tt.Click("sub"); err != nil {
		t.Fatalf("expand subfolder: %v", err)
	}
	if err := tt.Click("two.md"); err != nil {
		t.Fatalf("open file in expanded subfolder: %v", err)
	}
	if want := filepath.Join(dir, "sub", "two.md"); a.path != want {
		t.Fatalf("opened %q, want %q", a.path, want)
	}
}

func TestPanelToolbarButtonsShareOneRow(t *testing.T) {
	a := New()
	a.setWorkspace(t.TempDir())
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	modules := []string{"文件面板", "大纲面板", "搜索面板"}
	for _, width := range []float32{panelMinWidth, panelDefaultWidth, panelMaxWidth} {
		a.panelWidth = width
		tt.Frame()
		wantWidth := (width - 2*panelToolbarInset - 2*panelToolbarGap) / 3
		var row ui.Rect
		for i, label := range modules {
			r, ok := tt.Find(label)
			wantX := panelToolbarInset + float32(i)*(wantWidth+panelToolbarGap)
			if !ok || math.Abs(float64(r.W-wantWidth)) > 0.6 || math.Abs(float64(r.X-wantX)) > 0.6 {
				t.Fatalf("at sidebar width %.0f, %q bounds = %+v, want x=%.1f and width=%.1f", width, label, r, wantX, wantWidth)
			}
			if i > 0 && r.Y != row.Y {
				t.Fatalf("%q is at y=%.1f, want %.1f", label, r.Y, row.Y)
			}
			row = r
		}
		action, ok := tt.Find("新建文件")
		if !ok || action.Y < row.Y+row.H+panelToolbarGap {
			t.Fatalf("file actions too close to toolbar: toolbar %+v, action %+v", row, action)
		}
	}

	a.panelWidth = panelDefaultWidth
	tt.Frame()
	for _, label := range []string{"切换到深色", "设置"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("bottom rail button %q missing", label)
		}
		if r.X < panelDefaultWidth-smallIconSize*2-18 {
			t.Fatalf("bottom control %q is too far left at x=%.1f", label, r.X)
		}
		if r.W != 26 || r.H != 26 {
			t.Fatalf("bottom control %q is %gx%g, want 26x26 like the collapse button", label, r.W, r.H)
		}
	}
}

func TestSidebarHeaderFitsAtMinimumWidth(t *testing.T) {
	a := New()
	a.panelWidth = panelMinWidth
	tt := ui.NewTester(a.View, 720, 480)
	for _, left := range []float32{0, 86} {
		tt.SetTitleBar(ui.TitleBar{Left: left})
		tt.Frame()

		end := left
		for _, label := range []string{"GoNotes", "文件", "编辑", "关于", "收起侧栏"} {
			r, ok := tt.Find(label)
			if !ok || r.X < end || r.X+r.W > a.panelW {
				t.Fatalf("title bar inset %.0f: %q bounds %+v, previous end %.0f, sidebar width %.0f", left, label, r, end, a.panelW)
			}
			end = r.X + r.W
		}
	}
}

func TestRailSelectsModulesAndHeaderCollapses(t *testing.T) {
	a := New()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	if !a.panelOpen {
		t.Fatal("panel should start open")
	}
	if err := tt.Click("大纲面板"); err != nil {
		t.Fatalf("click outline: %v", err)
	}
	tt.Frame()
	if a.panel != panelOutline || !a.panelOpen {
		t.Fatalf("panel = %v, open = %v", a.panel, a.panelOpen)
	}
	// The active module is a view switch now: a second click (or a
	// double-click) must not hide the panel.
	tt.Advance(time.Second)
	if err := tt.Click("大纲面板"); err != nil {
		t.Fatalf("click outline again: %v", err)
	}
	tt.Frame()
	if !a.panelOpen {
		t.Fatal("clicking the active rail icon collapsed the panel")
	}
	// The header icon is the only rail-side collapse.
	tt.Advance(time.Second)
	if err := tt.Click("收起侧栏"); err != nil {
		t.Fatalf("collapse: %v", err)
	}
	tt.Frame()
	if a.panelOpen {
		t.Fatal("the header icon did not collapse the panel")
	}
	// 折叠把整条侧栏（图标列和面板）都收走了，重新打开只剩编辑器标题行
	// 里那个唤回键。
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click("打开侧栏"); err != nil {
		t.Fatalf("reopen from the editor header: %v", err)
	}
	tt.Advance(time.Second) // 等轨道展开动画走完
	tt.Frame()
	// 唤回键把你刚才在看的那个模块带回来，不是硬切回文件。
	want := a.panel
	if !a.panelOpen || a.panel != want {
		t.Fatalf("reopen: panel = %v, open = %v", a.panel, a.panelOpen)
	}
	if _, ok := tt.Find("调整侧栏宽度"); !ok {
		t.Fatal("divider is missing after reopening the sidebar")
	}
}

// TestThemeSwitchForcesTheAppAppearance checks that the app's own acrylic
// and title bar follow the theme it draws, not the desktop's appearance:
// the material behind the rail and the panel is the system's, and would
// stay light in a dark app otherwise. The first frame asks for the theme
// in use, an unchanged frame asks for nothing, and every switch asks for
// the new one.
func TestThemeSwitchForcesTheAppAppearance(t *testing.T) {
	prev := setAppAppearance
	var asked []mygo.ThemeSource
	setAppAppearance = func(s mygo.ThemeSource) { asked = append(asked, s) }
	t.Cleanup(func() { setAppAppearance = prev })

	a := New()
	a.followTheme = false
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	tt.Frame()
	a.themeMode = 1
	tt.Frame()
	a.themeMode = 0
	tt.Frame()
	want := []mygo.ThemeSource{mygo.ThemeLight, mygo.ThemeDark, mygo.ThemeLight}
	if !slices.Equal(asked, want) {
		t.Fatalf("appearance requests = %v, want %v", asked, want)
	}
}

func TestDarkThemeRenders(t *testing.T) {
	a := New()
	a.loadDoc("# 标题\n\n正文。\n\n```go\nx := 1\n```\n")
	a.themeMode = 1
	tt := ui.NewTester(a.View, 1200, 800)
	tt.SetDark(true)
	tt.Frame()
	tt.Frame()
	if !a.dark {
		t.Fatal("the dark theme is not on")
	}
	if _, _, ok := a.ed.WindowPoint(strings.Index(a.source, "正文")); !ok {
		t.Fatal("the document is not laid out in the dark theme")
	}
}

func TestPanelCollapseAndReopenAnimate(t *testing.T) {
	a := New()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	if a.panelW != a.panelWidth {
		t.Fatalf("panel starts at %.1f, want %.1f", a.panelW, a.panelWidth)
	}
	a.collapsePanel()
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	if a.panelW <= 0 || a.panelW >= a.panelWidth {
		t.Fatalf("the panel did not slide closed: width %.1f", a.panelW)
	}
	tt.Advance(time.Second)
	if a.panelW != 0 {
		t.Fatalf("panel width = %.1f after the slide, want 0", a.panelW)
	}
	a.showPanel(panelOutline)
	tt.Frame() // the frame that retargets the animation
	tt.Advance(30 * time.Millisecond)
	if a.panelW <= 0 {
		t.Fatal("reopening did not start the slide")
	}
}

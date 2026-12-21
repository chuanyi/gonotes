package nativeui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// ⌘P 命令面板：打开 → 模糊过滤 → 运行选中命令。
func TestCommandPalette(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	a.setWorkspace(t.TempDir())

	a.openCommandPalette()
	if !a.cmdPalette {
		t.Fatal("面板未打开")
	}
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()

	// 模糊过滤 "主题" → 命中「切换主题」
	a.cmdValue = "主题"
	t.Logf("value=%q ncmds=%d", a.cmdValue, len(a.paletteCommands()))
	cands := a.paletteCandidates()
	t.Logf("cands=%d", len(cands))
	if len(cands) != 1 || cands[0].name != "切换主题" {
		t.Fatalf("过滤结果错误: %+v", cands)
	}
	before := a.themeMode
	a.cmdSel = 0
	a.applyCommandPalette()
	if a.cmdPalette {
		t.Fatal("运行后面板未关闭")
	}
	if a.themeMode == before {
		t.Fatal("切换主题命令未执行")
	}

	// 无匹配提示空候选，Esc 路径关闭
	a.openCommandPalette()
	a.cmdValue = "不存在的命令xyz"
	if len(a.paletteCandidates()) != 0 {
		t.Fatal("无匹配时应为空候选")
	}
	a.closeCommandPalette()
	if a.cmdPalette {
		t.Fatal("关闭失败")
	}

	// 默认第一项是「新建文档」：运行后 dirty 文档状态建立
	a.openCommandPalette()
	a.applyCommandPalette()
	if a.cmdPalette {
		t.Fatal("运行后面板未关闭")
	}
	// 新建文档 = 重置为空文档（path/source 清空）
	if a.path != "" || a.source != "" {
		t.Fatalf("新建文档命令未执行: path=%q source=%q", a.path, a.source)
	}
}

func TestCommandPaletteShortcutAndMenu(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	tt := ui.NewTester(a.View, 720, 480)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyP)
	tt.Frame()
	field, ok := tt.Find("命令面板")
	if !ok || field.Y < 0 || field.Y+field.H > 480 {
		t.Fatalf("command palette input is outside the window: %+v", field)
	}
	last, ok := tt.Find("设置…")
	if !ok || last.Y+last.H > 480 {
		t.Fatalf("last command is outside the window: %+v", last)
	}
	tt.Type("主题")
	tt.Frame()
	if a.cmdValue != "主题" || !tt.HasText("切换主题") {
		t.Fatalf("palette input did not receive typing: %q", a.cmdValue)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.cmdPalette || a.themeMode != 1 {
		t.Fatalf("Enter did not run the filtered command: open=%v, theme=%d", a.cmdPalette, a.themeMode)
	}

	if err := tt.Click("文件"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("命令面板…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.cmdPalette {
		t.Fatal("File menu did not open the palette")
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if a.cmdSel != 1 {
		t.Fatalf("Down selected %d, want 1", a.cmdSel)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.cmdPalette {
		t.Fatal("Escape did not dismiss the palette")
	}

	a.loadDoc("# 示例\n\n正文")
	before := a.source
	a.ed.Focus()
	tt.Frame()
	tt.Type("测试撤销")
	tt.Frame()
	if a.source == before {
		t.Fatalf("editor did not receive text: %q", a.source)
	}
	if err := tt.Click("编辑"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("撤销"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.source != before {
		t.Fatalf("Edit menu did not undo the change: %q, want %q", a.source, before)
	}

	if err := tt.Click("关于"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("关于 GoNotes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.aboutOpen {
		t.Fatal("About menu did not open the app dialog")
	}
}

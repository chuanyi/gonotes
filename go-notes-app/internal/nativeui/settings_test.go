package nativeui

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/sticky"
)

func TestSettingsDialog(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	a.openSettings()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	for _, want := range []string{"设置", "通用", "外观与编辑", "快记与剪藏", "关于 GoNotes", "主题", "跟随系统", "浅色", "深色"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q; texts = %q", want, tt.Texts())
		}
	}
	if err := tt.Click("更多外观设置"); err != nil {
		t.Fatalf("open typography: %v", err)
	}
	tt.Frame()
	if !tt.HasText("字号") || !tt.HasText("行高") {
		t.Fatalf("typography page missing; texts = %q", tt.Texts())
	}
	if err := tt.Click("更多外观设置"); err != nil {
		t.Fatalf("back to theme: %v", err)
	}
	tt.Frame()
	if err := tt.Click("深色"); err != nil {
		t.Fatalf("switch theme: %v", err)
	}
	if a.themeMode != 1 {
		t.Fatalf("themeMode = %d, want 1", a.themeMode)
	}
}

func TestSettingsLegacyAndReset(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	if err := os.WriteFile(appearancePath(), []byte("{\"sidebarWidth\":295,\"cardBlur\":\"subtle\",\"cardOpacity\":0.62}"), 0600); err != nil {
		t.Fatal(err)
	}
	a := New()
	if a.fontSize != 16 || a.lineHeight != 1.75 || !a.followTheme || a.cardOpacity() != .62 || a.cardBlur() != "subtle" {
		t.Fatal(a.appearancePrefs())
	}
	a.openSettings()
	tt := ui.NewTester(a.View, 1184, 780)
	tt.Frame()
	if tt.HasText("行高") {
		t.Fatal("advanced section expanded by default")
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("深色")
	click("自动填写标题开关")
	r, ok := tt.Find("字号")
	if !ok {
		t.Fatal("missing size slider")
	}
	tt.ClickAt(r.X+r.W*.9, r.Y+r.H/2)
	tt.Frame()
	click("更多外观设置")
	tt.Frame()
	if r, ok = tt.Find("卡片不透明度"); !ok {
		t.Fatal("missing opacity")
	}
	a.lineHeight = 1.95
	a.persistAppearance()
	b := New()
	if b.fontSize <= 16 || b.themeMode != 1 || b.followTheme || !b.fileNameHeading || b.lineHeight != 1.95 || b.panelWidth != 295 {
		t.Fatalf("restart: %+v title=%v", b.appearancePrefs(), b.fileNameHeading)
	}
	click("恢复默认外观")
	b = New()
	if !b.followTheme || b.fontSize != 16 || b.lineHeight != 1.75 || b.cardBlur() != "deep" || b.cardOpacity() != .3 || !b.fileNameHeading || b.panelWidth != 295 {
		t.Fatalf("reset: %+v title=%v", b.appearancePrefs(), b.fileNameHeading)
	}
}

func TestSettingsCaptureControls(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows shortcut")
	}
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	a.openSettings()
	tt := ui.NewTester(a.View, 1184, 780)
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("快记与剪藏")
	click("Ctrl+Alt+N")
	tt.Key(ui.Ctrl|ui.Alt, ui.KeyK)
	tt.Frame()
	if a.capture.shortcutInput != "Ctrl+Alt+K" {
		t.Fatalf("recorded %q", a.capture.shortcutInput)
	}
	click("取消")
	if a.capture.prefs.Shortcut != nil || !tt.HasText("Ctrl+Alt+N") {
		t.Fatal("cancel changed shortcut")
	}
	click("Ctrl+Alt+N")
	click("清空")
	click("应用")
	if a.capture.prefs.Shortcut == nil || *a.capture.prefs.Shortcut != "" || !tt.HasText("已停用") {
		t.Fatal("not disabled")
	}
	click("安装说明")
	if !tt.HasText("manifest.json") {
		t.Fatal("missing guide")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !a.settingsOpen || a.settingsPopup {
		t.Fatal("Escape should only close top modal")
	}
}

func TestSettingsStickyPicker(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GONOTES_CONFIG_DIR", dir)
	file := filepath.Join(dir, "test.sticky.md")
	if err := os.WriteFile(file, []byte(sticky.Template), 0600); err != nil {
		t.Fatal(err)
	}
	old := openDialog
	defer func() { openDialog = old }()
	a := New()
	for _, path := range []string{file, filepath.Join(dir, "missing.md"), ""} {
		openDialog = func(o mygo.OpenDialogOptions) ([]string, error) {
			if o.Directory {
				t.Error("expected file picker")
			}
			if path == "" {
				return nil, nil
			}
			return []string{path}, nil
		}
		a.chooseStickyFile()
		deadline := time.Now().Add(2 * time.Second)
		for {
			a.mainMu.Lock()
			busy, got := a.busy, a.stickyPath()
			a.mainMu.Unlock()
			if !busy {
				if !sameSavePath(got, file) {
					t.Fatalf("after %q got %q", path, got)
				}
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("picker did not return")
			}
			time.Sleep(time.Millisecond * 5)
		}
	}
}

func TestSettingsNarrowNavigation(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	a.openSettings()
	tt := ui.NewTester(a.View, 620, 500)
	tt.Frame()
	for i, label := range []string{"通用", "外观与编辑", "快记与剪藏", "关于 GoNotes"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if a.settingsTab != i {
			t.Fatalf("tab %d", a.settingsTab)
		}
	}
}

package nativeui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestCardBackgroundIsTranslucent 卡片底色必须半透明，否则桌面材料再强调
// 也透不出来：卡片这块是不透明的，亚克力就只在轨道与面板后面有。
func TestCardBackgroundIsTranslucent(t *testing.T) {
	a := New()
	a.cardOpacityPref = 0.5
	got := a.cardColor(false)
	if got.A >= 255 {
		t.Fatalf("light card alpha = %d, want translucent", got.A)
	}
	got = a.cardColor(true)
	if got.A >= 255 {
		t.Fatalf("dark card alpha = %d, want translucent", got.A)
	}
}

// TestCardBackgroundFollowsTheme 卡片色由明暗主题的色板定死：能调的只有
// 透多少（不透明度），颜色本身不开放选择，否则长时间阅读的对比度要靠用户
// 自己调对。
func TestCardBackgroundFollowsTheme(t *testing.T) {
	a := New()
	a.cardOpacityPref = 0.5
	light, dark := a.cardColor(false), a.cardColor(true)
	if light == dark {
		t.Fatalf("light and dark card colors are the same: %v", light)
	}
	if light.R != 255 || light.G != 255 || light.B != 255 {
		t.Fatalf("light card = %v, want white", light)
	}
	if dark.R != 0x23 || dark.G != 0x23 || dark.B != 0x28 {
		t.Fatalf("dark card = %v, want #232328", dark)
	}
}

// TestCardBackgroundAtFullOpacity 拖到 100% 卡片应当完全不透明，和改动前
// 一样——这一档是给「材料太花，我要实心」的人留的。
func TestCardBackgroundAtFullOpacity(t *testing.T) {
	a := New()
	a.cardOpacityPref = 1
	if got := a.cardColor(false); got.A != 255 {
		t.Fatalf("alpha = %d, want 255", got.A)
	}
}

// TestCardBackgroundTracksOpacity 不透明度变，底色要跟着变：滑杆拖着走的
// 时候每一帧都得取到新值。
func TestCardBackgroundTracksOpacity(t *testing.T) {
	a := New()
	a.cardOpacityPref = 0.3
	low := a.cardColor(false)
	a.cardOpacityPref = 0.9
	high := a.cardColor(false)
	if low.A >= high.A {
		t.Fatalf("alpha did not rise with opacity: %d then %d", low.A, high.A)
	}
}

// TestSettingsShowAppearanceRows 外观页要真的摆出不透明度与材料强度两个
// 控件，否则这两个值只能在配置文件里改。
func TestSettingsShowAppearanceRows(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	a.openSettings()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	if err := tt.Click("更多外观设置"); err != nil {
		t.Fatalf("open appearance page: %v", err)
	}
	tt.Frame()
	for _, want := range []string{"卡片不透明度", "背景材料"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q; texts = %q", want, tt.Texts())
		}
	}
	if err := tt.Click("强"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, want := range []string{"无", "弱", "中", "强"} {
		if !tt.HasText(want) {
			t.Fatalf("missing blur choice %q; texts = %q", want, tt.Texts())
		}
	}
}

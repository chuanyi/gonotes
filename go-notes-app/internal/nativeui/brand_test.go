package nativeui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLegacyConfigAndRecentFiles(t *testing.T) {
	legacy, current := t.TempDir(), t.TempDir()
	t.Setenv("MUSE_CONFIG_DIR", legacy)
	t.Setenv("GONOTES_CONFIG_DIR", "")
	if err := os.Unsetenv("GONOTES_CONFIG_DIR"); err != nil {
		t.Fatal(err)
	}
	note := filepath.Join(legacy, "Muse 笔记.md")
	recent, _ := json.Marshal([]recentEntry{{Path: note}})
	fixtures := map[string]string{"appearance.json": "{\"sidebarWidth\":288}", "recent.json": string(recent), filepath.Base(note): "# Muse\n\n![旧图](muse-images/photo.png)\n"}
	for name, s := range fixtures {
		if err := os.WriteFile(filepath.Join(legacy, name), []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if loadAppearance().SidebarWidth != 288 {
		t.Fatal("legacy sidebar width lost")
	}
	if r := loadRecents(); len(r) != 1 || r[0].Path != note {
		t.Fatalf("legacy recent entries: %v", r)
	}
	t.Setenv("GONOTES_CONFIG_DIR", current)
	if appearancePath() != filepath.Join(current, "appearance.json") || recentStorePath() != filepath.Join(current, "recent.json") {
		t.Fatal("new configuration override did not take precedence")
	}
	for name, s := range fixtures {
		if b, err := os.ReadFile(filepath.Join(legacy, name)); err != nil || string(b) != s {
			t.Fatalf("changed legacy file %q: %v", name, err)
		}
	}
}

func TestDraftImageBrandCompatibility(t *testing.T) {
	tmp := t.TempDir()
	for _, key := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(key, tmp)
	}
	current, err := saveImageIn("", []byte("new"), ".png")
	if err != nil || filepath.Base(filepath.Dir(current)) != "gonotes-images" {
		t.Fatalf("new draft %q: %v", current, err)
	}
	legacy, err := writeImageAsset(tmp, "muse-images", []byte("old"), ".png")
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.ToSlash(filepath.Join(tmp, legacy))
	if _, _, ok := managedImage(filepath.Join(tmp, "muse-images", "nested", "image-x.png"), ""); ok {
		t.Fatal("nested image was treated as managed")
	}
	a := New()
	a.loadDoc("# Muse\n\n![old](<" + old + ">)\n\n![new](<" + current + ">)\n\n![external](muse-images/photo.png)\n")
	target := filepath.Join(t.TempDir(), "saved.md")
	saved, _, err := a.noteSnapshot().saveWithImages(target)
	if err != nil {
		t.Fatal(err)
	}
	for src, want := range map[string]string{old: "old", current: "new"} {
		rel := "assets/" + filepath.Base(src)
		if !strings.Contains(saved.source, rel) {
			t.Fatalf("missing %s in %s", rel, saved.source)
		}
		for _, path := range []string{src, filepath.Join(filepath.Dir(target), rel)} {
			if b, e := os.ReadFile(path); e != nil || string(b) != want {
				t.Fatalf("attachment %q: %q %v", path, b, e)
			}
		}
	}
	if !strings.Contains(saved.source, "# Muse") || !strings.Contains(saved.source, "![external](muse-images/photo.png)") {
		t.Fatalf("user text or path changed: %q", saved.source)
	}
}

func TestAboutCreditsAndProductName(t *testing.T) {
	for _, lang := range []string{"zh-Hans", "en"} {
		t.Run(lang, func(t *testing.T) {
			t.Setenv("MYGO_LOCALE", lang)
			a := New()
			a.aboutOpen = true
			tt := ui.NewTester(a.View, 1200, 780)
			tt.SetLocale(lang)
			tt.Frame()
			if !tt.HasText("GoNotes") || !tt.HasText("Carl Chen") || !tt.HasText("CarlOpenLab") || !tt.HasText("MIT") {
				t.Fatalf("missing credit or product name: %q", tt.Texts())
			}
		})
	}
}

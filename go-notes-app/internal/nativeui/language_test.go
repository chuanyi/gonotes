package nativeui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"go-notes-app/locales"
)

func TestLanguageCatalogFallbackAndPlural(t *testing.T) {
	for _, test := range []struct {
		locale string
		count  int
		want   string
	}{
		{"en", 1, "1 match"},
		{"en", 2, "2 matches"},
		{"zh-CN", 2, "2 处匹配"},
		{"fr", 1, "1 match"},
	} {
		if got := locales.In(test.locale).SearchMatches(test.count); got != test.want {
			t.Errorf("%s with count %d = %q, want %q", test.locale, test.count, got, test.want)
		}
	}
}

func TestTrayMenuUsesCurrentLanguage(t *testing.T) {
	a := New()
	for _, test := range []struct{ locale, show, capture, quit string }{
		{"en", "Show Main Window", "Quick Note", "Quit GoNotes"},
		{"zh-Hans", "显示主窗口", "快记", "退出 GoNotes"},
	} {
		t.Setenv("MYGO_LOCALE", test.locale)
		items := a.trayMenu().Items()
		if len(items) != 7 || items[0].Label != test.show || items[3].Label != test.capture || items[6].Label != test.quit {
			t.Fatalf("unexpected tray menu in %s: %+v", test.locale, items)
		}
	}
}

func TestLanguageChangeKeepsOpenDocumentAndUndo(t *testing.T) {
	const original = "# Locale probe\n"
	const draft = original + "\nUnsaved 草稿\n"
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.requestOpen(path)
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	a.ed.ReplaceAll(draft)
	a.ed.Select(len(original)+1, len(draft)-1)
	selection, revision, docID := a.ed.SelectionRange(), a.docRevision, a.docID
	a.openSettings()
	for _, test := range []struct{ locale, settings, count string }{
		{"zh-Hans", "关闭设置", "21 字 · 4 行"},
		{"en", "Close Settings", "21 characters · 4 lines"},
		{"zh-Hans", "关闭设置", "21 字 · 4 行"},
	} {
		t.Setenv("MYGO_LOCALE", test.locale)
		tt.SetLocale(test.locale)
		tt.Frame()
		if !tt.HasText(test.settings) || !tt.HasText(test.count) {
			t.Fatalf("missing translated settings or count in %s: %q", test.locale, tt.Texts())
		}
		if !a.dirty || a.docRevision != revision || a.docID != docID ||
			a.ed.SelectionRange() != selection || a.ed.Source() != draft {
			t.Fatalf("changing language affected the open document in %s", test.locale)
		}
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != original {
		t.Fatalf("changing language wrote to disk: %q, %v", data, err)
	}
	if !a.ed.Undo() || a.ed.Source() != original {
		t.Fatal("undo history did not survive changing language")
	}
}

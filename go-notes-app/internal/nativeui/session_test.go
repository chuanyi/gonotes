package nativeui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRestoreWorkspaceAndFile(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	root := t.TempDir()
	folder := filepath.Join(root, "nested")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, "note.md")
	if err := os.WriteFile(path, []byte("saved note"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := New()
	if !a.restoreSession {
		t.Fatal("restore should be on by default")
	}
	a.setWorkspace(root)
	a.openPathNow(path)
	a.editDoc("unsaved draft")
	if err := a.saveSession(); err != nil {
		t.Fatal(err)
	}
	b := New()
	b.restoreStartupSession()
	if b.root != root || b.path != path || b.source != "saved note" || !b.expanded[folder] {
		t.Fatalf("restored workspace=%q file=%q source=%q expanded=%t", b.root, b.path, b.source, b.expanded[folder])
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	c := New()
	c.restoreStartupSession()
	if c.root != root || c.path != "" {
		t.Fatalf("missing file fallback: workspace=%q file=%q", c.root, c.path)
	}
}

func TestStartupSettingsDisableRestoration(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	a := New()
	a.setWorkspace(t.TempDir())
	a.openSettings()
	tt := ui.NewTester(a.View, 1200, 800)
	tt.Frame()
	if err := tt.Click("通用"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("自动恢复开关"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	b := New()
	b.restoreStartupSession()
	if b.restoreSession || b.root != "" || readSession().Workspace != "" {
		t.Fatalf("disabled setting was not persisted: %+v", readSession())
	}
	if err := tt.Click("自动恢复开关"); err != nil {
		t.Fatal(err)
	}
	b = New()
	b.restoreStartupSession()
	if !b.restoreSession || b.root != a.root {
		t.Fatalf("re-enabled setting was not persisted: %+v", readSession())
	}
}

func TestRestoreStandaloneFile(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "standalone.md")
	if err := os.WriteFile(path, []byte("standalone"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.openPathNow(path)
	if err := a.saveSession(); err != nil {
		t.Fatal(err)
	}
	b := New()
	b.restoreStartupSession()
	if b.root != "" || b.path != path || b.source != "standalone" {
		t.Fatalf("restored standalone: workspace=%q file=%q source=%q", b.root, b.path, b.source)
	}
}

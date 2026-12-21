package clipapp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClippingDirectoryDefaultAndLegacyConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	configPath := filepath.Join(t.TempDir(), "custom-config.json")
	defaultDir := filepath.Join(home, "Documents", "GoNotes", "Clippings")
	for _, directory := range []string{"", filepath.Join(home, "Existing Clippings"), ""} {
		if err := writeJSON(configPath, config{Directory: directory}); err != nil {
			t.Fatal(err)
		}
		want := directory
		if want == "" {
			want = defaultDir
		}
		got, err := clippingDirectory(configPath)
		if err != nil || got != want {
			t.Fatalf("clippingDirectory = %q, %v; want %q", got, err, want)
		}
		if _, err := ensureDirectory(got); err != nil {
			t.Fatal(err)
		}
		if stat, err := os.Stat(want); err != nil || !stat.IsDir() {
			t.Fatalf("directory not created: %q, %v", want, err)
		}
	}
	got, err := clippingDirectory(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil || got != defaultDir {
		t.Fatalf("missing config gave %q, %v", got, err)
	}
}

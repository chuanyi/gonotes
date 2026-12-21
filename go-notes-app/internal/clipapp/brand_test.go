package clipapp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClipperConfigOverrideCompatibility(t *testing.T) {
	old, newDir := t.TempDir(), t.TempDir()
	t.Setenv("MUSE_CONFIG_DIR", old)
	t.Setenv("GONOTES_CONFIG_DIR", "")
	if err := os.Unsetenv("GONOTES_CONFIG_DIR"); err != nil {
		t.Fatal(err)
	}
	if got := defaultConfig(); got != filepath.Join(old, "config.json") {
		t.Fatal(got)
	}
	t.Setenv("GONOTES_CONFIG_DIR", newDir)
	if got := defaultConfig(); got != filepath.Join(newDir, "config.json") {
		t.Fatal(got)
	}
}

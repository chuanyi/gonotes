package release_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPublicBrand(t *testing.T) {
	for _, path := range []string{mygoPath, packagePath, "../../locales/en.json", "../../locales/zh-Hans.json", "../../locales/catalog_gen.go"} {
		text := strings.ToLower(readFile(t, path))
		if strings.Contains(text, "muse") || strings.Contains(text, "go notes") {
			t.Errorf("stale brand in %s", path)
		}
	}
	var cfg struct{ Name, Identifier, Slug string }
	if err := json.Unmarshal([]byte(readFile(t, mygoPath)), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "GoNotes" || cfg.Identifier != "com.gonotes.app" || cfg.Slug != "go-notes-app" {
		t.Fatalf("unexpected application identity: %+v", cfg)
	}
}

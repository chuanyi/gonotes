package nativeui

// TestMain isolates tests from the user's appearance settings and recent files.

import (
	"os"
	"testing"

	"github.com/egoist/mygo/i18n"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gonotes-nativeui-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("GONOTES_CONFIG_DIR", dir)
	os.Setenv("MYGO_LOCALE", "zh-Hans")
	i18n.SetLocaleFunc(func() string { return os.Getenv("MYGO_LOCALE") })
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

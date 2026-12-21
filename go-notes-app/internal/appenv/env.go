// Package appenv reads GoNotes overrides shared by the desktop and clipper.
package appenv

import "os"

// Get accepts a suffix such as CONFIG_DIR. An explicit empty override
// selects the default even when a legacy launcher supplied an old value.
func Get(suffix string) string {
	if value, ok := os.LookupEnv("GONOTES_" + suffix); ok {
		return value
	}
	return os.Getenv("MUSE_" + suffix)
}

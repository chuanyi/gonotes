package platform

import (
	"os"
	"path/filepath"
)

func GoNotesDocumentsPath(name string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Documents", "GoNotes", name), nil
}

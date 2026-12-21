package nativeui

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestSaveReplacementFailureKeepsOriginalAndRemovesTempFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("original\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	// Reading remains possible. The existing handle denies replacement.
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CloseHandle(h)
	a := New()
	a.requestOpen(path)
	a.editDoc("# unsaved\n")
	a.save()
	if got, err := readVersion(path); err != nil || got != versionOf("original\r\n") || !a.dirty {
		t.Fatalf("failed save corrupted file or cleared draft: err=%v dirty=%v", err, a.dirty)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatalf("temporary file remains: %v, err=%v", entries, err)
	}
}

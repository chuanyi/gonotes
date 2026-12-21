package nativeui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
)

func TestWorkspaceWatchRefreshesCachedFolders(t *testing.T) {
	t.Setenv("GONOTES_CONFIG_DIR", t.TempDir())
	root := t.TempDir()
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	a := New()
	a.setWorkspace(root)
	refreshes := make(chan func(), 8)
	a.startWorkspaceWatch(func(refresh func()) { refreshes <- refresh })
	t.Cleanup(a.stopWorkspaceWatch)
	if a.workspaceWatch == nil {
		t.Fatal("workspace watcher did not start")
	}
	waitForRefresh := func(dir string, want []string) {
		t.Helper()
		deadline := time.NewTimer(5 * time.Second)
		defer deadline.Stop()
		for {
			select {
			case refresh := <-refreshes:
				refresh()
				if slices.Equal(a.children(dir), want) {
					return
				}
			case <-deadline.C:
				t.Fatalf("children of %s = %v, want %v", dir, a.children(dir), want)
			}
		}
	}
	a.children(root)
	first := filepath.Join(root, "first.md")
	if err := os.WriteFile(first, []byte("# First"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForRefresh(root, []string{nested, first})
	second := filepath.Join(root, "second.md")
	if err := os.WriteFile(second, []byte("# Second"), 0o644); err != nil {
		t.Fatal(err)
	}
	stamp := time.Now().Add(-time.Hour)
	if err := os.Chtimes(first, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	waitForRefresh(root, []string{nested, second, first})
	if err := os.WriteFile(first, []byte("# Updated first"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForRefresh(root, []string{nested, first, second})

	// Reading a subfolder registers it as well, including subfolders
	// externally added after the workspace was opened.
	newDir := filepath.Join(nested, "new")
	a.children(nested)
	if err := os.Mkdir(newDir, 0o755); err != nil {
		t.Fatal(err)
	}
	waitForRefresh(nested, []string{newDir})
	a.children(newDir)
	before := filepath.Join(newDir, "before.md")
	if err := os.WriteFile(before, []byte("# New"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitForRefresh(newDir, []string{before})
	after := filepath.Join(newDir, "after.md")
	if err := os.Rename(before, after); err != nil {
		t.Fatal(err)
	}
	waitForRefresh(newDir, []string{after})
	if err := os.Remove(after); err != nil {
		t.Fatal(err)
	}
	waitForRefresh(newDir, nil)

	a.setWorkspace(t.TempDir())
	if a.workspaceWatch != nil {
		t.Fatal("headless workspace switch left the old watcher running")
	}
}

func TestWorkspaceWatchDrainsEventsWhileRefreshWaits(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	watch, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = watch.Close() })
	if err := watch.Add(root); err != nil {
		t.Fatal(err)
	}
	refreshStarted := make(chan struct{}, 1)
	releaseRefresh := make(chan struct{})
	defer close(releaseRefresh)
	go watchWorkspace(watch, func() {
		select {
		case refreshStarted <- struct{}{}:
		default:
		}
		<-releaseRefresh
	})

	if err := os.WriteFile(filepath.Join(root, "first.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	select {
	case <-refreshStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("refresh did not start")
	}
	if err := os.WriteFile(filepath.Join(root, "second.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	added := make(chan error, 1)
	go func() { added <- watch.Add(nested) }()
	select {
	case err := <-added:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("adding a subdirectory blocked while refresh was waiting")
	}
}

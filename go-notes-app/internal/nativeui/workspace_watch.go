package nativeui

import (
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

func (a *App) startWorkspaceWatch(dispatch func(func())) {
	if a.root == "" {
		return
	}
	watch, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("GoNotes: start workspace watcher: %v", err)
		return
	}
	if err := watch.Add(a.root); err != nil {
		_ = watch.Close()
		log.Printf("GoNotes: watch workspace: %v", err)
		return
	}
	a.workspaceWatch = watch
	// The tree may have been read before the window and watcher were ready.
	a.clearTreeCache()
	go watchWorkspace(watch, func() {
		dispatch(func() {
			if a.workspaceWatch == watch {
				a.clearTreeCache()
				a.invalidate()
			}
		})
	})
}

func (a *App) stopWorkspaceWatch() {
	if watch := a.workspaceWatch; watch != nil {
		a.workspaceWatch = nil
		_ = watch.Close()
	}
}

// Coalesce bursts such as an external editor's atomic save. File contents are
// handled by the existing editor and save conflict checks.
func watchWorkspace(watch *fsnotify.Watcher, refresh func()) {
	// Keep draining events while a refresh waits for the UI thread. The
	// Windows backend can block Add on an undelivered event, and the UI
	// thread may be adding a directory at the same time.
	refreshes := make(chan struct{}, 1)
	go func() {
		for range refreshes {
			refresh()
		}
	}()
	defer close(refreshes)

	var timer *time.Timer
	var tick <-chan time.Time
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		select {
		case event, ok := <-watch.Events:
			if !ok {
				return
			}
			if !event.Has(fsnotify.Create|fsnotify.Remove|fsnotify.Rename) &&
				!(event.Has(fsnotify.Write|fsnotify.Chmod) && !strings.HasPrefix(filepath.Base(event.Name), ".") && isEditableFile(event.Name)) {
				continue
			}
		case err, ok := <-watch.Errors:
			if !ok {
				return
			}
			log.Printf("GoNotes: workspace watcher: %v", err)
		case <-tick:
			tick = nil
			select {
			case refreshes <- struct{}{}:
			default:
			}
			continue
		}
		if tick == nil {
			if timer == nil {
				timer = time.NewTimer(150 * time.Millisecond)
			} else {
				timer.Reset(150 * time.Millisecond)
			}
			tick = timer.C
		}
	}
}

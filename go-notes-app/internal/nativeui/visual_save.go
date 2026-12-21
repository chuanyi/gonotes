package nativeui

import (
	"errors"
	"time"

	"go-notes-app/locales"
)

const visualSaveDelay = 600 * time.Millisecond

type visualSave struct {
	noteSnapshot
	done chan struct{}
	err  error
}

func (a *App) stopVisualSaveTimer() {
	if a.visualSaveTimer != nil {
		a.visualSaveTimer.Stop()
		a.visualSaveTimer = nil
	}
}

func (a *App) scheduleVisualSave() {
	a.stopVisualSaveTimer()
	if !hasVisualEditor(a.path) || !a.dirty || a.busy || a.visualSaving != nil || a.visualSaveError != nil {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(visualSaveDelay, func() {
		a.onMain(func() {
			if a.visualSaveTimer != timer {
				return
			}
			a.visualSaveTimer = nil
			if !a.busy && a.dirty {
				a.startVisualSave()
			}
		})
	})
	a.visualSaveTimer = timer
}

func (a *App) startVisualSave() {
	job := &visualSave{noteSnapshot: a.noteSnapshot(), done: make(chan struct{})}
	a.visualSaving = job
	win := a.win
	go func() {
		job.err = job.saveTo(job.path)
		close(job.done)
		if win != nil && win.IsDestroyed() {
			return
		}
		a.onMain(func() { a.finishVisualSave(job) })
	}()
}

func (a *App) finishVisualSave(job *visualSave) {
	if a.visualSaving != job {
		return
	}
	a.visualSaving = nil
	if a.docID != job.id || a.path != job.path {
		return
	}
	if job.err != nil {
		a.visualSaveError = job.err
		if detail := job.err.Error(); detail != a.lastAutoSaveFailure {
			a.lastAutoSaveFailure = detail
			a.saveFailure(locales.AutosaveFailed(), job.err)
		}
	} else {
		a.acceptSaved(job.noteSnapshot, job.path)
		a.lastAutoSaveFailure = ""
		a.scheduleVisualSave()
	}
	a.invalidate()
}

// Explicit operations that change the file's path or run another save must
// first collect the existing write, whose completion does not need the UI.
func (a *App) settleVisualSave() {
	a.stopVisualSaveTimer()
	if job := a.visualSaving; job != nil {
		<-job.done
		a.finishVisualSave(job)
		a.stopVisualSaveTimer()
	}
}

// Save the final edit before leaving a visual document. The existing dirty-document
// dialog handles a failure and protects the unsaved buffer.
func (a *App) flushVisualSave() {
	if !hasVisualEditor(a.path) {
		return
	}
	a.settleVisualSave()
	if a.dirty && a.visualSaveError == nil && !a.busy {
		a.startVisualSave()
		a.settleVisualSave()
	}
}

func (a *App) retryVisualSaveOnEdit() {
	// A transient I/O failure can be retried by the next edit or Ctrl+S.
	// A disk conflict requires the user to choose where the draft goes.
	if !errors.Is(a.visualSaveError, errFileChanged) {
		a.visualSaveError = nil
	}
	a.scheduleVisualSave()
}

package nativeui

import (
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/locales"
)

type fileVersion struct {
	exists bool
	digest [sha256.Size]byte
}

func versionOf(source string) fileVersion {
	return fileVersion{exists: true, digest: sha256.Sum256([]byte(source))}
}

func readVersion(path string) (fileVersion, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return fileVersion{}, nil
	}
	if err != nil {
		return fileVersion{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return fileVersion{}, err
	}
	if !info.Mode().IsRegular() {
		return fileVersion{}, errors.New(locales.NotRegularFile(path))
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return fileVersion{}, err
	}
	version := fileVersion{exists: true}
	hash.Sum(version.digest[:0])
	return version, nil
}

var errFileChanged = errors.New(locales.DiskConflictSave())

// writeNote publishes a complete file from the same directory. The final
// version check runs after flushing the temporary file, just before publishing.
func writeNote(path, source string, expected fileVersion) error {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	mode := os.FileMode(0o600)
	if expected.exists {
		info, err := os.Stat(path)
		if errors.Is(err, os.ErrNotExist) {
			return errFileChanged
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return errors.New(locales.NotRegularFile(path))
		}
		mode = info.Mode().Perm()
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".gonotes-save-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.WriteString(source); err == nil {
		err = f.Chmod(mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	actual, err := readVersion(path)
	if err != nil {
		return err
	}
	if actual != expected {
		return errFileChanged
	}
	if !expected.exists {
		return publishNewNote(tmp, path)
	}
	return os.Rename(tmp, path)
}

type noteSnapshot struct {
	id, revision       uint64
	dirty              bool
	name, path, source string
	version            fileVersion
}

func (a *App) noteSnapshot() noteSnapshot {
	return noteSnapshot{a.docID, a.docRevision, a.dirty, a.displayName(), a.path, a.diskSource(), a.diskVersion}
}

func (a *App) canReplaceDoc(revision uint64) bool {
	if a.docRevision == revision {
		return true
	}
	a.notice(locales.NoteChangedRetry())
	return false
}

func (a *App) save() {
	if a.busy || !a.finishDocumentDraft() {
		return
	}
	a.settleVisualSave()
	if a.path == "" {
		a.saveAs()
		return
	}
	if !isEditableFile(a.path) {
		a.notice(locales.UnsupportedFileType(filepath.Base(a.path)))
	} else {
		source := a.diskSource()
		if err := writeNote(a.path, source, a.diskVersion); err != nil {
			a.visualSaveError = err
			a.saveFailure(locales.SaveFailed(), err)
		} else {
			a.visualSaveError = nil
			a.dismissToast("save:" + a.path)
			a.lastAutoSaveFailure = ""
			a.diskVersion = versionOf(source)
			a.dirty = false
			a.invalidateFileOrder(a.path)
			a.notice(locales.Saved())
		}
	}
	a.updateTitle()
	a.invalidate()
}

func (a *App) chooseSavePath(name string) (string, error) {
	return saveDialog(mygo.SaveDialogOptions{
		Parent: a.win, Title: locales.SaveFile(), DefaultPath: name,
		Filters: []mygo.FileFilter{{Name: locales.TextFiles(), Extensions: textFileFilter()}},
	})
}

func sameSavePath(from, to string) bool {
	if from == "" {
		return false
	}
	canonical := func(path string) string {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			path = resolved
		}
		if absolute, err := filepath.Abs(path); err == nil {
			path = absolute
		}
		return path
	}
	from, to = canonical(from), canonical(to)
	return from == to || (runtime.GOOS == "windows" && strings.EqualFold(from, to))
}

func (s noteSnapshot) saveTo(path string) error {
	if !isEditableFile(path) {
		return errors.New(locales.ChooseTextExtension())
	}
	version := s.version
	if !sameSavePath(s.path, path) {
		// The Save As picker confirms overwriting an existing destination.
		var err error
		version, err = readVersion(path)
		if err != nil {
			return err
		}
	}
	return writeNote(path, s.source, version)
}

func (a *App) acceptSaved(s noteSnapshot, path string) bool {
	if a.docID != s.id || a.path != s.path {
		return false
	}
	moved := a.path != path
	previousPath := a.path
	a.dismissToast("save:" + previousPath)
	a.path, a.selectedPath = path, path
	a.visualSaveError = nil
	a.diskVersion = versionOf(s.source)
	current := a.docRevision == s.revision
	a.dirty = !current
	if moved {
		a.ed.SetOptions(a.editorOptions())
		if visualEditorChanged(previousPath, a.path) {
			a.loadVisualEditor(previousPath)
			a.refreshHeadings()
		}
		a.clearTreeCache()
	} else {
		a.invalidateFileOrder(path)
	}
	a.updateTitle()
	return current
}

func (a *App) invalidateFileOrder(path string) {
	a.dirMu.Lock()
	delete(a.dirs, filepath.Dir(path))
	a.dirMu.Unlock()
}

// confirmDiscardOffUI grants permission to replace one revision. Discard
// leaves the buffer dirty until the caller actually replaces or closes it.
func (a *App) confirmDiscardOffUI() (uint64, bool) {
	var s noteSnapshot
	var suggested string
	a.onMain(func() {
		s = a.noteSnapshot()
		suggested = a.suggestedFileName()
	})
	if !s.dirty {
		return s.revision, true
	}
	res, err := messageDialog(mygo.MessageOptions{
		Parent: a.win, Type: mygo.MessageWarning,
		Message: locales.SaveChangesConfirm(s.name),
		Detail:  locales.UnsavedChangesDetail(),
		Buttons: []string{locales.Save(), locales.DiscardChanges(), locales.Cancel()}, DefaultButton: 0, CancelButton: 2,
	})
	if err != nil {
		return s.revision, false
	}
	switch res.Button {
	case 1:
		return s.revision, true
	case 0:
	default:
		return s.revision, false
	}
	path := s.path
	if path == "" {
		path, err = a.chooseSavePath(suggested)
		if err != nil {
			a.onMain(func() { a.notifyError(locales.ChooseSaveLocationFailed(), err) })
		}
		if err != nil || path == "" {
			return s.revision, false
		}
	}
	saved, images, err := s.saveWithImages(path)
	if err != nil {
		a.onMain(func() {
			if a.docID == s.id {
				a.visualSaveError = err
				a.saveFailure(locales.SaveFailed(), err)
			}
		})
		return s.revision, false
	}
	var current bool
	revision := s.revision
	a.onMain(func() {
		current = a.acceptSavedWithImages(saved, path, images)
		if current {
			revision = a.docRevision
		} else {
			a.notice(locales.NewerEditsPending())
		}
	})
	return revision, current
}

func (a *App) saveAs() {
	if a.busy || !a.finishDocumentDraft() {
		return
	}
	a.settleVisualSave()
	s := a.noteSnapshot()
	name := a.suggestedFileName()
	if s.path != "" {
		name = filepath.Base(s.path)
	}
	a.startBusy()
	go func() {
		path, err := a.chooseSavePath(name)
		if err != nil {
			a.finish(func() { a.notifyError(locales.ChooseSaveLocationFailed(), err) })
			return
		}
		if path == "" {
			a.finish(nil)
			return
		}
		if visualEditorChanged(s.path, path) && hasVisualEditor(s.path) {
			suffix := markdownExtension(s.path)
			a.finish(func() {
				a.enqueueToast(ui.Toast{
					Title: locales.CannotSaveAs(), Description: locales.ExtensionRequired(suffix),
					Action: locales.ChooseAgain(), OnAction: func() {
						if a.docID == s.id {
							a.saveAs()
						}
					},
				})
			})
			return
		}
		saved, images, err := s.saveWithImages(path)
		if err != nil {
			a.finish(func() { a.notifyError(locales.SaveAsFailed(), err) })
			return
		}
		a.finish(func() {
			if a.acceptSavedWithImages(saved, path, images) {
				a.lastAutoSaveFailure = ""
				a.notice(locales.SavedAs(filepath.Base(path)))
			} else {
				a.notice(locales.CopySavedNewEditsPending())
			}
		})
	}()
}

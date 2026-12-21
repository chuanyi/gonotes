package nativeui

import (
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/clipapp"
	"go-notes-app/internal/platform"
	"go-notes-app/locales"
)

func (a *App) receiveClipping(args []string) {
	path, problem := clipapp.DesktopResult(args)
	if problem != "" {
		a.enqueueToast(ui.Toast{Title: locales.ClipReceiveFailed(), Description: problem})
	}
	if path != "" {
		a.pendingClippings = append(a.pendingClippings, path)
		a.openPendingSystemFile()
	}
}

func (a *App) openClippedFile(path string) {
	skipped := func() { a.fileResult(locales.ClipSaved(), path) }
	if !a.finishDocumentDraft() {
		skipped()
		return
	}
	a.flushVisualSave()
	if !a.dirty {
		a.openPathNow(path)
		return
	}
	a.startBusy()
	go a.openAfterConfirmation(path, nil, skipped)
}

func (a *App) initializeClipping() {
	registrationErr := clipapp.RegisterDesktopProtocol(false)
	_, directoryErr := clipapp.PrepareDesktopDirectory()
	a.refreshClippingSettings(directoryErr)
	if registrationErr != nil {
		a.clippingStatus = registrationErr
	}
}

func (a *App) refreshClippingSettings(updateErr error) {
	path, status, readErr := clipapp.DesktopDirectory()
	defaultDir, err := platform.GoNotesDocumentsPath("Clippings")
	a.clippingCustom = err != nil || !sameSavePath(path, defaultDir)
	a.clippingPath, a.clippingStatus, a.clippingError = path, status, ""
	if updateErr == nil {
		updateErr = readErr
	}
	if updateErr != nil {
		a.clippingError = updateErr.Error()
	}
}

func (a *App) chooseClippingDirectory() {
	if a.busy {
		return
	}
	a.startBusy()
	go func() {
		paths, err := openDialog(mygo.OpenDialogOptions{
			Parent: a.win, Title: locales.ChooseClippingFolder(), Directory: true,
		})
		if err == nil && len(paths) > 0 {
			err = clipapp.SetDesktopDirectory(paths[0])
		}
		a.finish(func() { a.refreshClippingSettings(err) })
	}()
}

func (a *App) openGlobalClipping() {
	if a.busy {
		return
	}
	dir, err := clipapp.PrepareDesktopDirectory()
	if err != nil {
		a.notice(err.Error())
		a.invalidate()
		return
	}
	a.showClippingDirectory(dir)
}

func (a *App) showClippingDirectory(dir string) {
	if a.root == "" {
		a.setWorkspace(dir)
		a.showPanel(panelFiles)
		return
	}
	root, rootErr := filepath.EvalSymlinks(a.root)
	target, targetErr := filepath.EvalSymlinks(dir)
	rel, err := filepath.Rel(root, target)
	if rootErr != nil || targetErr != nil || err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		a.setWorkspace(dir)
		a.showPanel(panelFiles)
		return
	}
	a.showPanel(panelFiles)
	if rel == "." {
		return
	}
	reveal := a.root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		reveal = filepath.Join(reveal, part)
		a.invalidateFileOrder(reveal)
		a.expanded[reveal] = true
	}
	a.selectedPath = reveal
	for i, row := range a.fileRows() {
		if sameSavePath(row.path, reveal) {
			a.fileList.ScrollIntoView(i)
			break
		}
	}
}

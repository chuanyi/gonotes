package nativeui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/whiteboard"
	"go-notes-app/locales"
)

type treeDrag string

type treeMove struct{ from, into string }

func withinTree(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (move treeMove) valid() bool {
	return !withinTree(move.from, move.into) && filepath.Dir(move.from) != move.into
}

func (a *App) treeDrop(el ui.Element, dir string, pending *treeMove) bool {
	if from, ok := ui.Drop[treeDrag](el); ok {
		*pending = treeMove{string(from), dir}
	}
	from, over := ui.DragOver[treeDrag](el)
	return over && !a.busy && (treeMove{string(from), dir}).valid()
}

func (a *App) moveTreeEntry(move treeMove) {
	if a.busy || a.root == "" || !move.valid() || move.from == a.root ||
		!withinTree(a.root, move.from) || !withinTree(a.root, move.into) {
		return
	}
	if err := a.applyTreeMove(move); err != nil {
		a.notice(locales.MoveFailed(err.Error()))
		a.invalidate()
	}
}

func (a *App) applyTreeMove(move treeMove) error {
	root, rootErr := filepath.EvalSymlinks(a.root)
	from, fromErr := filepath.EvalSymlinks(move.from)
	into, intoErr := filepath.EvalSymlinks(move.into)
	if rootErr != nil || fromErr != nil || intoErr != nil ||
		from == root || !withinTree(root, from) || !withinTree(root, into) ||
		!(treeMove{from, into}).valid() {
		return errors.New(locales.MoveOutsideWorkspace())
	}
	info, err := os.Lstat(move.from)
	if err != nil {
		return err
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return errors.New(locales.MoveRegularFilesOnly())
	}
	if target, err := os.Stat(move.into); err != nil || !target.IsDir() {
		return errors.New(locales.InvalidMoveFolder())
	}
	next := filepath.Join(move.into, filepath.Base(move.from))
	if _, err := os.Lstat(next); err == nil {
		return errors.New(locales.MoveNameExists())
	} else if !os.IsNotExist(err) {
		return err
	}
	if !a.finishDocumentDraft() {
		return errors.New(locales.FinishTopicEditing())
	}
	a.settleVisualSave()
	defer a.scheduleVisualSave()
	if !info.IsDir() && whiteboard.IsPath(move.from) {
		data, err := os.ReadFile(move.from)
		if err != nil {
			return err
		}
		if err := copyWhiteboardImages(move.from, next, string(data)); err != nil {
			return err
		}
		if a.dirty && sameSavePath(a.path, move.from) {
			if err := copyWhiteboardImages(move.from, next, a.source); err != nil {
				return err
			}
		}
	}
	if err := renameTreeEntry(move.from, next); err != nil {
		return err
	}
	a.followRenamedPath(move.from, next)
	if move.into != a.root {
		a.expanded[move.into] = true
	}
	a.clearTreeCache()
	if info.IsDir() && a.workspaceWatch != nil {
		a.stopWorkspaceWatch()
		a.startWorkspaceWatch(mygo.RunOnMain)
	}
	a.notice(locales.MovedToFolder(filepath.Base(move.into), filepath.Base(next)))
	a.updateTitle()
	a.invalidate()
	return nil
}

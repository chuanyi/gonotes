package nativeui

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/whiteboard"
	drawapp "go-notes-app/internal/whiteboard/godraw/app"
	"go-notes-app/internal/whiteboard/godraw/doc"
	"go-notes-app/locales"
)

type whiteboardViewState struct {
	canvas                                       *drawapp.App
	host                                         *whiteboardHost
	base                                         *whiteboard.Source
	revision                                     uint64
	previousSource, source, focus, pendingToggle bool
	problem                                      error
	attachmentPath, attachmentRoot               string
}

type whiteboardHost struct{ app *App }

const whiteboardImagePrefix = imageAssets + "/whiteboard-"

func (h *whiteboardHost) Window() *mygo.Window { return h.app.win }

func (h *whiteboardHost) Update(fn func()) {
	a := h.app
	a.onMain(func() {
		if a.whiteboard.host != h || !a.whiteboardVisible() || a.win != nil && a.win.IsDestroyed() {
			return
		}
		fn()
		a.invalidate()
	})
}

func (h *whiteboardHost) Changed(drawing *doc.Drawing) {
	a := h.app
	v := &a.whiteboard
	if v.host != h || !a.whiteboardVisible() || v.revision != a.docRevision {
		return
	}
	var source strings.Builder
	if err := whiteboard.Write(&source, drawing, v.base); err != nil {
		a.notice(locales.WhiteboardEditFailed(err.Error()))
		a.syncWhiteboard()
		return
	}
	a.editDoc(source.String())
	v.revision = a.docRevision
}

func (a *App) whiteboardVisible() bool {
	return whiteboard.IsPath(a.path) && !a.whiteboard.source
}

func (a *App) finishWhiteboardDraft() bool {
	v := &a.whiteboard
	if v.canvas == nil || !a.whiteboardVisible() {
		return true
	}
	if v.canvas.FinishDraft() {
		return true
	}
	a.notice(locales.FinishWhiteboardEditing())
	return false
}

func (a *App) loadWhiteboard() {
	a.whiteboard.previousSource = a.ed.SourceMode()
	a.ed.SetSourceMode(true)
	a.syncWhiteboard()
	if a.whiteboard.problem != nil {
		a.formatNotice(locales.WhiteboardOpenedInSource(), a.whiteboard.problem)
	}
	if a.whiteboardVisible() {
		a.whiteboard.focus = true
	}
}

func (a *App) syncWhiteboard() {
	v := &a.whiteboard
	drawing, base, err := whiteboard.Read(strings.NewReader(a.source))
	v.revision, v.base, v.problem = a.docRevision, base, err
	if err != nil {
		v.canvas, v.host = nil, nil
		a.showWhiteboardSource()
		return
	}
	if v.canvas != nil {
		v.canvas.ReplaceDrawing(drawing)
		return
	}
	v.host = &whiteboardHost{app: a}
	v.canvas = drawapp.New(drawing, v.host)
	v.canvas.SetAttachmentWriter(v.host.saveImage, a.notice)
	v.canvas.SetExportFeedback(func(message, path string) {
		if path != "" {
			a.fileResult(message, path)
		} else {
			a.notice(message)
		}
	})
	v.attachmentPath, v.attachmentRoot = "", ""
	v.canvas.SetEmbeddedHistory(drawapp.EmbeddedHistory{
		CanUndo: a.ed.CanUndo, CanRedo: a.ed.CanRedo,
		Undo: func() { a.whiteboardUndo(false) },
		Redo: func() { a.whiteboardUndo(true) },
	})
}

func (h *whiteboardHost) saveImage(mime string, data []byte) (string, error) {
	a := h.app
	if a.busy || a.whiteboard.host != h || !a.whiteboardVisible() || a.whiteboard.revision != a.docRevision {
		return "", errors.New(locales.WhiteboardBusy())
	}
	if len(data) > doc.MaxImageBytes {
		return "", errors.New(locales.ImageTooLarge())
	}
	var ext string
	switch http.DetectContentType(data) {
	case "image/png":
		ext = ".png"
	case "image/jpeg":
		ext = ".jpg"
	case "image/gif":
		ext = ".gif"
	case "image/webp":
		ext = ".webp"
	default:
		return "", errors.New(locales.UnsupportedImageMIME(mime))
	}
	ref := fmt.Sprintf("%s%x%s", whiteboardImagePrefix, sha256.Sum256(data), ext)
	_, err := publishImageAsset(a.docDir(), ref, data)
	return ref, err
}

// Copy attachments created by the canvas when a board changes directories.
func copyWhiteboardImages(from, to, source string) error {
	if !strings.Contains(source, whiteboardImagePrefix) {
		return nil
	}
	drawing, _, err := whiteboard.Read(strings.NewReader(source))
	if err != nil {
		return nil // Invalid Markdown can still be saved or moved in source mode.
	}
	for _, asset := range drawing.Assets {
		ref := asset.Src
		if asset.Type != "image" || !strings.HasPrefix(ref, whiteboardImagePrefix) ||
			!filepath.IsLocal(filepath.FromSlash(ref)) || filepath.ToSlash(filepath.Dir(filepath.FromSlash(ref))) != imageAssets {
			continue
		}
		data, err := whiteboard.ReadAttachment(from, "", ref)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if _, err := publishImageAsset(filepath.Dir(to), ref, data); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) showWhiteboardSource() {
	v := &a.whiteboard
	v.source = true
	v.focus = false
	if v.canvas != nil {
		v.canvas.CloseOverlays()
	}
	a.ed.SetSourceMode(true)
	a.ed.Focus()
	a.invalidate()
}

func (a *App) toggleWhiteboardSource() {
	v := &a.whiteboard
	if a.ed.Composing() || a.whiteboardVisible() && v.canvas != nil && v.canvas.Composing() {
		v.pendingToggle = true
		return
	}
	v.pendingToggle = false
	if !v.source {
		if a.finishWhiteboardDraft() {
			a.showWhiteboardSource()
		}
		return
	}
	if v.revision != a.docRevision {
		// In-flight canvas work belongs to the previous source generation.
		previous := v.canvas
		v.canvas, v.host = nil, nil
		a.syncWhiteboard()
		if previous != nil && v.canvas != nil {
			before, after := previous.Editor(), v.canvas.Editor()
			if after.Doc.Page(before.Page) != nil {
				after.SetPage(before.Page)
				after.SetCam(before.Cam())
			}
		}
	}
	if v.problem != nil {
		a.formatNotice(locales.WhiteboardCannotReturn(), v.problem)
		a.revealWhiteboardProblem(v.problem)
		return
	}
	v.source, v.focus = false, true
	a.invalidate()
}

func (a *App) revealWhiteboardProblem(problem error) {
	var line int
	if _, err := fmt.Sscanf(problem.Error(), "whiteboard line %d", &line); err == nil && line > 0 {
		start := 0
		for n := 1; n < line && start < len(a.source); n++ {
			relative := strings.IndexByte(a.source[start:], '\n')
			if relative < 0 {
				break
			}
			start += relative + 1
		}
		a.ed.Select(start, start)
	}
	a.ed.Focus()
	a.invalidate()
}

func (a *App) whiteboardContent(c *ui.Context) {
	v := &a.whiteboard
	if v.pendingToggle && !a.ed.Composing() && (v.canvas == nil || !v.canvas.Composing()) {
		a.toggleWhiteboardSource()
	}
	if !v.source && v.revision != a.docRevision {
		a.syncWhiteboard()
		if v.problem != nil {
			a.formatNotice(locales.ReturnedToWhiteboardSource(), v.problem)
		}
	}
	if v.source {
		if v.problem != nil && v.revision == a.docRevision {
			detail, _ := documentFormatDetail(v.problem)
			ui.Text(c, detail).FontSize(12).Wrap().Padding(6, 14).TextColor(c.Theme().Danger)
		}
		a.ed.View(c).Grow(1)
		return
	}
	canvas := v.canvas
	if v.attachmentPath != a.path || v.attachmentRoot != a.root {
		path, root := a.path, a.root
		v.attachmentPath, v.attachmentRoot = path, root
		if root != "" && !withinTree(root, path) {
			root = ""
		}
		canvas.SetAttachmentReader(func(src string) ([]byte, error) {
			return whiteboard.ReadAttachment(path, root, src)
		})
	}
	ui.Box(c.Key("whiteboard")).Grow(1).MinHeight(0).Clip().Children(func() {
		canvas.View(c)
		if v.focus && !a.cmdPalette && !a.quickOpen && !a.renameOpen {
			v.focus = false
			canvas.Focus(c)
		}
	})
}

func (a *App) whiteboardUndo(redo bool) {
	if !a.whiteboardVisible() || !a.finishWhiteboardDraft() {
		return
	}
	changed := a.ed.Undo
	if redo {
		changed = a.ed.Redo
	}
	if changed() {
		a.docChanged()
		a.syncWhiteboard()
		a.invalidate()
	}
}

func (a *App) newWhiteboardIn(dir string, rename bool) {
	if a.busy || !a.finishDocumentDraft() {
		return
	}
	drawing := doc.New()
	drawing.Name, drawing.Pages[0].Name = locales.Whiteboard(), locales.FirstWhiteboardPage()
	var template strings.Builder
	if err := whiteboard.Write(&template, drawing, nil); err != nil {
		a.notice(locales.NewWhiteboardFailed(err.Error()))
		return
	}
	source := template.String()
	if dir == "" && a.path != "" {
		dir = filepath.Dir(a.path)
	}
	if dir != "" {
		a.createNoteIn(dir, locales.NewWhiteboard(), whiteboard.Suffix, source, rename)
		return
	}
	a.startBusy()
	go func() {
		path, err := a.chooseSavePath(locales.NewWhiteboard() + whiteboard.Suffix)
		if err != nil {
			a.finish(func() { a.notifyError(locales.ChooseNewFileFailed(), err) })
			return
		}
		a.finish(nil)
		a.onMain(func() {
			if path == "" {
				return
			}
			if !whiteboard.IsPath(path) {
				path = strings.TrimSuffix(path, markdownExtension(path)) + whiteboard.Suffix
			}
			a.createNoteAt(path, source, false)
		})
	}()
}

func (a *App) whiteboardDrop(e *mygo.FileDropEvent) {
	if !a.whiteboardVisible() || a.whiteboard.canvas == nil || a.busy {
		return
	}
	images := make([]string, 0, len(e.Paths))
	for _, path := range e.Paths {
		if drawapp.ImagePath(path) {
			images = append(images, path)
		}
	}
	if len(images) != 0 && a.whiteboard.canvas.DropWindowFiles(images, float32(e.X), float32(e.Y)) {
		return
	}
	a.openDropped(e.Paths)
}

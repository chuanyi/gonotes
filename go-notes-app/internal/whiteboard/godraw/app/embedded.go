// Upstream: https://github.com/egoist/godraw
// Original godraw code: copyright and licensing rights remain with the
// upstream rights holders. See godraw/UPSTREAM.md for attribution and changes.

package app

import (
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/whiteboard/godraw/doc"
)

// EmbeddedHistory lets an enclosing document editor own undo and redo.
type EmbeddedHistory struct {
	CanUndo, CanRedo func() bool
	Undo, Redo       func()
}

func (a *App) SetEmbeddedHistory(history EmbeddedHistory) {
	a.history = &history
	a.ed.SetExternalHistory()
}

func (a *App) canUndo() bool {
	if a.history != nil {
		return a.history.CanUndo()
	}
	return a.ed.CanUndo()
}

func (a *App) canRedo() bool {
	if a.history != nil {
		return a.history.CanRedo()
	}
	return a.ed.CanRedo()
}

func (a *App) undo() {
	if a.history != nil {
		a.history.Undo()
		return
	}
	a.ed.Undo()
}

func (a *App) redo() {
	if a.history != nil {
		a.history.Redo()
		return
	}
	a.ed.Redo()
}

func (a *App) Focus(c *ui.Context) { a.canvasHandle.Focus(c) }

// FinishDraft settles the working transaction before the host saves or
// replaces the document. A platform composition must finish first.
func (a *App) FinishDraft() bool {
	if a.Composing() || a.ed.InGesture() {
		return false
	}
	if a.opacityLive {
		a.opacityLive = false
		a.ed.CommitOpen()
	}
	if shape := a.ed.Doc.Shapes[a.ed.Editing]; shape != nil {
		text := shape.Text
		if shape.Type == doc.TypeFrame {
			text = shape.Name
		}
		if text != a.ed.EditText {
			a.ed.EditChanged()
		}
	}
	a.ed.StopEditing()
	if id := a.renamingPage; id != "" {
		a.renamingPage = ""
		a.ed.RenamePage(id, a.renameText)
	}
	return true
}

func (a *App) Composing() bool {
	return (a.ed.Editing != "" && a.composingText) || (a.renamingPage != "" && a.composingPage)
}

func (a *App) CloseOverlays() {
	a.geoOpen, a.pagesOpen, a.helpOpen, a.headsOpen, a.stylesOpen = false, false, false, false, false
}

// ReplaceDrawing reflects source edits or document undo in the same viewport.
func (a *App) ReplaceDrawing(d *doc.Drawing) {
	a.ed.Replace(d)
	a.opacityLive = false
	a.renamingPage = ""
	a.composingText, a.composingPage = false, false
	for id, src := range a.decoded {
		if asset := d.Assets[id]; asset == nil || asset.Src != src {
			delete(a.decoded, id)
			delete(a.bitmaps, id)
		}
	}
}

func ImagePath(path string) bool { return mimeOf(path) != "" }

// DropWindowFiles places images on the canvas if the drop was in its bounds.
func (a *App) DropWindowFiles(files []string, x, y float32) bool {
	r := a.canvasBounds
	if x < r.X || y < r.Y || x >= r.X+r.W || y >= r.Y+r.H {
		return false
	}
	a.DropFiles(files, float64(x-r.X), float64(y-r.Y))
	return true
}

// Consume editing keys during key-down so Windows skips the native Edit menu
// accelerator. Direct Edit menu actions still arrive as InputCommand.
func (a *App) editKeyDown(mods ui.Modifiers, key ui.Key) bool {
	if mods == ui.Cmd|ui.Shift && key == ui.KeyZ {
		return a.command("redo")
	}
	if mods != ui.Cmd {
		return false
	}
	switch key {
	case ui.KeyZ:
		return a.command("undo")
	case ui.KeyY:
		return a.command("redo")
	case ui.KeyX:
		return a.command("cut")
	case ui.KeyC:
		return a.command("copy")
	case ui.KeyV:
		return a.command("paste")
	case ui.KeyA:
		return a.command("selectAll")
	}
	return false
}

func (a *App) command(command string) bool {
	switch command {
	case "undo":
		a.undo()
	case "redo":
		a.redo()
	case "cut":
		if a.copySelection() {
			a.ed.Delete()
		}
	case "copy":
		a.copySelection()
	case "paste":
		a.paste()
	case "selectAll":
		a.ed.SelectAll()
	default:
		return false
	}
	return true
}

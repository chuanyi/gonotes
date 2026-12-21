// Upstream: https://github.com/egoist/godraw
// Original godraw code: copyright and licensing rights remain with the
// upstream rights holders. See godraw/UPSTREAM.md for attribution and changes.

package app

import (
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/whiteboard/godraw/doc"
	"go-notes-app/internal/whiteboard/godraw/editor"
	"go-notes-app/internal/whiteboard/godraw/geo"
	"go-notes-app/locales"
)

// shortcuts takes the keyboard. Keys that type stand down while something
// takes text.
func (a *App) shortcuts(c *ui.Context) {
	e := a.ed
	if e.Editing != "" {
		if c.Shortcut(0, ui.KeyEscape) || c.Shortcut(ui.Cmd, ui.KeyEnter) {
			e.StopEditing()
		}
		// Enter in a frame's name ends it, as it has but one line.
		if s := e.Doc.Shapes[e.Editing]; s != nil && s.Type == doc.TypeFrame && c.Shortcut(0, ui.KeyEnter) {
			e.StopEditing()
		}
		return
	}
	if a.renamingPage != "" || a.helpOpen {
		return
	}
	cmd := ui.Cmd
	shift := ui.Shift
	alt := ui.Alt

	// Tools.
	for _, k := range []struct {
		key  ui.Key
		tool editor.Tool
	}{
		{ui.KeyV, editor.ToolSelect}, {ui.KeyH, editor.ToolHand}, {ui.KeyD, editor.ToolDraw}, {ui.KeyB, editor.ToolDraw},
		{ui.KeyE, editor.ToolEraser}, {ui.KeyA, editor.ToolArrow}, {ui.KeyT, editor.ToolText}, {ui.KeyN, editor.ToolNote},
		{ui.KeyL, editor.ToolLine}, {ui.KeyF, editor.ToolFrame}, {ui.KeyK, editor.ToolLaser},
	} {
		if c.Shortcut(0, k.key) {
			e.SetTool(k.tool)
		}
	}
	if c.Shortcut(shift, ui.KeyD) {
		e.SetTool(editor.ToolHighlight)
	}
	if c.Shortcut(0, ui.KeyR) {
		e.SetGeoTool("rectangle")
	}
	if c.Shortcut(0, ui.KeyO) {
		e.SetGeoTool("ellipse")
	}
	if c.Shortcut(0, ui.KeyQ) {
		e.ToolLocked = !e.ToolLocked
	}
	if c.Shortcut(cmd, ui.KeyU) {
		a.InsertImageFromDialog()
	}

	// Editing.
	if a.history == nil {
		if c.Shortcut(cmd, ui.KeyZ) {
			a.undo()
		}
		if c.Shortcut(cmd|shift, ui.KeyZ) || c.Shortcut(cmd, ui.KeyY) {
			a.redo()
		}
		if c.Shortcut(cmd, ui.KeyA) {
			e.SelectAll()
		}
		if c.Shortcut(cmd, ui.KeyC) {
			a.copySelection()
		}
		if c.Shortcut(cmd, ui.KeyX) && a.copySelection() {
			e.Delete()
		}
		if c.Shortcut(cmd, ui.KeyV) {
			a.paste()
		}
	}
	if c.Shortcut(0, ui.KeyBackspace) || c.Shortcut(0, ui.KeyDelete) {
		e.Delete()
	}
	if c.Shortcut(cmd, ui.KeyD) {
		e.Duplicate()
	}
	if c.Shortcut(cmd, ui.KeyG) {
		e.Group()
	}
	if c.Shortcut(cmd|shift, ui.KeyG) {
		e.Ungroup()
	}
	if c.Shortcut(shift, ui.KeyL) {
		e.ToggleLock()
	}
	if c.Shortcut(0, ui.KeyEscape) {
		e.Cancel()
	}
	if c.Shortcut(0, ui.KeyEnter) {
		if ids := e.Selection(); len(ids) == 1 {
			if s := e.Doc.Shapes[ids[0]]; s != nil && s.Type != doc.TypeGroup && s.Type != doc.TypeDraw && s.Type != doc.TypeHighlight && s.Type != doc.TypeLine && s.Type != doc.TypeImage {
				e.StartEditing(ids[0])
			}
		}
	}

	// Order. Brackets go by what the keys type on the layout.
	if c.Shortcut(0, ui.KeyBracketRight) {
		e.Reorder("forward")
	}
	if c.Shortcut(0, ui.KeyBracketLeft) {
		e.Reorder("backward")
	}
	if c.Shortcut(cmd, ui.KeyBracketRight) {
		e.Reorder("front")
	}
	if c.Shortcut(cmd, ui.KeyBracketLeft) {
		e.Reorder("back")
	}

	// Align and flip.
	if c.Shortcut(alt, ui.KeyA) {
		e.Align("left")
	}
	if c.Shortcut(alt, ui.KeyH) {
		e.Align("center-h")
	}
	if c.Shortcut(alt, ui.KeyD) {
		e.Align("right")
	}
	if c.Shortcut(alt, ui.KeyW) {
		e.Align("top")
	}
	if c.Shortcut(alt, ui.KeyV) {
		e.Align("center-v")
	}
	if c.Shortcut(alt, ui.KeyS) {
		e.Align("bottom")
	}
	if c.Shortcut(shift, ui.KeyH) {
		e.Flip(true)
	}
	if c.Shortcut(shift, ui.KeyV) {
		e.Flip(false)
	}

	// Nudge. A held arrow repeats.
	step := 1.0
	for _, k := range []struct {
		key ui.Key
		d   geo.Vec
	}{{ui.KeyLeft, geo.V(-1, 0)}, {ui.KeyRight, geo.V(1, 0)}, {ui.KeyUp, geo.V(0, -1)}, {ui.KeyDown, geo.V(0, 1)}} {
		if c.Shortcut(0, k.key) {
			e.Nudge(k.d.Mul(step))
		}
		if c.Shortcut(shift, k.key) {
			e.Nudge(k.d.Mul(10))
		}
	}

	// View.
	if c.Shortcut(cmd, ui.KeyEqual) || c.Shortcut(cmd|shift, ui.KeyEqual) {
		e.ZoomIn()
	}
	if c.Shortcut(cmd, ui.KeyMinus) {
		e.ZoomOut()
	}
	if c.Shortcut(cmd, ui.Key0) || c.Shortcut(shift, ui.Key0) {
		e.ResetZoom()
	}
	if c.Shortcut(shift, ui.Key1) {
		e.ZoomToFit()
	}
	if c.Shortcut(shift, ui.Key2) {
		e.ZoomToSelection()
	}
	if c.Shortcut(cmd, ui.KeySlash) {
		a.ToggleDark()
	}
	if c.Shortcut(shift, ui.KeySlash) {
		a.helpOpen = true
	}
	if c.Shortcut(cmd, ui.KeyPeriod) {
		e.FocusMode = !e.FocusMode
	}
	if c.Shortcut(cmd, ui.KeyQuote) {
		e.Grid = !e.Grid
	}
}

// ToggleDark goes between the light and dark themes.
func (a *App) ToggleDark() {
	if a.ed.DarkMode {
		a.theme = "light"
	} else {
		a.theme = "dark"
	}
}

// SetTheme sets the theme: "light", "dark", or "" as the system has it.
func (a *App) SetTheme(t string) { a.theme = t }

// ThemeName returns the theme setting.
func (a *App) ThemeName() string { return a.theme }

// contextMenu builds the canvas's right-click menu.
func (a *App) contextMenu(m *ui.Menu) {
	e := a.ed
	has := len(e.Selection()) > 0
	if m.Item(locales.Cut()).Disabled(!has).Shortcut(ui.Cmd, ui.KeyX).Chosen() {
		if a.copySelection() {
			e.Delete()
		}
	}
	if m.Item(locales.Copy()).Disabled(!has).Shortcut(ui.Cmd, ui.KeyC).Chosen() {
		a.copySelection()
	}
	if m.Item(locales.Paste()).Shortcut(ui.Cmd, ui.KeyV).Chosen() {
		a.paste()
	}
	if m.Item(locales.WbDuplicate()).Disabled(!has).Shortcut(ui.Cmd, ui.KeyD).Chosen() {
		e.Duplicate()
	}
	m.Separator()
	if m.Item(locales.WbGroup()).Disabled(!e.CanGroup()).Shortcut(ui.Cmd, ui.KeyG).Chosen() {
		e.Group()
	}
	if m.Item(locales.WbUngroup()).Disabled(!e.CanUngroup()).Shortcut(ui.Cmd|ui.Shift, ui.KeyG).Chosen() {
		e.Ungroup()
	}
	m.Submenu(locales.WbArrange(), func(m *ui.Menu) {
		if m.Item(locales.WbBringToFront()).Disabled(!has).Shortcut(ui.Cmd, ui.KeyBracketRight).Chosen() {
			e.Reorder("front")
		}
		if m.Item(locales.WbBringForward()).Disabled(!has).Shortcut(0, ui.KeyBracketRight).Chosen() {
			e.Reorder("forward")
		}
		if m.Item(locales.WbSendBackward()).Disabled(!has).Shortcut(0, ui.KeyBracketLeft).Chosen() {
			e.Reorder("backward")
		}
		if m.Item(locales.WbSendToBack()).Disabled(!has).Shortcut(ui.Cmd, ui.KeyBracketLeft).Chosen() {
			e.Reorder("back")
		}
	})
	many := len(e.Selection()) > 1
	m.Submenu(locales.WbAlign(), func(m *ui.Menu) {
		for _, it := range []struct{ label, how string }{
			{locales.WbLeft(), "left"}, {locales.WbCenterHorizontally(), "center-h"}, {locales.WbRight(), "right"},
			{locales.WbTop(), "top"}, {locales.WbCenterVertically(), "center-v"}, {locales.WbBottom(), "bottom"},
		} {
			if m.Item(it.label).Disabled(!many).Chosen() {
				e.Align(it.how)
			}
		}
		m.Separator()
		if m.Item(locales.WbDistributeHorizontally()).Disabled(len(e.Selection()) < 3).Chosen() {
			e.Distribute(true)
		}
		if m.Item(locales.WbDistributeVertically()).Disabled(len(e.Selection()) < 3).Chosen() {
			e.Distribute(false)
		}
	})
	if m.Item(locales.WbFlipHorizontal()).Disabled(!has).Shortcut(ui.Shift, ui.KeyH).Chosen() {
		e.Flip(true)
	}
	if m.Item(locales.WbFlipVertical()).Disabled(!has).Shortcut(ui.Shift, ui.KeyV).Chosen() {
		e.Flip(false)
	}
	if m.Item(locales.WbToggleLock()).Disabled(!has).Shortcut(ui.Shift, ui.KeyL).Chosen() {
		e.ToggleLock()
	}
	if pages := e.Pages(); len(pages) > 1 {
		m.Submenu(locales.WbMoveToPage(), func(m *ui.Menu) {
			for _, p := range pages {
				if m.Item(p.Name).Disabled(!has || p.ID == e.Page).Chosen() {
					e.MoveToPage(p.ID)
				}
			}
		})
	}
	m.Separator()
	if m.Item(locales.ExportPNG()).Chosen() {
		a.ExportPNG()
	}
	if m.Item(locales.ExportSVG()).Chosen() {
		a.ExportSVG()
	}
	m.Separator()
	if m.Item(locales.Delete()).Disabled(!has).Shortcut(0, ui.KeyBackspace).Chosen() {
		e.Delete()
	}
}

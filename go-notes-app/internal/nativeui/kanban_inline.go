package nativeui

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/kanban"
	"go-notes-app/internal/mdedit"
	"go-notes-app/locales"
)

type kanbanPosition struct {
	column, card int
}

var kanbanTitle = kanbanPosition{-1, -1}

func columnPosition(col int) kanbanPosition { return kanbanPosition{col, -1} }

type kanbanDraft struct {
	position                 kanbanPosition
	value, label, problem    string
	adding, composing, focus bool
	caret                    int
	revision                 uint64
	action                   draftAction
	editor                   *mdedit.Editor
}

func (d *kanbanDraft) text() string {
	if d.editor != nil {
		return d.editor.Source()
	}
	return d.value
}

type draftAction uint8

const (
	draftIdle draftAction = iota
	draftSubmit
	draftCancel
	draftBlur
)

// A draft lives in the native text control until it is accepted as one edit of
// the Markdown. In-progress IME and local undo belong to that control.
func (a *App) beginKanbanDraft(pos kanbanPosition, value, label string, adding bool, caret int) {
	if a.busy || !a.finishKanbanDraft(true, false) {
		return
	}
	if adding {
		board, err := a.kanbanBoard()
		if err != nil {
			return
		}
		if pos.card < 0 {
			pos = columnPosition(len(board.Columns))
			a.kanban.reveal = &pos
		} else {
			pos.card = len(board.Columns[pos.column].Cards)
		}
	}
	draft := &kanbanDraft{position: pos, value: value, label: label,
		adding: adding, revision: a.docRevision, focus: true, caret: caret}
	if pos.card >= 0 {
		draft.editor = mdedit.NewInline(value, mdedit.Options{
			FontSize: float32(a.fontSize), LineHeight: float32(a.lineHeight),
			Label: label, Invalidate: a.invalidate, OnLink: a.openLink,
			OnChange: func() { draft.problem = "" },
		})
		if caret < 0 {
			caret = len(value)
		}
		draft.editor.Select(caret, caret)
	}
	a.kanban.draft = draft
	a.invalidate()
}

func (a *App) finishKanbanDraft(implicit, restoreFocus bool) bool {
	d := a.kanban.draft
	if d == nil {
		return true
	}
	if d.composing || d.editor != nil && d.editor.Composing() || a.busy {
		return false
	}
	if d.revision != a.docRevision {
		d.problem = locales.KanbanEditingConflict()
		a.invalidate()
		return false
	}
	value := strings.TrimSpace(d.text())
	if d.adding && implicit && value == "" {
		a.closeKanbanDraft(restoreFocus)
		return true
	}
	if value == "" || strings.ContainsAny(value, "\r\n") {
		d.problem = locales.KanbanSingleLine()
		a.invalidate()
		return false
	}
	board, parseErr := a.kanbanBoard()
	if parseErr != nil {
		d.problem = parseErr.Error()
		a.invalidate()
		return false
	}
	pos := d.position
	var next string
	switch {
	case d.adding && pos.card < 0:
		next = board.AddColumn(value)
	case d.adding:
		next = board.AddCard(pos.column, value)
	case pos == kanbanTitle:
		next = board.Rename(board.Title, value)
	case pos.card < 0:
		next = board.Rename(board.Columns[pos.column].Title, value)
	default:
		next = board.Rename(board.Columns[pos.column].Cards[pos.card], value)
	}
	if err := a.commitKanban(d.revision, next); err != nil {
		d.problem = err.Error()
		a.invalidate()
		return false
	}
	if d.adding {
		if pos.card >= 0 {
			pos.card = 0
			d.position = pos
		}
		a.kanban.reveal = &pos
	}
	a.closeKanbanDraft(restoreFocus)
	return true
}

func (a *App) closeKanbanDraft(restoreFocus bool) {
	if d := a.kanban.draft; d != nil {
		if restoreFocus {
			pos := d.position
			if d.adding {
				if board, err := a.kanbanBoard(); err == nil && pos.column >= len(board.Columns) {
					pos = kanbanTitle
				} else if err == nil && pos.card >= len(board.Columns[pos.column].Cards) {
					pos = columnPosition(pos.column)
				}
			}
			a.kanban.focus = &pos
		}
		a.kanban.draft = nil
		a.invalidate()
	}
}

func (a *App) updateKanbanDraft() {
	d := a.kanban.draft
	if d == nil {
		return
	}
	action := d.action
	d.action = draftIdle
	switch action {
	case draftSubmit:
		a.finishKanbanDraft(false, true)
	case draftCancel:
		a.closeKanbanDraft(true)
	case draftBlur:
		a.finishKanbanDraft(true, false)
	}
}

func (a *App) kanbanDraftAt(pos kanbanPosition) *kanbanDraft {
	if d := a.kanban.draft; d != nil && d.position == pos {
		return d
	}
	return nil
}

func (a *App) kanbanInput(c *ui.Context, d *kanbanDraft, size, lineHeight float32, weight int) {
	t := c.Theme()
	ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
		input := ui.TextAreaBase(c, &d.value).Label(d.label).FillWidth().
			FontSize(size).FontWeight(weight).LineHeight(lineHeight).Padding(0).Lines(1, 30).
			TextColor(t.Text).Invalid(d.problem != "").
			OnTextKey(func(key ui.TextKey) bool {
				switch key.Key {
				case ui.KeyEnter:
					d.value, d.action = key.Text(), draftSubmit
				case ui.KeyEscape:
					d.action = draftCancel
				default:
					return false
				}
				return true
			})
		d.composing = input.Composing()
		if input.Changed() {
			d.problem = ""
		}
		if d.focus && d.caret >= 0 {
			input.SetTextSelection(d.caret, d.caret)
		}
		a.kanbanInputFocus(input, d)
		if d.problem != "" {
			ui.Text(c, d.problem).FontSize(11).TextColor(t.Danger)
		}
	})
}

func (a *App) kanbanInputFocus(el ui.Element, d *kanbanDraft) {
	if d.focus {
		el.ScrollIntoView().Focus()
		d.focus = false
	} else if el.FocusLeft() && d.action == draftIdle {
		d.action = draftBlur
	}
}

func (a *App) kanbanDocumentCommand(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputCommand || a.kanban.draft != nil || a.kanban.dialog.open || a.busy {
		return false
	}
	switch ev.Text {
	case "undo":
		a.kanbanUndo(false)
	case "redo":
		a.kanbanUndo(true)
	default:
		return false
	}
	return true
}

func (a *App) kanbanFocus(el ui.Element, pos kanbanPosition) {
	el.HandleInput(a.kanbanDocumentCommand)
	if a.kanban.focus != nil && *a.kanban.focus == pos {
		el.Focus()
		a.kanban.focus = nil
	}
}

func kanbanClickRelease(bounds ui.Rect, ev ui.InputEvent) bool {
	if ev.Kind != ui.InputPointerUp || ev.Canceled || ev.Button != 0 {
		return false
	}
	return ev.X >= 0 && ev.Y >= 0 && ev.X < bounds.W && ev.Y < bounds.H
}

func kanbanEditGesture(bounds ui.Rect, ev ui.InputEvent) bool {
	if ev.Kind == ui.InputKeyDown {
		return !ev.Repeat && ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace)
	}
	// A drag can start on either press. Only edit once the second click
	// has been released, after the toolkit has ruled out a drag.
	return ev.Clicks == 2 && ev.Mods&ui.Cmd == 0 && kanbanClickRelease(bounds, ev)
}

func (a *App) kanbanCardText(c *ui.Context, pos kanbanPosition, entry kanban.Entry) {
	label := locales.EditCard()
	// Give the preview and editor the same field identity so the editor
	// can use the field's measured width on its first frame.
	if draft := a.kanbanDraftAt(pos); draft != nil {
		field := ui.Column(c).Key("card-text").Grow(1).MinWidth(0).Gap(3)
		width := field.LayoutBounds().W
		field.Children(func() {
			el := draft.editor.InlineView(c, width, func(key ui.Key) bool {
				if key == ui.KeyEnter {
					draft.action = draftSubmit
				} else {
					draft.action = draftCancel
				}
				a.invalidate()
				return true
			})
			a.kanbanInputFocus(el, draft)
			if draft.problem != "" {
				ui.Text(c, draft.problem).FontSize(11).TextColor(c.Theme().Danger)
			}
		})
		return
	}
	button := ui.ButtonBase(c).Key("card-text").Grow(1).MinWidth(0).Padding(0).Justify(ui.Start).
		Cursor(ui.CursorGrab).Label(label + " " + entry.Text)
	a.kanbanFocus(button, pos)
	preview := a.kanban.previews.Line(entry.Text)
	var text ui.Element
	button.Children(func() { text = preview.View(c) })
	bounds, textBounds := button.LayoutBounds(), text.LayoutBounds()
	button.HandleInput(func(ev ui.InputEvent) bool {
		linkClick := kanbanClickRelease(bounds, ev) && ev.Clicks == 1 && ev.Mods&ui.Cmd != 0
		if !linkClick && !kanbanEditGesture(bounds, ev) {
			return a.kanbanDocumentCommand(ev)
		}
		caret := len(entry.Text)
		if ev.Kind == ui.InputPointerUp && textBounds.W > 0 {
			x, y := ev.X+bounds.X-textBounds.X, ev.Y+bounds.Y-textBounds.Y
			at, link := preview.At(x, y, textBounds.W)
			if linkClick {
				if link != "" {
					a.openLink(link)
				}
				return true
			}
			caret = at
		}
		if !linkClick {
			a.beginKanbanDraft(pos, entry.Text, label, false, caret)
		}
		return true
	})
}

func (a *App) kanbanEditText(c *ui.Context, pos kanbanPosition, entry kanban.Entry, label string, size, lineHeight float32, weight int) {
	if draft := a.kanbanDraftAt(pos); draft != nil {
		a.kanbanInput(c, draft, size, lineHeight, weight)
		return
	}
	button := ui.ButtonBase(c).Grow(1).MinWidth(0).Padding(0).Justify(ui.Start).
		Cursor(ui.CursorText).Label(label + " " + entry.Text)
	a.kanbanFocus(button, pos)
	var text ui.Element
	button.Children(func() {
		text = ui.Text(c, entry.Text).FillWidth().FontSize(size).FontWeight(weight).LineHeight(lineHeight).
			SingleLine().Ellipsis("…").Tooltip(entry.Text)
	})
	bounds, textBounds := button.LayoutBounds(), text.LayoutBounds()
	font := ui.Font{Family: c.Theme().Font, Size: size, Weight: weight, LineHeight: lineHeight}
	edit := func(x, y float32, pointer bool) {
		caret := utf8.RuneCountInString(entry.Text)
		if pointer && textBounds.W > 0 {
			layout := ui.ShapeText(entry.Text, font, textBounds.W)
			idx := layout.IndexAt(ui.Point{X: x, Y: y})
			caret = 0
			for _, r := range entry.Text {
				idx -= max(1, utf16.RuneLen(r))
				if idx < 0 {
					break
				}
				caret++
			}
		}
		a.beginKanbanDraft(pos, entry.Text, label, false, caret)
	}
	if pos == kanbanTitle {
		button.OnClick(func() { edit(text.PointerPosition()) })
	} else {
		button.Cursor(ui.CursorGrab).HandleInput(func(ev ui.InputEvent) bool {
			if !kanbanEditGesture(bounds, ev) {
				return a.kanbanDocumentCommand(ev)
			}
			edit(ev.X+bounds.X-textBounds.X, ev.Y+bounds.Y-textBounds.Y, ev.Kind == ui.InputPointerUp)
			return true
		})
	}
}

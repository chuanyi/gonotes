package nativeui

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/kanban"
	"go-notes-app/internal/mdedit"
	"go-notes-app/locales"
)

const (
	kanbanColumnWidth    = 244
	kanbanMinColumnWidth = 228
	kanbanBoardInset     = 14
	kanbanGutter         = 12
)

type kanbanViewState struct {
	source, pendingBoard, previousSource bool
	parsed                               bool
	revision                             uint64
	board                                *kanban.Board
	formatErr                            *kanban.FormatError
	showFormatError                      bool
	scroll                               ui.ScrollState
	reveal, focus, match                 *kanbanPosition
	draft                                *kanbanDraft
	previews                             mdedit.InlinePreviews
	boardFocus                           ui.Handle
	dialog                               kanbanEditDialog
}

type kanbanEditDialog struct {
	open     bool
	column   int
	revision uint64
}

func (a *App) kanbanBoard() (*kanban.Board, *kanban.FormatError) {
	k := &a.kanban
	if !k.parsed || k.revision != a.docRevision {
		k.board, k.formatErr = kanban.Parse(a.source)
		k.revision, k.parsed = a.docRevision, true
	}
	return k.board, k.formatErr
}

func (a *App) loadKanban(wasKanban bool) {
	if !wasKanban && !kanban.IsPath(a.path) {
		return
	}
	previous := a.ed.SourceMode()
	if wasKanban {
		previous = a.kanban.previousSource
	}
	a.kanban = kanbanViewState{previousSource: previous}
	isBoard := kanban.IsPath(a.path)
	a.ed.SetSourceMode(isBoard || previous)
	if isBoard {
		_, err := a.kanbanBoard()
		a.kanban.source = err != nil
		a.kanban.showFormatError = err != nil
		if err != nil {
			a.formatNotice(locales.KanbanOpenedInSource(), err)
		} else {
			pos := kanbanTitle
			a.kanban.focus = &pos
		}
	}
}

func (a *App) newKanbanIn(dir string, rename bool) {
	if a.busy || !a.finishKanbanDraft(true, false) {
		return
	}
	if dir == "" && a.path != "" {
		dir = filepath.Dir(a.path)
	}
	if dir != "" {
		a.createNoteIn(dir, locales.NewKanban(), kanban.Suffix, locales.KanbanTemplate(), rename)
		return
	}
	a.chooseNewKanbanPath()
}

func (a *App) showKanbanSource() {
	a.kanban.match = nil
	a.kanban.pendingBoard = false
	a.kanban.showFormatError = false
	a.kanban.source = true
	a.ed.Focus()
}

func (a *App) showKanbanBoard() {
	if a.ed.Composing() {
		a.kanban.pendingBoard = true
		return
	}
	a.kanban.pendingBoard = false
	_, err := a.kanbanBoard()
	a.kanban.source = err != nil
	a.kanban.showFormatError = err != nil
	if err != nil {
		a.formatNotice(locales.KanbanCannotReturn(), err)
		a.ed.Focus()
	} else {
		pos := kanbanTitle
		a.kanban.focus = &pos
	}
	a.invalidate()
}

func (a *App) kanbanOutline(offset int) bool {
	if !kanban.IsPath(a.path) || a.kanban.source {
		return false
	}
	board, err := a.kanbanBoard()
	if err != nil {
		return false
	}
	line := strings.LastIndexByte(a.source[:offset], '\n') + 1
	for i, col := range board.Columns {
		if line == col.Title.Offset {
			pos := columnPosition(i)
			a.kanban.reveal = &pos
			a.invalidate()
			return true
		}
	}
	return line == board.Title.Offset
}

func (a *App) revealKanbanHit(offset int) bool {
	if !kanban.IsPath(a.path) || a.kanban.source {
		return false
	}
	board, err := a.kanbanBoard()
	if err != nil {
		return false
	}
	pos := kanbanTitle
	for col, column := range board.Columns {
		if column.Title.Offset <= offset {
			pos = columnPosition(col)
		}
		for i, card := range column.Cards {
			if card.ContainsOffset(offset) {
				pos = kanbanPosition{col, i}
				break
			}
		}
		if pos.column == col && pos.card >= 0 {
			break
		}
	}
	a.kanban.match, a.kanban.reveal, a.kanban.focus = &pos, &pos, &pos
	a.invalidate()
	return true
}

func (a *App) kanbanContent(c *ui.Context) {
	if a.kanban.pendingBoard && !a.ed.Composing() {
		a.showKanbanBoard()
	}
	if a.kanban.source {
		a.kanbanSourceContent(c)
		return
	}
	board, err := a.kanbanBoard()
	if err != nil {
		// Undo can bring back an invalid revision while the board is open.
		a.kanban.source = true
		a.kanban.showFormatError = true
		a.formatNotice(locales.ReturnedToKanbanSource(), err)
		a.ed.Focus()
		a.kanbanSourceContent(c)
		return
	}
	a.kanban.previews.Prepare(c.Theme(), float32(a.fontSize), float32(a.lineHeight), a.docRevision)
	ui.Column(c).Key("kanban-board").Grow(1).MinHeight(0).Focusable().
		Bind(&a.kanban.boardFocus).HandleInput(a.kanbanDocumentCommand).Children(func() {
		a.kanbanToolbar(c, board)
		a.kanbanColumns(c, board)
	})
	a.updateKanbanDraft()
}

func (a *App) kanbanSourceContent(c *ui.Context) {
	k := &a.kanban
	if err := k.formatErr; k.showFormatError && k.revision == a.docRevision && err != nil {
		t := c.Theme()
		ui.Row(c).Shrink(0).Padding(8, 20).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, err.Error()).Grow(1).MinWidth(0).FontSize(12).TextColor(t.Danger)
			ui.Button(c, locales.LocateSource()).OnClick(func() {
				a.ed.ScrollToOffset(err.Offset)
				a.ed.Focus()
			})
		})
	}
	// A format message may come and go while the editor owns the text focus.
	// Keep the editor's UI identity independent of that sibling.
	ui.Column(c).Key("kanban-source-editor").Grow(1).MinHeight(0).Children(func() {
		a.ed.View(c).Grow(1)
	})
}

func (a *App) kanbanToolbar(c *ui.Context, board *kanban.Board) {
	ui.Row(c).Padding(9, 20, 13, 20).Shrink(0).Gap(12).AlignItems(ui.Center).Children(func() {
		a.kanbanEditText(c, kanbanTitle, board.Title, locales.EditBoardTitle(), 20, 1.35, 650)
		a.kanbanIcon(c, iconKanbanAddColumn, locales.AddColumn(), func() {
			pos := columnPosition(len(board.Columns))
			a.beginKanbanDraft(pos, "", locales.ColumnName(), true, 0)
		})
	})
}

func (a *App) kanbanIcon(c *ui.Context, icon *ui.SVG, label string, click func()) ui.Element {
	t := c.Theme()
	button := ui.ButtonBase(c).Size(27, 27).Shrink(0).Center().Radius(5).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer).Disabled(a.busy).
		HandleInput(a.kanbanDocumentCommand).OnClick(click)
	if button.Hovered() {
		button.Background(t.SurfaceHover)
	}
	button.Children(func() { ui.Icon(c, icon).Size(16, 16).TextColor(t.TextMuted) })
	return button
}

type kanbanColumnDrag struct {
	revision uint64
	column   int
}

type kanbanCardDrag struct {
	revision     uint64
	column, card int
}

type kanbanDrop struct {
	dragging bool
	apply    func()
}

func (a *App) kanbanColumns(c *ui.Context, board *kanban.Board) {
	var drop kanbanDrop
	revision := a.docRevision
	reveal := a.kanban.reveal
	a.kanban.reveal = nil
	count := len(board.Columns)
	newColumn := a.kanbanDraftAt(columnPosition(count))
	if newColumn != nil {
		count++
	}
	windowWidth, _ := c.Size()
	columnWidth := float32(kanbanColumnWidth)
	if count > 0 {
		available := windowWidth - a.panelW - 2*(canvasPadding+cardBorder+kanbanBoardInset)
		fit := (available - float32(count+1)*kanbanGutter) / float32(count)
		if fit >= kanbanMinColumnWidth {
			columnWidth = min(columnWidth, fit)
		}
	}
	container := ui.ScrollHorizontal(c).Key("kanban-columns").Grow(1).MinWidth(0).MinHeight(0).
		KeepScrollbars(true).Padding(0, kanbanBoardInset, 12, kanbanBoardInset).TrackScroll(&a.kanban.scroll).
		OnClick(func() { a.kanban.boardFocus.Focus() })
	container.Children(func() {
		if len(board.Columns) == 0 && a.kanbanDraftAt(columnPosition(0)) == nil {
			ui.Button(c, locales.AddFirstColumn()).OnClick(func() {
				pos := columnPosition(0)
				a.beginKanbanDraft(pos, "", locales.ColumnName(), true, 0)
			})
		}
		for i := range board.Columns {
			a.kanbanColumnDrop(c, board, i, &drop)
			a.kanbanColumn(c, board, i, columnWidth, reveal, &drop)
		}
		a.kanbanColumnDrop(c, board, len(board.Columns), &drop)
		if newColumn != nil && newColumn.adding {
			a.kanbanColumnShell(c, len(board.Columns), columnWidth).Children(func() {
				a.kanbanInput(c, newColumn, 14, 1.4, 620)
			})
		}
	})
	x, _, over := container.PointerPosition()
	if drop.dragging && over && !a.busy {
		const edge = 40
		width := container.Bounds().W
		scroll := &a.kanban.scroll
		var dx float32
		switch {
		case x < edge:
			dx = -(edge - x) / 3
		case x > width-edge:
			dx = (x - width + edge) / 3
		}
		if next := max(0, min(scroll.X+dx, scroll.MaxX)); next != scroll.X {
			scroll.X = next
			a.invalidate()
		}
	}
	if drop.apply != nil && revision == a.docRevision && a.kanban.draft == nil {
		drop.apply()
	}
}

func (a *App) kanbanColumnDrop(c *ui.Context, board *kanban.Board, before int, drop *kanbanDrop) {
	zone := ui.Column(c).Key(fmt.Sprintf("col-gap-%d", before)).Width(kanbanGutter).FillHeight().Shrink(0).
		AlignItems(ui.Center)
	if d, ok := ui.Drop[kanbanColumnDrag](zone); ok && d.revision == a.docRevision {
		drop.apply = func() { a.moveKanbanColumn(board, d.column, before) }
	}
	if d, ok := ui.DragOver[kanbanColumnDrag](zone); ok && d.revision == a.docRevision &&
		d.column != before && d.column+1 != before {
		zone.Children(func() {
			ui.Box(c).Width(2).FillHeight().Radius(1).Background(c.Theme().Accent)
		})
	}
}

func (a *App) kanbanColumnShell(c *ui.Context, col int, width float32) ui.Element {
	t := c.Theme()
	return ui.Column(c).Key(fmt.Sprintf("kanban-col-%d", col)).Width(width).
		FillHeight().Shrink(0).MinHeight(0).Padding(8).Radius(8).Background(t.Surface).Border(1, t.Border)
}

func (a *App) kanbanColumn(c *ui.Context, board *kanban.Board, col int, width float32, reveal *kanbanPosition, drop *kanbanDrop) {
	t, column := c.Theme(), board.Columns[col]
	pos := columnPosition(col)
	wrapper := a.kanbanColumnShell(c, col, width)
	if reveal != nil && *reveal == pos {
		wrapper.ScrollIntoView()
	}
	if a.kanban.match != nil && *a.kanban.match == pos {
		wrapper.Border(1, t.Accent)
	}
	wrapper.Children(func() {
		header := ui.Row(c).Key("column-header").
			MinHeight(31).Shrink(0).AlignItems(ui.Center).Gap(3).Padding(0, 0, 5, 0)
		editing := a.kanbanDraftAt(pos) != nil
		if !editing {
			// MyGo snapshots the drag source including its children. Let the
			// column own the drag so the preview includes the visible cards.
			header.Cursor(ui.CursorGrab)
			wrapper.Drag(kanbanColumnDrag{a.docRevision, col})
		}
		if wrapper.Dragging() {
			drop.dragging = true
			wrapper.Opacity(0.5)
		}
		header.Children(func() {
			handle := ui.Box(c).Size(15, 27).Shrink(0).Center().Label(locales.DragNamedColumn(column.Title.Text)).
				Tooltip(locales.DragColumn())
			if editing {
				handle.Opacity(0)
			}
			handle.Children(func() { ui.Icon(c, iconKanbanGrip).Size(13, 13).TextColor(t.TextMuted) })
			if d, ok := ui.Drop[kanbanColumnDrag](header); ok && d.revision == a.docRevision {
				before := a.kanbanColumnInsert(header, d.column, col)
				drop.apply = func() { a.moveKanbanColumn(board, d.column, before) }
			}
			if d, ok := ui.DragOver[kanbanColumnDrag](header); ok && d.revision == a.docRevision && d.column != col {
				header.Radius(5).Background(t.Selection)
			}
			a.kanbanEditText(c, pos, column.Title, locales.RenameColumn(), 14, 1.4, 620)
			ui.Textf(c, "%d", len(column.Cards)).FontSize(11).TextColor(t.TextMuted).Shrink(0)
			a.kanbanIcon(c, iconKanbanPlus, locales.AddCard(), func() {
				a.addKanbanCard(board, col)
			})
			a.kanbanMenu(c, locales.ColumnActions(column.Title.Text), true, func(m *ui.Menu) {
				if m.Item(locales.RenameColumn()).Chosen() {
					a.beginKanbanDraft(pos, column.Title.Text, locales.ColumnName(), false, -1)
				}
				if m.Item(locales.MoveLeft()).Disabled(col == 0).Chosen() {
					a.moveKanbanColumn(board, col, col-1)
				}
				if m.Item(locales.MoveRight()).Disabled(col == len(board.Columns)-1).Chosen() {
					a.moveKanbanColumn(board, col, col+2)
				}
				m.Separator()
				if m.Item(locales.DeleteColumn()).Chosen() && a.kanban.draft == nil {
					if len(column.Cards) == 0 {
						a.deleteKanbanColumn(board, col)
					} else {
						a.kanban.dialog = kanbanEditDialog{open: true, column: col, revision: a.docRevision}
					}
				}
			})
		})
		cards := ui.Scroll(c).Grow(1).MinHeight(0).FillWidth().Padding(0, 2).
			OnClick(func() { a.kanban.boardFocus.Focus() })
		a.kanbanCardTarget(cards, board, col, len(column.Cards), drop)
		if d, ok := ui.DragOver[kanbanCardDrag](cards); ok && d.revision == a.docRevision && d.column != col {
			cards.Radius(5).Background(t.Selection)
		}
		// Keep presses on empty list space from starting a column drag.
		cards.PointerPosition()
		cards.Children(func() {
			// Use a slot outside the existing cards so the draft never edits card zero.
			draftSlot := kanbanPosition{col, len(column.Cards)}
			if draft := a.kanbanDraftAt(draftSlot); draft != nil && draft.adding {
				ui.Row(c).Padding(7, 10).Radius(7).Background(t.Background).Border(1, t.Accent).Children(func() {
					a.kanbanCardText(c, draftSlot, kanban.Entry{})
				})
			} else if len(column.Cards) == 0 {
				ui.ButtonBase(c).Label(locales.AddCardToEmptyColumn()).FillWidth().Padding(9, 4).
					Radius(6).HandleInput(a.kanbanDocumentCommand).
					OnClick(func() { a.addKanbanCard(board, col) }).Children(func() {
					ui.Icon(c, iconKanbanPlus).Size(13, 13).TextColor(t.TextMuted)
					ui.Text(c, locales.AddCard()).FontSize(12).TextColor(t.TextMuted)
				})
			}
			for i, card := range column.Cards {
				a.kanbanCardDrop(c, board, col, i, false, drop)
				a.kanbanCard(c, board, col, i, card, reveal, drop)
			}
			a.kanbanCardDrop(c, board, col, len(column.Cards), true, drop)
		})
	})
}

func (a *App) addKanbanCard(board *kanban.Board, col int) {
	a.beginKanbanDraft(kanbanPosition{col, len(board.Columns[col].Cards)}, "", locales.CardContent(), true, 0)
}

func (a *App) kanbanColumnInsert(handle ui.Element, from, to int) int {
	x, _, _ := handle.PointerPosition()
	w := handle.Bounds().W
	if w == 0 && from < to || w > 0 && x >= w/2 {
		return to + 1
	}
	return to
}

func (a *App) kanbanCardDrop(c *ui.Context, board *kanban.Board, col, before int, tail bool, drop *kanbanDrop) {
	zone := ui.Column(c).Key(fmt.Sprintf("card-gap-%d", before)).FillWidth().Height(7).Shrink(0).Justify(ui.Center)
	if tail {
		zone.Height(28)
	}
	a.kanbanCardTarget(zone, board, col, before, drop)
	if d, ok := ui.DragOver[kanbanCardDrag](zone); ok && d.revision == a.docRevision &&
		(d.column != col || d.card != before && d.card+1 != before) {
		zone.Children(func() {
			ui.Box(c).FillWidth().Height(2).Radius(1).Background(c.Theme().Accent)
		})
	}
}

func (a *App) kanbanCardTarget(zone ui.Element, board *kanban.Board, col, before int, drop *kanbanDrop) {
	if d, ok := ui.Drop[kanbanCardDrag](zone); ok && d.revision == a.docRevision {
		drop.apply = func() { a.moveKanbanCard(board, d.column, d.card, col, before) }
	}
}

func (a *App) kanbanCard(c *ui.Context, board *kanban.Board, col, i int, card kanban.Entry, reveal *kanbanPosition, drop *kanbanDrop) {
	t := c.Theme()
	pos := kanbanPosition{col, i}
	row := ui.Row(c).Key(fmt.Sprintf("card-%d", i)).MinHeight(38).FillWidth().Shrink(0).
		AlignItems(ui.Start).Gap(2).Padding(6, 5, 6, 5).Radius(7).Border(1, t.Border).Background(t.Background)
	if reveal != nil && *reveal == pos {
		row.ScrollIntoView()
	}
	hovered := row.Hovered()
	focused := row.FocusWithin()
	draft := a.kanbanDraftAt(pos)
	if draft == nil {
		bounds := row.LayoutBounds()
		row.Cursor(ui.CursorGrab).Drag(kanbanCardDrag{a.docRevision, col, i}).
			HandleInput(func(ev ui.InputEvent) bool {
				if !kanbanEditGesture(bounds, ev) {
					return false
				}
				a.beginKanbanDraft(pos, card.Text, locales.EditCard(), false, -1)
				return true
			})
	}
	dragging := row.Dragging()
	if dragging {
		drop.dragging = true
		row.Opacity(0.65)
	}
	if a.kanban.match != nil && *a.kanban.match == pos {
		row.Background(t.Selection).Border(1, t.Accent)
	} else if draft != nil {
		row.Border(1, t.Accent)
	} else if hovered {
		row.Border(1, t.TextMuted)
	}
	if d, ok := ui.Drop[kanbanCardDrag](row); ok && d.revision == a.docRevision {
		_, y, _ := row.PointerPosition()
		before := i
		if y >= row.Bounds().H/2 {
			before++
		}
		drop.apply = func() { a.moveKanbanCard(board, d.column, d.card, col, before) }
	}
	row.Children(func() {
		if d, ok := ui.DragOver[kanbanCardDrag](row); ok && d.revision == a.docRevision && (d.column != col || d.card != i) {
			_, y, _ := row.PointerPosition()
			line := ui.Box(c).Absolute().Left(3).Right(3).Height(2).Background(t.Accent)
			if y < row.Bounds().H/2 {
				line.Top(0)
			} else {
				line.Bottom(0)
			}
			line.HitTest(func(float32, float32, ui.Rect) bool { return false })
		}
		handle := ui.Box(c).Size(15, 25).Shrink(0).Center().Label(locales.DragNamedCard(card.Text)).Tooltip(locales.DragCard())
		visible := a.kanban.draft == nil && (hovered || focused || dragging)
		handle.Children(func() {
			icon := ui.Icon(c, iconKanbanGrip).Size(13, 13).TextColor(t.TextMuted)
			if !visible {
				icon.Opacity(0)
			}
		})
		a.kanbanCardText(c, pos, card)
		build := func(m *ui.Menu) { a.kanbanCardMenu(m, board, pos) }
		a.kanbanMenu(c, locales.CardActions(card.Text), visible, build)
		if a.kanban.draft == nil {
			row.ContextMenu(build)
		}
	})
}

var (
	iconKanbanGrip      = lucide(`<path d="M9 5h.01M15 5h.01M9 12h.01M15 12h.01M9 19h.01M15 19h.01"/>`)
	iconKanbanPlus      = lucide(`<path d="M12 5v14M5 12h14"/>`)
	iconKanbanAddColumn = lucide(`<rect x="3" y="4" width="8" height="16" rx="2"/><path d="M17 8v8m-4-4h8"/>`)
)

func (a *App) kanbanMenu(c *ui.Context, label string, visible bool, build func(*ui.Menu)) {
	button := ui.ButtonBase(c).Size(23, 25).Shrink(0).Radius(5).Center().Label(label).
		Tooltip(label).Disabled(a.busy || a.kanban.draft != nil).HandleInput(a.kanbanDocumentCommand)
	open := ui.Local(button, "kanban-menu-open", func() bool { return false })
	if button.Hovered() {
		button.Background(c.Theme().SurfaceHover)
	}
	button.Children(func() {
		icon := ui.Text(c, "⋯").FontSize(15).TextColor(c.Theme().TextMuted)
		if !visible && !*open && !button.Focused() {
			icon.Opacity(0)
		}
	})
	button.PopoverMenuButton(build, ui.PopoverMenuButtonOptions{Open: open})
}

func (a *App) kanbanCardMenu(m *ui.Menu, board *kanban.Board, pos kanbanPosition) {
	col, i := pos.column, pos.card
	cards := board.Columns[col].Cards
	if m.Item(locales.EditCard()).Chosen() {
		a.beginKanbanDraft(pos, cards[i].Text, locales.CardContent(), false, -1)
	}
	if m.Item(locales.MoveUp()).Disabled(i == 0).Chosen() {
		a.moveKanbanCard(board, col, i, col, i-1)
	}
	if m.Item(locales.MoveDown()).Disabled(i == len(cards)-1).Chosen() {
		a.moveKanbanCard(board, col, i, col, i+2)
	}
	if len(board.Columns) > 1 {
		m.Submenu(locales.MoveTo(), func(destinations *ui.Menu) {
			for target, column := range board.Columns {
				label := column.Title.Text
				for other, candidate := range board.Columns {
					if other != target && candidate.Title.Text == label {
						label = locales.ColumnMenuLabel(label, target+1)
						break
					}
				}
				if destinations.Item(label).Disabled(target == col).Chosen() {
					a.moveKanbanCard(board, col, i, target, len(column.Cards))
				}
			}
		})
	}
	m.Separator()
	if m.Item(locales.DeleteCard()).Chosen() {
		next := kanbanPosition{col, min(i, len(cards)-2)}
		a.applyKanbanAction(board.DeleteCard(col, i), next)
	}
}

func (a *App) moveKanbanCard(board *kanban.Board, col, card, toCol, before int) {
	index := before
	if col == toCol && card < index {
		index--
	}
	a.applyKanbanAction(board.MoveCard(col, card, toCol, before), kanbanPosition{toCol, index})
}

func (a *App) moveKanbanColumn(board *kanban.Board, col, before int) {
	index := before
	if col < index {
		index--
	}
	a.applyKanbanAction(board.MoveColumn(col, before), columnPosition(index))
}

func (a *App) deleteKanbanColumn(board *kanban.Board, col int) {
	pos := columnPosition(min(col, len(board.Columns)-2))
	a.applyKanbanAction(board.DeleteColumn(col), pos)
}

func (a *App) applyKanbanAction(source string, pos kanbanPosition) {
	if a.kanban.draft != nil || source == a.source {
		return
	}
	if err := a.commitKanban(a.docRevision, source); err != nil {
		a.notice(err.Error())
		return
	}
	a.kanban.reveal = &pos
	a.kanban.focus = &pos
}

func (a *App) kanbanDialog(c *ui.Context) {
	d := &a.kanban.dialog
	if !d.open {
		return
	}
	board, err := a.kanbanBoard()
	if err != nil || d.revision != a.docRevision {
		d.open = false
		return
	}
	ui.Modal(c, &d.open, func() {
		column := board.Columns[d.column]
		ui.Text(c, locales.DeleteColumn()).FontSize(14).FontWeight(600)
		ui.Text(c, locales.DeleteColumnConfirm(column.Title.Text, len(column.Cards))).FontSize(12)
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			ui.Button(c, locales.Cancel()).OnClick(func() { d.open = false })
			ui.PrimaryButton(c, locales.Delete()).Disabled(a.busy).OnClick(func() {
				d.open = false
				a.deleteKanbanColumn(board, d.column)
			})
		})
	}).Width(420)
}

func (a *App) commitKanban(revision uint64, source string) error {
	if a.busy || revision != a.docRevision || !kanban.IsPath(a.path) {
		return errors.New(locales.KanbanRetry())
	}
	if source == a.source {
		return nil
	}
	board, err := kanban.Parse(source)
	if err != nil {
		return err
	}
	a.editDoc(source)
	a.kanban.board, a.kanban.formatErr = board, nil
	a.kanban.revision, a.kanban.parsed = a.docRevision, true
	return nil
}

func (a *App) kanbanUndo(redo bool) {
	if a.busy || a.kanban.draft != nil {
		return
	}
	var changed bool
	if redo {
		changed = a.ed.Redo()
	} else {
		changed = a.ed.Undo()
	}
	if changed {
		// The focused card can disappear when its creation is undone.
		pos := kanbanTitle
		a.kanban.focus = &pos
		a.invalidate()
	}
}

func (a *App) chooseNewKanbanPath() {
	a.startBusy()
	go func() {
		path, err := a.chooseSavePath(locales.NewKanban() + kanban.Suffix)
		if err != nil {
			a.finish(func() { a.notifyError(locales.ChooseNewFileFailed(), err) })
			return
		}
		a.finish(nil)
		if path == "" {
			return
		}
		a.onMain(func() {
			if !kanban.IsPath(path) {
				path = strings.TrimSuffix(path, markdownExtension(path)) + kanban.Suffix
			}
			a.createNoteAt(path, locales.KanbanTemplate(), false)
		})
	}()
}

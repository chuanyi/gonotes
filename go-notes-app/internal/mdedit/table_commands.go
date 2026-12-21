package mdedit

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"go-notes-app/locales"
)

// TableCommand applies a row, column, or alignment command to the table at the caret.
func (e *Editor) TableCommand(cmd string) {
	e.layoutIfNeeded()
	t, r, c := e.cellPos(e.caret)
	if t == nil {
		return
	}
	switch cmd {
	case "rowAbove":
		if r == 0 {
			r = 1
		}
		e.insertRow(t, r-1, c)
	case "rowBelow":
		e.insertRow(t, r, c)
	case "deleteRow":
		if r == 0 || len(t.tab.rows) <= 1 {
			return
		}
		start := t.tab.rows[r][0].lineStart
		end := lineEndAt(e.src, start)
		if end < len(e.src) {
			end++
		}
		e.begin(stepEdit)
		e.replace(start, end, "")
		e.commit(start, start)
	case "rowMoveUp", "rowMoveDown":
		to := r - 1
		if cmd == "rowMoveDown" {
			to = r + 1
		}
		if r > 0 && to > 0 && to < len(t.tab.rows) {
			e.moveTableRow(t, r, to, c)
		}
	case "colLeft", "colRight", "deleteCol", "colMoveLeft", "colMoveRight", "alignLeft", "alignCenter", "alignRight":
		e.editTableColumns(t, r, c, cmd)
	case "deleteTable":
		e.removeBlock(t)
	}
}

func (e *Editor) moveTableRow(t *leaf, from, to, col int) {
	rows := e.tableSourceRows(t)
	a, b := rows[min(from, to)+1], rows[max(from, to)+1]
	first, second := e.src[a.start:a.end], e.src[b.start:b.end]
	target, text := a.start, second
	if to > from {
		target, text = b.start+len(second)-len(first), first
	}
	row := sliceTableRow(text, 0, len(text))
	offset := 0
	if strings.HasPrefix(text, "|") {
		offset++
	}
	for _, cell := range row.cells[:min(col, len(row.cells)-1)] {
		offset += len(cell) + 1
	}
	e.begin(stepEdit)
	e.replace(b.start, b.end, first)
	e.replace(a.start, a.end, second)
	e.commit(target+offset, target+offset)
}

type tableSourceRow struct {
	start, end int
	cells      []string
}

// tableSourceRows uses the parser's row starts, so quote and list markers
// are outside the editable range. The delimiter has no parser row.
func (e *Editor) tableSourceRows(t *leaf) []tableSourceRow {
	rows := make([]tableSourceRow, 0, len(t.tab.rows)+1)
	for id := range e.doc.Children(t.id) {
		a := e.doc.Block(id).Start
		rows = append(rows, sliceTableRow(e.src, a, lineEndAt(e.src, a)))
		if len(rows) == 1 {
			a, z := t.tab.delim[0], t.tab.delim[1]
			a += len(e.src[a:z]) - len(strings.TrimLeft(e.src[a:z], " \t>"))
			rows = append(rows, sliceTableRow(e.src, a, z))
		}
	}
	return rows
}

// sliceTableRow identifies real separators and keeps existing cell text verbatim.
func sliceTableRow(src string, a, z int) tableSourceRow {
	row := tableSourceRow{start: a, end: z}
	start := a
	if start < z && src[start] == '|' {
		start++
	}
	for i := start; i < z; i++ {
		switch src[i] {
		case '\\':
			if i+1 < z && (src[i+1] == '|' || src[i+1] == '\\') {
				i++
			}
		case '|':
			row.cells = append(row.cells, src[start:i])
			start = i + 1
		}
	}
	if strings.TrimSpace(src[start:z]) != "" || len(row.cells) == 0 {
		row.cells = append(row.cells, src[start:z])
	}
	return row
}

func (e *Editor) editTableColumns(t *leaf, r, c int, cmd string) {
	rows := e.tableSourceRows(t)
	if len(rows) < 2 {
		return
	}
	at := c
	if cmd == "colRight" {
		at++
	}
	var align string
	switch cmd {
	case "alignLeft":
		align = " :--- "
	case "alignCenter":
		align = " :---: "
	case "alignRight":
		align = " ---: "
	}
	if align != "" {
		delim := rows[1]
		a := delim.start
		if e.src[a] == '|' {
			a++
		}
		for _, cell := range delim.cells[:c] {
			a += len(cell) + 1
		}
		e.begin(stepEdit)
		e.replace(a, a+len(delim.cells[c]), align)
		e.commit(e.caret, e.caret)
		return
	}
	cols := t.tab.cols()
	if cmd == "deleteCol" && cols <= 1 || cmd == "colMoveLeft" && c == 0 || cmd == "colMoveRight" && c+1 == cols {
		return
	}
	replacements := make([]string, 0, len(rows))
	delta, caret := 0, e.caret
	for i, row := range rows {
		cells := row.cells
		for len(cells) < cols {
			cells = append(cells, "   ")
		}
		col := c
		switch cmd {
		case "colLeft", "colRight":
			empty := "   "
			if i == 1 {
				empty = " --- "
			}
			cells = slices.Insert(cells, at, empty)
			col = at
		case "deleteCol":
			cells = slices.Delete(cells, c, c+1)
			col = min(c, cols-2)
		case "colMoveLeft", "colMoveRight":
			col--
			if cmd == "colMoveRight" {
				col = c + 1
			}
			cells[c], cells[col] = cells[col], cells[c]
		}
		replacement := "|" + strings.Join(cells, "|") + "|"
		replacements = append(replacements, replacement)
		if i == 0 && r == 0 || i == r+1 && r > 0 {
			caret = row.start + delta + 1
			for _, cell := range cells[:col] {
				caret += len(cell) + 1
			}
			if text := strings.TrimLeft(cells[col], " \t"); text != "" {
				caret += len(cells[col]) - len(text)
			}
		}
		delta += len(replacement) - (row.end - row.start)
	}
	e.begin(stepEdit)
	for i := len(rows) - 1; i >= 0; i-- {
		row := rows[i]
		e.replace(row.start, row.end, replacements[i])
	}
	e.commit(caret, caret)
}

func (e *Editor) tableMenu(m *ui.Menu) {
	t, r, c := e.cellPos(e.caret)
	if t == nil {
		return
	}
	for _, it := range []struct {
		label, cmd string
		disabled   bool
	}{
		{locales.InsertRowAbove(), "rowAbove", r == 0},
		{locales.InsertRowBelow(), "rowBelow", false},
		{locales.DeleteRow(), "deleteRow", r == 0},
		{locales.MoveRowUp(), "rowMoveUp", r <= 1},
		{locales.MoveRowDown(), "rowMoveDown", r == 0 || r+1 >= len(t.tab.rows)},
		{},
		{locales.InsertColumnLeft(), "colLeft", false},
		{locales.InsertColumnRight(), "colRight", false},
		{locales.DeleteColumn(), "deleteCol", t.tab.cols() == 1},
		{locales.MoveColumnLeft(), "colMoveLeft", c == 0},
		{locales.MoveColumnRight(), "colMoveRight", c+1 >= t.tab.cols()},
		{},
		{locales.AlignLeft(), "alignLeft", false},
		{locales.AlignCenter(), "alignCenter", false},
		{locales.AlignRight(), "alignRight", false},
		{},
		{locales.DeleteTable(), "deleteTable", false},
	} {
		if it.label == "" {
			m.Separator()
		} else if m.Item(it.label).Disabled(it.disabled).Chosen() {
			e.TableCommand(it.cmd)
			e.Focus()
		}
	}
}

func (e *Editor) tableTools(c *ui.Context, bounds ui.Rect) {
	if e.sourceMode || bounds.H <= 0 {
		return
	}
	t, _, _ := e.cellPos(e.caret)
	if t == nil {
		return
	}
	if a := e.unitAt(e.anchor); a == nil || e.tableOf(a) != t {
		return
	}
	top := t.y - e.scroll.Y
	if top < 28 || top > e.viewH {
		return
	}
	ui.Overlay(c, func() {
		ui.PopoverMenuButton(c, locales.TableActions(), e.tableMenu).Absolute().
			Left(bounds.X + t.x).Top(bounds.Y + top - 27).Height(24).FontSize(11)
	})
}

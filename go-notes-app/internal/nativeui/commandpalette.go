package nativeui

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/sticky"
	"go-notes-app/locales"
)

// The command palette provides searchable actions and keyboard navigation.

type paletteCommand struct {
	id   string
	name string
	hint string
	run  func()
}

// paletteCommands lists the palette's actions: the file menu, panel switches
// and appearance — the commands a writer reaches for without hunting menus.
func (a *App) paletteCommands() []paletteCommand {
	cmd, shift := "Ctrl+", "Ctrl+Shift+"
	if ui.Cmd == ui.Super {
		cmd, shift = "⌘", "⇧⌘"
	}
	toggle := func(p panelView) func() {
		return func() { a.togglePanel(p) }
	}
	commands := []paletteCommand{
		{id: "new-document", name: locales.NewDocument(), hint: cmd + "N", run: a.newDoc},
		{id: "save", name: locales.Save(), hint: cmd + "S", run: a.save},
		{id: "save-as-menu", name: locales.SaveAsMenu(), hint: shift + "S", run: a.saveAs},
		{id: "rename-current-menu", name: locales.RenameCurrentMenu(), run: a.renameCurrentDocument},
		{id: "quick-open", name: locales.QuickOpen(), hint: cmd + "O", run: a.openQuickOpen},
		{id: "open-file-menu", name: locales.OpenFileMenu(), hint: "", run: a.openFileDialog},
		{id: "open-folder-menu", name: locales.OpenFolderMenu(), hint: shift + "O", run: a.openFolderDialog},
		{id: "new-file", name: locales.NewFile(), hint: "", run: func() { a.newFileIn(a.createTarget(), false) }},
		{id: "new-kanban", name: locales.NewKanban(), run: func() { a.newKanbanIn(a.createTarget(), false) }},
		{id: "new-mind", name: locales.NewMind(), run: func() { a.newMindIn(a.createTarget(), false) }},
		{id: "new-slides", name: locales.NewSlides(), run: func() { a.newSlidesIn(a.createTarget(), false) }},
		{id: "new-sticky-collection", name: locales.NewStickyCollection(), run: func() { a.newStickyIn(a.createTarget(), false) }},
		{id: "new-whiteboard", name: locales.NewWhiteboard(), run: func() { a.newWhiteboardIn(a.createTarget(), false) }},
		{id: "new-folder", name: locales.NewFolder(), hint: "", run: func() { a.newFolderIn(a.createTarget()) }},
		{id: "switch-theme", name: locales.SwitchTheme(), hint: shift + "T", run: func() { a.chooseTheme(1 - a.themeMode) }},
		{id: "files-panel", name: locales.FilesPanel(), hint: "", run: toggle(panelFiles)},
		{id: "outline-panel", name: locales.OutlinePanel(), hint: "", run: toggle(panelOutline)},
		{id: "search-panel", name: locales.SearchPanel(), hint: "", run: toggle(panelSearch)},
		{id: "settings-menu", name: locales.SettingsMenu(), hint: "", run: a.openSettings},
	}
	if sticky.IsPath(a.path) {
		commands = append(commands, paletteCommand{id: "set-default-sticky", name: locales.SetDefaultSticky(), run: func() { a.setDefaultSticky(a.path) }})
	}
	if a.canToggleSourceMode() {
		commands = append(commands, paletteCommand{id: "source-mode", name: a.sourceModeCommand(), hint: cmd + "/", run: a.toggleSourceMode})
	}
	return commands
}

func (a *App) paletteCandidates() []paletteCommand {
	cmds := a.paletteCommands()
	q := strings.ToLower(strings.TrimSpace(a.cmdValue))
	if q == "" {
		return cmds
	}
	type scored struct {
		cmd   paletteCommand
		score int
	}
	matches := make([]scored, 0, 8)
	for _, c := range cmds {
		if s, ok := fuzzyScore(strings.ToLower(c.name), q); ok {
			matches = append(matches, scored{c, s})
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score < matches[j].score
		}
		return matches[i].cmd.name < matches[j].cmd.name
	})
	out := make([]paletteCommand, len(matches))
	for i, m := range matches {
		out[i] = m.cmd
	}
	return out
}

func (a *App) openCommandPalette() {
	a.cmdPalette = true
	a.cmdValue = ""
	a.cmdSel = 0
	a.invalidate()
}

func (a *App) closeCommandPalette() {
	a.cmdPalette = false
	a.invalidate()
}

// applyCommandPalette runs the selected action.
func (a *App) applyCommandPalette() {
	cands := a.paletteCandidates()
	if len(cands) == 0 {
		a.closeCommandPalette()
		return
	}
	if a.cmdSel >= len(cands) {
		a.cmdSel = 0
	}
	if a.cmdSel < 0 {
		a.cmdSel = len(cands) - 1
	}
	cmd := cands[a.cmdSel]
	a.cmdPalette = false
	a.invalidate()
	cmd.run()
}

func (a *App) commandPaletteDialog(c *ui.Context) {
	t := c.Theme()
	ui.Modal(c, &a.cmdPalette, func() {
		ui.TextInput(c, &a.cmdValue).Placeholder(locales.RunCommand()).Label(locales.CommandPalette()).
			AutoFocus().OnChange(func() { a.cmdSel = 0 }).OnSubmit(a.applyCommandPalette)
		cands := a.paletteCandidates()
		if len(cands) == 0 {
			ui.Text(c, locales.NoCommands()).FontSize(12).TextColor(t.TextMuted)
			return
		}
		if c.Shortcut(0, ui.KeyUp) {
			a.cmdSel--
		}
		if c.Shortcut(0, ui.KeyDown) {
			a.cmdSel++
		}
		a.cmdSel = min(max(a.cmdSel, 0), len(cands)-1)
		_, height := c.Size()
		rowHeight := max(19, min(25, (height-76)/float32(len(cands))-2))
		for i, cmd := range cands {
			row := ui.Row(c).Key(cmd.id).Height(rowHeight).Shrink(0).Radius(6).Padding(0, 10).
				Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
			switch {
			case i == a.cmdSel:
				row.Background(t.Selection)
			case row.Hovered():
				row.Background(t.SurfaceHover)
			}
			row.Children(func() {
				ui.Text(c, cmd.name).FontSize(12.5).TextColor(t.Text).SingleLine().Ellipsis("…")
				if cmd.hint != "" {
					ui.Spacer(c)
					ui.Text(c, cmd.hint).FontSize(10.5).TextColor(t.TextMuted)
				}
			})
			row.OnClick(func() {
				a.cmdSel = i
				a.applyCommandPalette()
			})
		}
	}).Width(560).Padding(10).Gap(2)
}

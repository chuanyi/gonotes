package nativeui

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/assets"
	"go-notes-app/internal/mdedit"
	"go-notes-app/locales"
)

const (
	panelHeaderIconSize   float32 = 30
	panelHeaderMenuWidth  float32 = 44
	panelHeaderGap        float32 = 4
	panelHeaderLift       float32 = 4
	panelHeaderRightInset float32 = 8
	// Three menus, the icon, a spacer and the collapse button share the row.
	panelHeaderContentWidth = panelHeaderIconSize + 3*panelHeaderMenuWidth +
		5*panelHeaderGap + smallIconSize + panelHeaderRightInset
)

var appIcon, _ = ui.DecodeBitmap(assets.IconPNG)

func panelHeaderInset(c *ui.Context) float32 {
	return max(canvasPadding, c.TitleBar().Left+4)
}

func (a *App) panelHeader(c *ui.Context) {
	ui.Row(c).Height(editorHeaderH).Shrink(0).Padding(0, panelHeaderRightInset, 0, panelHeaderInset(c)).
		Gap(panelHeaderGap).AlignItems(ui.Center).DragWindow().Children(func() {
		ui.Image(c, appIcon).Size(panelHeaderIconSize, panelHeaderIconSize).
			Margin(0, 0, 2*panelHeaderLift, 0).Shrink(0).Label("GoNotes")
		headerMenu(c, locales.Files(), func(m *ui.Menu) {
			menuItem(m, locales.NewDocument(), a.newDoc).Shortcut(ui.Cmd, ui.KeyN)
			menuItem(m, locales.NewMindMenu(), func() { a.newMindIn(a.createTarget(), false) })
			menuItem(m, locales.NewSlidesMenu(), func() { a.newSlidesIn(a.createTarget(), false) })
			menuItem(m, locales.NewStickyMenu(), func() { a.newStickyIn(a.createTarget(), false) })
			menuItem(m, locales.NewWhiteboardMenu(), func() { a.newWhiteboardIn(a.createTarget(), false) })
			m.Separator()
			menuItem(m, locales.OpenFileMenu(), a.openFileDialog)
			m.Submenu(locales.RecentFiles(), func(m *ui.Menu) { a.recentMenu(m, false) })
			menuItem(m, locales.OpenFolderMenu(), a.openFolderDialog).Shortcut(ui.Cmd|ui.Shift, ui.KeyO)
			m.Submenu(locales.RecentFolders(), func(m *ui.Menu) { a.recentMenu(m, true) })
			menuItem(m, locales.QuickOpenMenu(), a.openQuickOpen).Shortcut(ui.Cmd, ui.KeyO)
			m.Separator()
			menuItem(m, locales.Save(), a.save).Shortcut(ui.Cmd, ui.KeyS)
			menuItem(m, locales.SaveAsMenu(), a.saveAs).Shortcut(ui.Cmd|ui.Shift, ui.KeyS)
			m.Separator()
			menuItem(m, locales.CommandPaletteMenu(), a.openCommandPalette).Shortcut(ui.Cmd, ui.KeyP)
		})
		headerMenu(c, locales.Edit(), a.editMenu)
		headerMenu(c, locales.About(), func(m *ui.Menu) {
			menuItem(m, locales.AboutGoNotes(), func() { a.aboutOpen = true })
		})
		ui.Spacer(c)
		a.smallIcon(c, iconPanelLeftClose, locales.CollapseSidebar(), a.collapsePanel)
	})
}

func headerMenu(c *ui.Context, label string, build func(*ui.Menu)) {
	button := ui.ButtonBase(c).Size(panelHeaderMenuWidth, 30).Padding(0).Radius(6).Shrink(0).
		Margin(0, 0, 2*panelHeaderLift, 0).
		Justify(ui.Center).AlignItems(ui.Center).Label(label)
	if button.Hovered() {
		button.Background(c.Theme().SurfaceHover)
	}
	button.Children(func() { ui.Text(c, label).FontSize(15).FontWeight(500).SingleLine() })
	button.PopoverMenuButton(build)
}

func menuItem(m *ui.Menu, label string, run func()) *ui.MenuItem {
	item := m.Item(label)
	if item.Chosen() {
		run()
	}
	return item
}

func (a *App) editMenu(m *ui.Menu) {
	if a.whiteboardVisible() {
		if m.Item(locales.Undo()).Disabled(!a.ed.CanUndo()).Chosen() {
			a.whiteboardUndo(false)
			a.whiteboard.focus = true
		}
		if m.Item(locales.Redo()).Disabled(!a.ed.CanRedo()).Chosen() {
			a.whiteboardUndo(true)
			a.whiteboard.focus = true
		}
		return
	}
	ed := a.activeEditor()
	if ed == a.ed && a.slidesVisible() {
		if m.Item(locales.Undo()).Disabled(!ed.CanUndo()).Chosen() {
			a.slideUndo(false)
		}
		if m.Item(locales.Redo()).Disabled(!ed.CanRedo()).Chosen() {
			a.slideUndo(true)
		}
		return
	}
	if a.mindVisible() {
		if m.Item(locales.Undo()).Disabled(a.mind.draft != nil || !ed.CanUndo()).Chosen() {
			a.mindUndo(false)
			a.mind.focus = true
		}
		if m.Item(locales.Redo()).Disabled(a.mind.draft != nil || !ed.CanRedo()).Chosen() {
			a.mindUndo(true)
			a.mind.focus = true
		}
		return
	}
	undo := m.Item(locales.Undo()).Disabled(!ed.CanUndo()).Shortcut(ui.Cmd, ui.KeyZ)
	redo := m.Item(locales.Redo()).Disabled(!ed.CanRedo()).Shortcut(ui.Cmd|ui.Shift, ui.KeyZ)
	if undo.Chosen() {
		a.editorAction(func(e *mdedit.Editor) { e.Undo() })()
	}
	if redo.Chosen() {
		a.editorAction(func(e *mdedit.Editor) { e.Redo() })()
	}
	m.Separator()
	menuItem(m, locales.Cut(), a.editorAction(func(e *mdedit.Editor) { e.Cut() })).Shortcut(ui.Cmd, ui.KeyX)
	menuItem(m, locales.Copy(), a.editorAction(func(e *mdedit.Editor) { e.Copy() })).Shortcut(ui.Cmd, ui.KeyC)
	menuItem(m, locales.Paste(), a.editorAction(func(e *mdedit.Editor) { e.Paste(false) })).Shortcut(ui.Cmd, ui.KeyV)
	menuItem(m, locales.SelectAll(), a.editorAction((*mdedit.Editor).SelectAll)).Shortcut(ui.Cmd, ui.KeyA)
}

func (a *App) aboutDialog(c *ui.Context) {
	ui.Modal(c, &a.aboutOpen, func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Image(c, appIcon).Size(32, 32)
			ui.Text(c, "GoNotes").FontSize(17).FontWeight(600)
		})
		if version := mygo.App.Version(); version != "" {
			ui.Text(c, locales.Version(version)).TextColor(c.Theme().TextMuted)
		}
		ui.Text(c, locales.AboutCredits()).FontSize(12).TextColor(c.Theme().TextMuted).Wrap()
		ui.Button(c, locales.Close()).AutoFocus().OnClick(func() { a.aboutOpen = false })
	}).Width(280)
}

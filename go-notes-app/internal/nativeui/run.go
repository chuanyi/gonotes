package nativeui

import (
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	updaternative "github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/appenv"
	"go-notes-app/internal/clipapp"
	"go-notes-app/internal/mdedit"
	"go-notes-app/locales"
)

// Run opens the native GoNotes window and runs the app loop. It is called by the
// native entry point; nothing in this package needs a webview or a frontend
// build.
func Run() {
	mygo.App.SetName("GoNotes")
	if runtime.GOOS == "windows" && !mygo.App.RequestSingleInstanceLock() {
		return
	}
	if runtime.GOOS == "windows" {
		// Leave room for native rendering within the desktop memory budget.
		// Explicit expert settings continue to take precedence.
		if _, ok := os.LookupEnv("GOGC"); !ok {
			debug.SetGCPercent(25)
		}
		if _, ok := os.LookupEnv("GOMEMLIMIT"); !ok {
			debug.SetMemoryLimit(24 << 20)
		}
	}
	app := New()
	mygo.App.OnLocaleChanged(func(string) { app.refreshLanguage() })
	ready := false
	mygo.App.OnQuit(func() {
		if app.win != nil {
			app.rememberSession()
		}
		app.stopWorkspaceWatch()
	})
	mygo.App.OnSecondInstance(func(args []string, _ string) {
		if ready {
			app.openWindow()
		}
		if arg := clipapp.StickyArgument(args); arg != "" {
			app.enqueueStickyClip(arg)
		}
		app.receiveClipping(args)
	})
	// The update window is native UI: this app has no webview to draw a page
	// in, so it uses the updater's native frontend rather than the webview
	// one. The two are mutually exclusive.
	mygo.Use(updaternative.Plugin)
	app.updates = liveUpdates{}
	// The settings page rereads 上次检查 after every change; the update
	// window itself owns the available version and progress.
	updater.OnChange(app.invalidate)
	// An installed update asks the app to restart. If the dirty-document
	// guard cancels that quit to ask about saving, these flags remember why
	// the quit started so the answer can resume it (shouldRelaunchAfterSave).
	updater.OnInstalled(func() { app.updateInstalled = true })
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		app.quitting = true
		app.sessionEnding = e.SessionEnding
		if !e.SessionEnding && app.tray != nil && app.capture.draft != nil &&
			(app.capture.draft.editor.Composing() || app.capture.draft.editor.Source() != "") {
			e.PreventDefault()
			app.capture.draft.problem = locales.CloseCaptureBeforeQuit()
			app.capture.win.Focus()
			app.capture.win.Invalidate()
		}
	})
	mygo.App.OnQuitCanceled(func() {
		app.quitting = false
		app.quitCanceled = true
	})
	mygo.App.OnWillQuit(func(e *mygo.QuitEvent) {
		if e.DefaultPrevented() && !e.SessionEnding {
			return
		}
		if app.capture.shortcut != "" {
			mygo.GlobalShortcut.Unregister(app.capture.shortcut)
		}
		if app.tray != nil {
			app.tray.Destroy()
		}
	})
	mygo.App.WhenReady(func() {
		switch appenv.Get("THEME") {
		case "light":
			app.themeMode, app.followTheme = 0, false
		case "dark":
			app.themeMode, app.followTheme = 1, false
		}
		app.readSystemTheme()
		mygo.Theme.OnUpdated(func() {
			if app.followTheme {
				app.readSystemTheme()
				app.invalidate()
			}
		})
		// 材料在窗口创建时就按应用外观画好，先定下来再开窗。
		app.syncAppearance()
		ws, file := appenv.Get("WORKSPACE"), appenv.Get("OPEN")
		stickyArg := clipapp.StickyArgument(os.Args[1:])
		_, clipProblem := clipapp.DesktopResult(os.Args[1:])
		if ws == "" && file == "" && app.pendingOpen == "" && (len(os.Args) == 1 || stickyArg != "" || clipProblem != "") {
			app.restoreStartupSession()
		}
		if ws != "" {
			app.setWorkspace(ws)
		}
		if file != "" {
			app.openPathNow(file)
		}
		if appenv.Get("SETTINGS") == "1" {
			app.openSettings()
		}
		// TEMP capture hook
		switch appenv.Get("PANEL") {
		case "outline":
			app.showPanel(panelOutline)
		case "search":
			app.showPanel(panelSearch)
		case "closed":
			app.panelOpen = false
			app.panelW = 0
		}
		app.loadStickyPreferences()
		if runtime.GOOS == "windows" {
			app.initializeClipping()
		}
		app.openWindow()
		if runtime.GOOS == "windows" {
			if err := app.setupTray(); err != nil {
				app.notice(locales.TrayCreateFailed(err.Error()))
			}
		}
		ready = true
		if stickyArg != "" {
			app.enqueueStickyClip(stickyArg)
		}
		app.receiveClipping(os.Args[1:])
		app.deliverStickyClips()
	})
	// 系统交来的文件：在 Finder 里双击 .md、拖到 Dock 图标上、或者命令行
	// 带上一个路径。mygo.json 的 fileAssociations 让 GoNotes 出现在系统的
	// 「打开方式」里，这一行才让那些文件真的进到编辑器——声明了没人接，
	// 双击就只是把 GoNotes 带到前台，文档还是老的。
	mygo.App.OnOpenFile(app.openFileFromSystem)
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if ready && !hasVisibleWindows {
			app.openWindow()
		}
	})
	// macOS keeps the app alive after its window closes, as every Mac app does.
	mygo.App.OnWindowAllClosed(func() {
		if runtime.GOOS != "darwin" {
			mygo.App.Quit()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *App) openWindow() {
	if a.win != nil && !a.win.IsDestroyed() {
		if a.win.IsMinimized() {
			a.win.Restore()
		}
		a.win.Show()
		a.win.Focus()
		return
	}
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:           "GoNotes",
		Width:           1200,
		Height:          800,
		MinWidth:        720,
		MinHeight:       480,
		BackgroundColor: "light-dark(#f5f5f5, #1a1a1a)",
		StateKey:        "go-notes",
		Content:         ui.View(a.View),
		// 亚克力：窗口背景透明，桌面的模糊由系统的材料给出；视图只在
		// 编辑卡片上画半透明的表面，轨道与面板后面透出材料来。不支持
		// 材料的平台上视图自己画不透明的底色。材料强度取设置里存的
		// 那一档（见 cardBlur），首次启动是亚克力。
		Transparent: true,
		Vibrancy:    cardVibrancy(a.cardBlur()),
		// macOS keeps its traffic lights. Windows and Linux draw their controls in the view.
		TitleBarStyle:        mygo.TitleBarHidden,
		TitleBarHeight:       44,
		TrafficLightPosition: &mygo.Point{X: 20, Y: 23},
		HideWindowButtons:    controlsAtRight,
	})
	a.startWorkspaceWatch(mygo.RunOnMain)
	a.win.OnClosed(func() {
		if runtime.GOOS == "darwin" {
			a.rememberSession()
		}
		a.stopWorkspaceWatch()
	})
	a.installMenu()
	a.updateTitle()
	// 双击 .md 启动时，文件路径比窗口先到（见 pendingOpen）：窗口刚建好，
	// 现在把它打开，用户看到的就是他双击的那个文件。
	a.openPendingSystemFile()
	// The window buttons' drawing changes with the maximize state, and the
	// state can change from outside the view (a double click on the header,
	// the system's snap). Redraw when it does.
	a.win.OnMaximize(a.invalidate)
	a.win.OnLeaveFullScreen(a.slidesLeftFullScreen)
	a.win.OnFileDrop(a.whiteboardDrop)
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if a.sessionEnding {
			if !a.busy && a.finishDocumentDraft() {
				a.flushVisualSave()
			}
			return
		}
		if a.tray != nil && !a.quitting {
			e.PreventDefault()
			a.win.Hide()
			return
		}
		if !a.allowClose && !a.finishDocumentDraft() {
			e.PreventDefault()
			if a.quitting && !a.win.IsVisible() {
				a.openWindow()
			}
			return
		}
		if !a.allowClose && !a.busy {
			a.flushVisualSave()
		}
		if a.allowClose || (!a.dirty && !a.busy) {
			return
		}
		e.PreventDefault()
		if a.closing || a.busy {
			return
		}
		a.closing = true
		resumeQuit := a.quitting
		if resumeQuit && !a.win.IsVisible() {
			a.openWindow()
		}
		a.startBusy()
		// Message dialogs block on the main loop; ask from a goroutine and
		// hop back only to close the window.
		go func() {
			revision, ok := a.confirmDiscardOffUI()
			mygo.RunOnMain(func() {
				a.closing = false
				a.busy = false
				if ok && a.canReplaceDoc(revision) {
					a.allowClose = true
					if a.finishCloseAfterSave() {
						mygo.App.Relaunch()
						return
					}
					if resumeQuit {
						mygo.App.Quit()
						return
					}
					a.win.Close()
					return
				}
				a.cancelRelaunchAfterSave()
				a.scheduleVisualSave()
				a.openPendingSystemFile()
				a.win.Invalidate()
			})
		}()
	})

	// GONOTES_CAPTURE=/path.png captures the native window once and exits.
	a.win.Show()
	a.win.Focus()
	mygo.App.Focus()

	if path := appenv.Get("CAPTURE"); path != "" {
		go func() {
			delay := 1200 * time.Millisecond
			if ms := appenv.Get("CAPTURE_DELAY_MS"); ms != "" {
				if n, err := strconv.Atoi(ms); err == nil {
					delay = time.Duration(n) * time.Millisecond
				}
			}
			time.Sleep(delay)
			if png, err := a.win.CapturePage(); err == nil {
				_ = os.WriteFile(path, png, 0o644)
			}
			mygo.App.Exit(0)
		}()
	}
}

// shouldRelaunchAfterSave reports whether the quit now finishing was started
// by an installed update and then canceled by the dirty-document guard. Only
// both together resume the relaunch once the save dialog is answered: an
// ordinary canceled quit must stay a cancel.
func (a *App) shouldRelaunchAfterSave() bool {
	return a.updateInstalled && a.quitCanceled
}

// finishCloseAfterSave settles the flags once the save dialog is answered.
// It reports whether this close should relaunch into an installed update.
// Either way the canceled-quit latch is consumed: the quit it came from is
// over, so a later dirty window close must not restart the app on macOS,
// where closing a window is not quitting.
func (a *App) finishCloseAfterSave() bool {
	if a.shouldRelaunchAfterSave() {
		a.updateInstalled = false
		a.quitCanceled = false
		return true
	}
	a.quitCanceled = false
	return false
}

// cancelRelaunchAfterSave forgets the canceled quit but keeps the installed
// update: a later quit with a clean document still relaunches into it.
func (a *App) cancelRelaunchAfterSave() {
	a.quitCanceled = false
}

func (a *App) installMenu() {
	if a.win == nil {
		return
	}
	w := a.win
	click := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			fn()
			w.Invalidate()
		}
	}
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: locales.Updates(), Submenu: []*mygo.MenuItem{updater.MenuItem()}},
		{
			Label: locales.Files(),
			Submenu: []*mygo.MenuItem{
				{Label: locales.NewItem(), Accelerator: "CmdOrCtrl+N", Click: click(a.newDoc)},
				{Label: locales.NewKanbanMenu(), Click: click(func() { a.newKanbanIn(a.createTarget(), false) })},
				{Label: locales.NewMindMenu(), Click: click(func() { a.newMindIn(a.createTarget(), false) })},
				{Label: locales.NewSlidesMenu(), Click: click(func() { a.newSlidesIn(a.createTarget(), false) })},
				{Label: locales.NewStickyMenu(), Click: click(func() { a.newStickyIn(a.createTarget(), false) })},
				{Label: locales.NewWhiteboardMenu(), Click: click(func() { a.newWhiteboardIn(a.createTarget(), false) })},
				mygo.Separator(),
				{Label: locales.OpenFileMenu(), Click: click(a.openFileDialog)},
				{Label: locales.RecentFiles(), Submenu: a.nativeRecentItems(false, click)},
				{Label: locales.OpenFolderMenu(), Accelerator: "Shift+CmdOrCtrl+O", Click: click(a.openFolderDialog)},
				{Label: locales.RecentFolders(), Submenu: a.nativeRecentItems(true, click)},
				{Label: locales.QuickOpenMenu(), Accelerator: "CmdOrCtrl+O", Click: click(a.openQuickOpen)},
				mygo.Separator(),
				{Label: locales.Save(), Accelerator: "CmdOrCtrl+S", Click: click(a.save)},
				{Label: locales.SaveAsMenu(), Accelerator: "Shift+CmdOrCtrl+S", Click: click(a.saveAs)},
				mygo.Separator(),
				{Label: locales.CommandPaletteMenu(), Accelerator: "CmdOrCtrl+P", Click: click(a.openCommandPalette)},
				{Role: mygo.RoleClose},
			},
		},
		{Role: mygo.RoleEditMenu},
		// 段落与格式：快捷键由编辑器自己处理（见右键菜单），这里不再挂
		// Accelerator，免得同一按键在菜单和编辑器里各触发一次。
		{Label: locales.Paragraph(), Submenu: a.paragraphMenu(click)},
		{Label: locales.Format(), Submenu: a.formatMenu(click)},
		{
			Label: locales.View(),
			Submenu: []*mygo.MenuItem{
				{Label: locales.FilesPanel(), Accelerator: "Shift+CmdOrCtrl+L", Click: click(func() { a.togglePanel(panelFiles) })},
				{Label: locales.Outline(), Click: click(func() { a.togglePanel(panelOutline) })},
				{Label: locales.ToggleSourceMode(), Click: click(a.toggleSourceMode)},
				{Label: locales.Search(), Accelerator: "CmdOrCtrl+F", Click: click(func() { a.togglePanel(panelSearch) })},
				{Label: locales.FindReplace(), Accelerator: "CmdOrCtrl+H", Click: click(func() { a.showPanel(panelSearch) })},
				mygo.Separator(),
				{Label: locales.SwitchTheme(), Accelerator: "CmdOrCtrl+Shift+T", Click: click(func() { a.chooseTheme(1 - a.themeMode) })},
				mygo.Separator(),
				{Label: locales.SettingsMenu(), Accelerator: "CmdOrCtrl+,", Click: click(a.openSettings)},
			},
		},
		{Role: mygo.RoleWindowMenu},
	}))
}

func (a *App) nativeRecentItems(isDir bool, click func(func()) func(*mygo.MenuItem, *mygo.Window)) []*mygo.MenuItem {
	entries := a.recentEntries(isDir)
	if len(entries) == 0 {
		return []*mygo.MenuItem{{Label: locales.NoRecentItems(), Disabled: true}}
	}
	labels := recentLabels(entries)
	items := make([]*mygo.MenuItem, 0, len(entries))
	for i, entry := range entries {
		items = append(items, &mygo.MenuItem{
			Label:   labels[i],
			ToolTip: entry.Path,
			Click:   click(func() { a.openRecent(entry) }),
		})
	}
	return items
}

func (a *App) activeEditor() *mdedit.Editor {
	if a.stickyVisible() && a.sticky.draft != nil {
		return a.sticky.draft.editor
	}
	if draft := a.slidesDraftEditor(); draft != nil {
		return draft
	}
	if draft := a.kanban.draft; draft != nil && draft.editor != nil {
		return draft.editor
	}
	return a.ed
}

// editorAction runs fn on the editor and gives it the keyboard back, as a
// menu item takes it.
func (a *App) editorAction(fn func(e *mdedit.Editor)) func() {
	return func() {
		ed := a.activeEditor()
		fn(ed)
		ed.Focus()
	}
}

func (a *App) richEditorAction(fn func(*mdedit.Editor)) func() {
	return func() {
		if a.slidesDraftEditor() != nil || !a.activeEditor().SourceMode() {
			a.editorAction(fn)()
		}
	}
}

// paragraphMenu is the menu bar's 段落: headings, quotations, lists and
// the blocks of code, math and tables.
func (a *App) paragraphMenu(click func(func()) func(*mygo.MenuItem, *mygo.Window)) []*mygo.MenuItem {
	action := func(fn func(*mdedit.Editor)) func(*mygo.MenuItem, *mygo.Window) {
		return click(func() {
			if a.kanban.draft == nil {
				a.richEditorAction(fn)()
			}
		})
	}
	var items []*mygo.MenuItem
	for i, name := range []string{locales.Heading1(), locales.Heading2(), locales.Heading3(), locales.Heading4(), locales.Heading5(), locales.Heading6()} {
		level := i + 1
		items = append(items, &mygo.MenuItem{Label: name, Click: action(func(e *mdedit.Editor) { e.SetHeading(level) })})
	}
	return append(items,
		&mygo.MenuItem{Label: locales.BodyText(), Click: action(func(e *mdedit.Editor) { e.SetHeading(0) })},
		mygo.Separator(),
		&mygo.MenuItem{Label: locales.Quote(), Click: action((*mdedit.Editor).ToggleQuote)},
		&mygo.MenuItem{Label: locales.OrderedList(), Click: action(func(e *mdedit.Editor) { e.ToggleList("1.") })},
		&mygo.MenuItem{Label: locales.UnorderedList(), Click: action(func(e *mdedit.Editor) { e.ToggleList("-") })},
		&mygo.MenuItem{Label: locales.TaskList(), Click: action(func(e *mdedit.Editor) { e.ToggleList("- [ ]") })},
		mygo.Separator(),
		&mygo.MenuItem{Label: locales.CodeBlock(), Click: action((*mdedit.Editor).InsertCodeBlock)},
		&mygo.MenuItem{Label: locales.MathBlock(), Click: action((*mdedit.Editor).InsertMathBlock)},
		&mygo.MenuItem{Label: locales.Table(), Click: action(func(e *mdedit.Editor) { e.InsertTable(3, 3) })},
		&mygo.MenuItem{Label: locales.Separator(), Click: action((*mdedit.Editor).InsertRule)},
	)
}

// formatMenu is the menu bar's 格式: the formats of text.
func (a *App) formatMenu(click func(func()) func(*mygo.MenuItem, *mygo.Window)) []*mygo.MenuItem {
	return []*mygo.MenuItem{
		{Label: locales.Bold(), Click: click(a.richEditorAction((*mdedit.Editor).ToggleBold))},
		{Label: locales.Italic(), Click: click(a.richEditorAction((*mdedit.Editor).ToggleItalic))},
		{Label: locales.Underline(), Click: click(a.richEditorAction((*mdedit.Editor).ToggleUnderline))},
		{Label: locales.Strikethrough(), Click: click(a.richEditorAction((*mdedit.Editor).ToggleStrike))},
		{Label: locales.InlineCode(), Click: click(a.richEditorAction((*mdedit.Editor).ToggleCode))},
		{Label: locales.Highlight(), Click: click(a.editorAction((*mdedit.Editor).ToggleHighlight))},
		mygo.Separator(),
		{Label: locales.Link(), Click: click(a.editorAction((*mdedit.Editor).InsertLink))},
	}
}

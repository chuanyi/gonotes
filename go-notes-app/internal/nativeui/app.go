// Package nativeui is GoNotes's fully native shell: MyGo draws the window, the
// context panel and the Markdown editor, with no webview and
// no frontend build.
//
// The layout is a horizontal module bar, one shared context panel (files / outline
// / search) and the editor card, which shows the document as Typora
// does: one surface the user writes on, rendered as it reads (package
// mdedit).
package nativeui

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/fsnotify/fsnotify"

	"go-notes-app/internal/kanban"
	"go-notes-app/internal/mdedit"
	"go-notes-app/internal/mindmap"
	"go-notes-app/internal/slides"
	"go-notes-app/internal/sticky"
	"go-notes-app/internal/whiteboard"
	"go-notes-app/locales"
)

const (
	panelButtonHeight float32 = 34
	panelToolbarInset float32 = 12
	panelToolbarGap   float32 = 8
	smallIconSize     float32 = 26
	cardMinWidth      float32 = 320

	// canvasPadding is how far the editor card sits from the window's top,
	// right and bottom, and from the context panel; editorHeaderH is the
	// height of the 44px line the panel header and the editor header share.
	canvasPadding float32 = 8
	editorHeaderH float32 = 44

	// cardBorder is the editor card's hairline. As in CSS it takes room
	// inside the card, so what the card holds sits 1 DIP inside the padding
	// the rest of the shell measures from.
	cardBorder float32 = 1
	// topLineCenter is the height every control on the window's first line
	// centres on across the sidebar header, editor header and window controls.
	topLineCenter = canvasPadding + cardBorder + editorHeaderH/2

	// The context panel's width, as a drag at its edge moves it: between
	// these, and folding away when a drag releases past foldWidth.
	// Include the space formerly occupied by the empty left rail so the
	// default editor viewport stays at its original width.
	panelDefaultWidth float32 = 324
	panelMinWidth     float32 = 224
	panelMaxWidth     float32 = 440
	panelFoldOn       float32 = 200
)

// panelView is the page the context panel shows.
type panelView int

const (
	panelFiles panelView = iota
	panelOutline
	panelSearch
)

// heading is one entry of the document outline.
type heading struct {
	level  int
	text   string
	offset int // where the heading's text starts in the source
}

// clipboardWrite is a seam for tests: the real clipboard waits on the app's
// main loop, which a headless test does not run.
var clipboardWrite = mygo.Clipboard.WriteText

// setAppAppearance tells the system which way to draw its own surfaces —
// the acrylic material behind the sidebar, the title bar — so
// they follow the theme the page draws instead of the desktop's. It is a
// seam for tests: the real call waits on the app's main loop, and there is
// nothing to restyle before the app is ready.
var setAppAppearance = func(s mygo.ThemeSource) {
	if mygo.App.IsReady() {
		mygo.Theme.SetSource(s)
	}
}

// Dialog seams keep the blocking desktop APIs testable and document that
// every call runs off the UI thread.
var (
	openDialog    = mygo.Dialog.Open
	saveDialog    = mygo.Dialog.Save
	messageDialog = mygo.Dialog.Message
	trashItem     = mygo.Shell.TrashItem
)

// App is the window's state: everything the view reads and the actions write.
type App struct {
	win *mygo.Window

	folderToggled map[string]time.Time

	// quick open (⌘O): fuzzy file jump inside the workspace
	quickOpen      bool
	quickOpenValue string
	quickOpenSel   int

	// command palette (⌘P): searchable menu actions
	cmdPalette bool
	cmdValue   string
	cmdSel     int

	// appearance
	themeMode int  // 0 pure white, 1 near black
	dark      bool // derived from themeMode for the view
	// themeApplied 是已经交给系统的主题；系统画的材料与标题栏跟随它，
	// 与页面所画的主题保持一致。-1 表示还没交过。
	themeApplied int

	// context panel
	panel      panelView
	panelOpen  bool
	panelWidth float32
	// panelW is the animated width the last frame drew, 0 when collapsed.
	// The canvas reads it instead of panelOpen so it moves with the slide
	// instead of jumping at the ends.
	panelW          float32
	sidebarProgress float32
	pendingOpen     string
	panelDrag       float32
	// Restore the width from before a drag-to-fold gesture on reopening.
	panelFoldedWidth float32

	// workspace
	recents []recentEntry
	// dirMu 守住 dirs/isDir 两个树缓存：children 在渲染帧里跑，而
	// 打开文件夹的 goroutine 也写它们，headless 下这两者真的并发。
	dirErrors map[string]error
	dirMu     sync.Mutex
	// mainMu 在 headless 下把 onMain 和渲染帧串起来：没有窗口事件循环
	// 时，onMain 直接执行后台操作提交的界面更新。有窗口时，
	// onMain 把更新交给窗口线程。
	mainMu         sync.Mutex
	root           string
	workspaceWatch *fsnotify.Watcher
	dirs           map[string][]string
	isDir          map[string]bool
	expanded       map[string]bool
	fileList       ui.ListState
	selectedPath   string

	// document: the editor owns the Markdown being written; source mirrors
	// it for what reads the document (saving and search), and
	// every change goes through the editor, as a step of its undo.
	ed                 *mdedit.Editor
	path               string
	source             string
	crlf               bool
	headings           []heading
	dirty              bool
	docRevision        uint64
	docChars, docLines int
	docID              uint64
	diskVersion        fileVersion
	allowClose         bool
	tray               *mygo.Tray
	quitting           bool
	sessionEnding      bool
	clippingPath       string
	clippingCustom     bool
	clippingStatus     error
	clippingError      string
	kanban             kanbanViewState
	mind               mindViewState
	slides             slidesViewState
	whiteboard         whiteboardViewState
	sticky             stickyViewState
	stickyTagsHidden   bool
	capture            stickyCapture
	visualSaveTimer    *time.Timer
	visualSaving       *visualSave
	visualSaveError    error

	// settings
	settingsOpen                          bool
	settingsTab                           int
	settingsReveal                        bool
	settingsMore                          bool
	settingsPopup                         bool
	settingsPopupTitle, settingsPopupBody string
	recordingShortcut                     bool
	followTheme                           bool
	themePreference                       string
	restoreSession                        bool
	fileNameHeading                       bool
	headingOnRename                       bool
	settingsDrag                          ui.Point
	fontSize                              float64
	lineHeight                            float64
	// revealMarkdownInFinder 是 revealCurrentMarkdown 探出去的那道口子：默认
	// 是 nil，也就是真的去 Finder 里显示。测试替掉它，才能断言「揭示的是哪个
	// 文件」而不真的弹一个 Finder 窗口。
	revealMarkdownInFinder func(path string)
	// markdownDefaultApp 是「设为默认」要交给 macOS 的应用包路径；空串表示
	// 当前不是从 .app 运行，没有 bundle 可交。markdownDefaultRequest 是
	// 按钮背后的系统调用，测试替掉它，headless 下不碰真的 NSWorkspace。
	markdownDefaultApp     string
	markdownDefaultRequest func(appPath string, done func(error)) error
	markdownDefaultBusy    bool
	markdownDefaultMsg     string

	cardOpacityPref float64
	cardBlurPref    string
	aboutOpen       bool

	// updates is the settings page's view of the updater. New() starts with
	// the unavailable controller so tests and headless builds can open the
	// page without registering the plugin; Run() swaps in the live one after
	// mygo.Use.
	updates updateController

	// updateInstalled and quitCanceled resume a relaunch that the dirty-
	// document guard interrupted: the updater installed an update and asked
	// the app to restart, the guard canceled that quit to ask about saving,
	// and the save dialog's answer decides whether to restart again. Both
	// are read and written on the main thread only.
	updateInstalled bool
	quitCanceled    bool

	// search: the matches in the document, and the row chosen
	query         string
	matches       int
	searchHits    []searchHit
	searchState   ui.ListState
	searchRow     int
	searchOptions searchOptions
	searchKey     searchCacheKey
	searchMatcher *regexp.Regexp
	searchError   error
	// replaceWith is what the matches are replaced with.
	replaceWith string

	// outline rows
	outlineState ui.ListState
	outlineRow   int

	pendingClippings    []string
	pendingToasts       []ui.Toast
	dismissedToasts     []string
	lastAutoSaveFailure string

	// blocking dialog guard: one native dialog at a time, never on the UI thread
	busy    bool
	closing bool

	// inline rename dialog
	renameOpen  bool
	renamePath  string
	renameValue string
	renameExt   string
	renameError string
}

// New returns the app on an empty untitled document, with the panel on files.
func New() *App {
	a := &App{
		panel:        panelFiles,
		panelOpen:    true,
		panelWidth:   panelDefaultWidth,
		themeApplied: -1,
		dirs:         map[string][]string{},
		isDir:        map[string]bool{},
		expanded:     map[string]bool{},
		outlineRow:   -1,
		fontSize:     16,
		lineHeight:   1.75,
		recents:      loadRecents(),
		updates:      unavailableUpdates{},

		markdownDefaultApp:     currentAppBundle(),
		markdownDefaultRequest: requestDefaultMarkdownApp,
	}
	prefs := loadAppearance()
	a.settingsTab = tabAppearance
	a.followTheme = true
	if prefs.Theme == "light" || prefs.Theme == "dark" {
		a.themePreference = prefs.Theme
		a.followTheme = false
		if prefs.Theme == "dark" {
			a.themeMode = 1
		}
	}
	if prefs.FontSize >= 12 && prefs.FontSize <= 22 {
		a.fontSize = prefs.FontSize
	}
	if prefs.LineHeight >= 1.4 && prefs.LineHeight <= 2.2 {
		a.lineHeight = prefs.LineHeight
	}
	session := readSession()
	a.restoreSession = !session.Disabled
	a.fileNameHeading = session.FileNameHeading
	a.cardOpacityPref, a.cardBlurPref = prefs.CardOpacity, prefs.CardBlur
	if prefs.SidebarWidth > 0 {
		a.panelWidth = min(max(prefs.SidebarWidth, panelMinWidth), panelMaxWidth)
	}
	a.panelW = a.panelWidth
	// 新窗口就是一张空白未命名文档：光标停在空段落里，直接就能写。
	a.ed = mdedit.New("", a.editorOptions())
	a.loadDoc("")
	return a
}

// ---------------------------------------------------------------------------
// View

func (a *App) View(c *ui.Context) {
	a.mainMu.Lock()
	defer a.mainMu.Unlock()
	defer a.showToasts(c)
	a.followStickyLink()
	a.applyTheme(c)
	if a.slides.presenting && a.slidesVisible() {
		a.slidePresentation(c)
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeySlash) && !c.ShortcutRepeated() &&
		!a.cmdPalette && !a.quickOpen && !a.renameOpen && !a.settingsOpen && !a.aboutOpen && !a.kanban.dialog.open &&
		(a.slides.confirm == nil || !a.slides.confirm.open) && (a.slides.property == nil || !a.slides.property.open) {
		a.toggleSourceMode()
	}
	if kanban.IsPath(a.path) && !a.kanban.source && !a.kanban.dialog.open &&
		!a.cmdPalette && !a.quickOpen && !a.renameOpen && !a.settingsOpen && !a.aboutOpen && !c.FocusTakesText() {
		switch {
		case c.Shortcut(ui.Cmd, ui.KeyZ):
			a.kanbanUndo(false)
		case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ), c.Shortcut(ui.Cmd, ui.KeyY):
			a.kanbanUndo(true)
		}
	}
	if a.stickyVisible() && !a.busy && !c.FocusTakesText() &&
		!a.cmdPalette && !a.quickOpen && !a.renameOpen && !a.settingsOpen && !a.aboutOpen {
		switch {
		case c.Shortcut(ui.Cmd, ui.KeyZ):
			a.ed.Undo()
		case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ), c.Shortcut(ui.Cmd, ui.KeyY):
			a.ed.Redo()
		}
	}
	if a.slidesVisible() && a.slides.draft == nil && !c.FocusTakesText() && !a.cmdPalette && !a.quickOpen && !a.renameOpen && !a.settingsOpen && !a.aboutOpen &&
		(a.slides.confirm == nil || !a.slides.confirm.open) && (a.slides.property == nil || !a.slides.property.open) {
		switch {
		case c.Shortcut(ui.Cmd, ui.KeyZ):
			a.slideUndo(false)
		case c.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ), c.Shortcut(ui.Cmd, ui.KeyY):
			a.slideUndo(true)
		}
	}
	if c.Shortcut(ui.Cmd, ui.KeyP) {
		a.openCommandPalette()
	}
	target := float32(0)
	if a.panelOpen {
		target = 1
	}
	a.sidebarProgress = c.Root().AnimateTo("sidebar-progress", target, ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut})
	row := ui.Row(c).Fill()
	if c.Vibrancy() {
		// 亚克力在视图没画背景的地方透出来：轨道与面板后面是材料，
		// 编辑卡片仍是不透明的表面。材料只在支持它的窗口上有，其余
		// 平台画不透明的底色。
		c.Root().Background(ui.Transparent)
	} else {
		row.Background(a.windowBG())
	}
	row.Children(func() {
		windowWidth, _ := c.Size()
		minWidth := max(panelMinWidth, panelHeaderInset(c)+panelHeaderContentWidth)
		maxWidth := max(minWidth, min(panelMaxWidth, windowWidth-2*canvasPadding-cardMinWidth))
		a.sidebarDivider(c, minWidth, maxWidth)
		width := min(max(a.panelWidth, minWidth), maxWidth)
		a.panelW = width * a.sidebarProgress
		a.contextPanel(c, width)
		a.canvas(c)
	})

	a.windowControls(c)
	a.settingsDialog(c)
	a.renameDialog(c)
	a.quickOpenDialog(c)
	a.commandPaletteDialog(c)
	a.aboutDialog(c)
	a.kanbanDialog(c)
	a.slidesDialogs(c)
}

// windowBG is a single flat color, not a wash: the light side is a neutral
// canvas with a white editor card, the dark side a near-black canvas.
func (a *App) windowBG() ui.Color {
	if a.dark {
		return ui.Hex("#1a1a1a")
	}
	return ui.Hex("#f5f5f5")
}

func (a *App) applyTheme(c *ui.Context) {
	a.dark = a.themeMode == 1
	a.syncAppearance()
	t := *c.Theme()
	if a.dark {
		t.Dark = true
		t.Background = ui.Hex("#232328")
		t.Surface = ui.Hex("#2a2a30")
		t.SurfaceHover = ui.RGBA(255, 255, 255, 0.07)
		t.SurfacePressed = ui.RGBA(255, 255, 255, 0.12)
		t.Border = ui.RGBA(255, 255, 255, 0.07)
		t.Text = ui.Hex("#ececf0")
		t.TextMuted = ui.Hex("#a9a9b4")
		t.Accent = ui.Hex("#6b93ff")
		t.AccentHover = ui.Hex("#7fa3ff")
		t.AccentPressed = ui.Hex("#5580f0")
		t.AccentText = ui.Hex("#101014")
		t.Selection = ui.RGBA(107, 147, 255, 0.28)
		t.Focus = ui.Hex("#6b93ff")
	} else {
		t.Dark = false
		t.Background = ui.Hex("#ffffff")
		t.Surface = ui.Hex("#f3f3f6")
		t.SurfaceHover = ui.RGBA(0, 0, 0, 0.045)
		t.SurfacePressed = ui.RGBA(0, 0, 0, 0.08)
		t.Border = ui.RGBA(0, 0, 0, 0.07)
		t.Text = ui.Hex("#1d1d1f")
		t.TextMuted = ui.Hex("#6e6e78")
		t.Accent = ui.Hex("#3b6cf6")
		t.AccentHover = ui.Hex("#4d7cf7")
		t.AccentPressed = ui.Hex("#2f5ce0")
		t.AccentText = ui.Hex("#ffffff")
		t.Selection = ui.RGBA(59, 108, 246, 0.25)
		t.Focus = ui.Hex("#3b6cf6")
	}
	t.Radius = 7
	t.FontSize = 13
	c.SetTheme(&t)
}

// syncAppearance hands the theme to the system so its own surfaces follow:
// the acrylic behind the sidebar, and the title bar, are drawn
// by the desktop and would keep the desktop's appearance while the page
// switches to the other theme.
func (a *App) syncAppearance() {
	mode := a.themeMode
	if a.followTheme {
		mode = systemTheme
	}
	if a.themeApplied == mode {
		return
	}
	a.themeApplied = mode
	if a.followTheme {
		setAppAppearance(mygo.ThemeSystem)
		return
	}
	if a.themeMode == 1 {
		setAppAppearance(mygo.ThemeDark)
		return
	}
	setAppAppearance(mygo.ThemeLight)
}

// canvas is the editor card, inset from the window and the sidebar.
func (a *App) canvas(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Grow(1).FillHeight().MinWidth(0).Padding(canvasPadding).Children(func() {
		// 卡片底色是主题的卡片色乘一个不透明度，材料在它背后透出来。拖动
		// 滑杆时底色跟着走，用 AnimateColor 补上过渡，不会一跳一跳的。
		card := ui.Column(c).Fill().Radius(14).Clip().Label(locales.Editor())
		card.Background(card.AnimateColor("card-bg", a.cardColor(t.Dark), ui.Animation{Duration: 140 * time.Millisecond}))
		if t.Dark {
			card.Border(1, ui.RGBA(236, 236, 240, 0.12)).
				Shadow(0, 1, 1, 0, ui.RGBA(0, 0, 0, 0.2)).
				Shadow(0, 4, 6, -3, ui.RGBA(0, 0, 0, 0.24))
		} else {
			card.Border(1, ui.RGBA(0, 0, 0, 0.06)).
				Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.07)).
				Shadow(0, 1, 6, 0, ui.RGBA(0, 0, 0, 0.035))
		}
		card.Children(func() {
			a.editorContent(c)
		})
	})
}

// iconTint is the colour of the shell's line icons. In the light theme
// they keep the muted grey the labels use; on the dark shell that grey
// nearly vanishes, because the thin strokes antialias into the near-black
// surface, so they draw as a bright white there instead.
func iconTint(t *ui.Theme) ui.Color {
	if t.Dark {
		return ui.RGBA(255, 255, 255, 0.92)
	}
	return t.TextMuted
}

func (a *App) panelButton(c *ui.Context, icon *ui.SVG, label string, active bool, fn func()) {
	t := c.Theme()
	b := ui.ButtonBase(c).Basis(0).Grow(1).Height(panelButtonHeight).Radius(8).Padding(0).
		Justify(ui.Center).AlignItems(ui.Center).Label(label + locales.Panel()).Description(label)
	switch {
	case active:
		if t.Dark {
			b.Background(ui.RGBA(255, 255, 255, 0.08))
		} else {
			b.Background(t.Background)
			b.Shadow(0, 0.5, 2, 0, ui.RGBA(0, 0, 0, 0.06))
		}
	case b.Hovered():
		b.Background(t.SurfaceHover)
	}
	b.OnClick(fn)
	b.Children(func() {
		el := ui.Icon(c, icon).Size(16, 16)
		if active {
			el.TextColor(t.Accent)
		} else {
			el.TextColor(iconTint(t))
		}
	})
	a.panelTooltip(c, b, label)
}

// panelTooltip keeps module labels below and clear of the header.
func (a *App) panelTooltip(c *ui.Context, anchor ui.Element, label string) {
	t := c.Theme()
	fill, text := t.Inverse, t.InverseText
	if fill == ui.Transparent {
		fill = t.Text
	}
	if text == ui.Transparent {
		text = t.Background
	}
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.MaxWidth(220).Padding(5, 8).Radius(6).Background(fill).TextColor(text).
			FontSize(t.FontSize - 1)
		tip.Shadow(0, 2, 8, 0, ui.RGBA(0, 0, 0, 0.2))
		tip.Children(func() { ui.Text(c, label) })
		tip.AttachTo(anchor, ui.AnchorBottom, ui.AnchorTop).Margin(6, 0, 0, 0)
	})
}

// ---------------------------------------------------------------------------
// Context panel

func (a *App) contextPanel(c *ui.Context, width float32) {
	panel := ui.Column(c).Width(a.panelW).Shrink(0).FillHeight().Clip()
	if a.panelW < 0.5 || !a.panelOpen {
		return
	}
	panel.Children(func() {
		ui.Column(c).Width(width).FillHeight().
			Padding(canvasPadding+cardBorder, 0, 0, 0).Children(func() {
			a.panelHeader(c)
			a.panelToolbar(c)
			ui.Column(c).Grow(1).MinHeight(0).Children(func() {
				switch a.panel {
				case panelFiles:
					a.filesView(c)
				case panelOutline:
					a.outlineView(c)
				case panelSearch:
					a.searchView(c)
				}
			})
			a.panelFooter(c)
		})
	})
}

func (a *App) panelToolbar(c *ui.Context) {
	ui.Row(c).FillWidth().Height(panelButtonHeight).Shrink(0).Margin(0, 0, panelToolbarGap, 0).
		Gap(panelToolbarGap).Padding(0, panelToolbarInset).AlignItems(ui.Center).Children(func() {
		a.panelButton(c, iconFiles, locales.Files(), a.panelOpen && a.panel == panelFiles, func() { a.showPanel(panelFiles) })
		a.panelButton(c, iconOutline, locales.Outline(), a.panelOpen && a.panel == panelOutline, func() { a.showPanel(panelOutline) })
		a.panelButton(c, iconSearch, locales.Search(), a.panelOpen && a.panel == panelSearch, func() { a.showPanel(panelSearch) })
	})
}

func (a *App) panelFooter(c *ui.Context) {
	themeIcon, themeLabel := iconMoon, locales.SwitchToDark()
	if a.dark {
		themeIcon, themeLabel = iconSun, locales.SwitchToLight()
	}
	ui.Row(c).FillWidth().Height(34).Shrink(0).Justify(ui.End).AlignItems(ui.Center).Gap(2).Padding(0, 12, 8, 12).Children(func() {
		if runtime.GOOS == "windows" {
			a.smallIcon(c, iconGlobalClipping, locales.OpenClippings(), a.openGlobalClipping)
		}
		a.smallIcon(c, iconGlobalSticky, locales.OpenGlobalSticky(), a.openGlobalSticky)
		a.smallIcon(c, themeIcon, themeLabel, func() { a.chooseTheme(1 - a.themeMode) })
		a.smallIcon(c, iconSettings, locales.Settings(), a.openSettings)
	})
}

// sidebarDivider sits in the gap between the two panes. Resolve its drag
// before laying out either pane so both widths track the same frame.
func (a *App) sidebarDivider(c *ui.Context, minWidth, maxWidth float32) {
	if !a.panelOpen || a.sidebarProgress < 0.999 {
		return
	}
	handle := ui.Box(c).Key("sidebar-divider").Absolute().ZIndex(1).
		Top(canvasPadding).Bottom(canvasPadding).Width(canvasPadding).
		Cursor(ui.CursorResizeEW).Label(locales.ResizeSidebar())
	dx, _, held := handle.Dragged()
	switch {
	case handle.PressCanceled() && a.panelFoldedWidth > 0:
		a.restorePanelWidth()
		a.panelDrag = 0
	case held && dx != 0:
		if a.panelFoldedWidth == 0 {
			a.panelDrag = min(max(a.panelWidth, minWidth), maxWidth)
			a.panelFoldedWidth = a.panelWidth
		}
		a.panelDrag += dx
		a.panelWidth = min(max(a.panelDrag, minWidth), maxWidth)
	case !held && a.panelFoldedWidth > 0:
		fold := a.panelDrag < panelFoldOn
		a.panelDrag = 0
		if fold {
			a.collapsePanel()
		} else {
			a.panelFoldedWidth = 0
			a.saveSidebarWidth()
		}
	}
	if handle.DoubleClicked() {
		a.panelWidth = panelDefaultWidth
		a.saveSidebarWidth()
	}
	handle.Left(min(max(a.panelWidth, minWidth), maxWidth))
	if handle.Hovered() || held {
		handle.Radius(3).Background(c.Theme().Selection)
	}
}

func (a *App) smallIcon(c *ui.Context, icon *ui.SVG, label string, fn func()) {
	t := c.Theme()
	b := ui.ButtonBase(c).Size(smallIconSize, smallIconSize).Radius(6).Padding(0).
		Justify(ui.Center).AlignItems(ui.Center).Label(label).Tooltip(label)
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.OnClick(fn)
	b.Children(func() { ui.Icon(c, icon).Size(16, 16).TextColor(iconTint(t)) })
}

// filesView draws the workspace tree. Directories open lazily; the list builds
// only the rows in view, so a large repository is still quick.
func (a *App) filesView(c *ui.Context) {
	t := c.Theme()
	if a.root == "" {
		ui.Column(c).Fill().Center().Gap(10).Padding(20).Children(func() {
			ui.Icon(c, iconFolderOpen).Size(30, 30).TextColor(iconTint(t))
			// 一个入口、一个按钮：文件与文件夹都会结束空态；下拉里还有
			// 最近打开过的记录，点一下直接回到那里。
			open := ui.Button(c, locales.OpenFileOrFolder())
			open.Menu(func(m *ui.Menu) {
				if m.Item(locales.OpenFileMenu()).Chosen() {
					a.openFileDialog()
				}
				if m.Item(locales.OpenFolderMenu()).Chosen() {
					a.openFolderDialog()
				}
				live, labels := a.liveRecents()
				if len(live) > 0 {
					m.Separator()
					for i, r := range live {
						entry := r
						if m.Item(labels[i]).Chosen() {
							a.openRecent(entry)
						}
					}
				}
			})
		})
		return
	}

	// 新建文件/新建文件夹在列表内容顶部成排展示（Obsidian 的资源管理器
	// 头部方式），落在选中的文件夹里；未选中任何目录时落在根目录。
	var drop treeMove
	toolbar := ui.Row(c).Shrink(0).Padding(6, 10, 4, 6).Gap(2).AlignItems(ui.Center)
	if a.treeDrop(toolbar, a.root, &drop) {
		toolbar.Background(t.SurfaceHover)
	}
	toolbar.Children(func() {
		a.smallIcon(c, iconFilePlus, locales.NewFile(), func() { a.newFileIn(a.createTarget(), false) })
		a.smallIcon(c, iconFolderPlus, locales.NewFolder(), func() { a.newFolderIn(a.createTarget()) })
		ui.Text(c, locales.WorkspaceRoot()).FontSize(11).TextColor(t.TextMuted).Grow(1)
		a.smallIcon(c, iconChevronDown, locales.CollapseAll(), a.collapseAll)
	})

	rows := a.fileRows()
	if err := a.directoryError(a.root); err != nil {
		ui.Text(c, locales.WorkspaceReadFailed(err.Error())).TextColor(t.Danger).Wrap().Padding(8, 12)
		return
	}
	if len(rows) == 0 {
		ui.Column(c).Fill().Center().Gap(6).Padding(20).Children(func() {
			ui.Text(c, locales.EmptyWorkspace()).FontSize(12).TextColor(t.TextMuted)
			ui.Text(c, locales.SupportedTextFiles()).FontSize(10.5).TextColor(t.TextMuted)
		})
		return
	}
	ui.List(c, &a.fileList, len(rows), func(i int) {
		r := rows[i]
		row := ui.Row(c).Height(28).Radius(6).Gap(5).
			Padding(0, 8, 0, 4+float32(r.depth*14)).Cursor(ui.CursorPointer).Drag(treeDrag(r.path))
		over := r.dir && a.treeDrop(row, r.path, &drop)
		switch {
		case over:
			row.Background(t.SurfaceHover).Border(1, t.Accent)
		case r.path == a.selectedPath:
			if t.Dark {
				row.Background(ui.RGBA(255, 255, 255, 0.08))
			} else {
				row.Background(t.Background)
				row.Shadow(0, 0.5, 2, 0, ui.RGBA(0, 0, 0, 0.06))
			}
		case !r.dir && r.path == a.path:
			// 当前打开的文件在树里保持高亮（Obsidian 式）。
			row.Background(t.SurfaceHover)
		case row.Hovered():
			row.Background(t.SurfaceHover)
		}
		row.Children(func() {
			if r.dir {
				if a.expanded[r.path] {
					ui.Icon(c, iconChevronDown).Size(12, 12).TextColor(iconTint(t))
				} else {
					ui.Icon(c, iconChevron).Size(12, 12).TextColor(iconTint(t))
				}
				ui.Icon(c, iconFolder).Size(14, 14).TextColor(iconTint(t))
			} else {
				ui.Box(c).Width(12)
				ui.Icon(c, iconFile).Size(14, 14).TextColor(iconTint(t))
			}
			ui.Text(c, filepath.Base(r.path)).FontSize(12.5).TextColor(t.Text).
				SingleLine().Ellipsis("…")
			if r.dir && a.expanded[r.path] {
				if err := a.directoryError(r.path); err != nil {
					ui.Text(c, locales.Unreadable()).FontSize(11).TextColor(t.Danger).Tooltip(err.Error()).Shrink(0)
				}
			}
		})
		row.OnClick(func() {
			if r.dir {
				// 双击的第二下不算：连点不再表现为"展开又立刻折叠"。
				if last, ok := a.folderToggled[r.path]; ok && time.Since(last) < 300*time.Millisecond {
					return
				}
				a.folderToggled[r.path] = time.Now()
				a.expanded[r.path] = !a.expanded[r.path]
				if !a.expanded[r.path] && a.directoryError(r.path) != nil {
					a.dirMu.Lock()
					delete(a.dirs, r.path)
					delete(a.dirErrors, r.path)
					a.dirMu.Unlock()
				}
			} else {
				a.selectedPath = r.path
				a.requestOpen(r.path)
			}
		})
		a.fileMenu(c, row, r.path)
	}).ItemKey(func(index int) any { return rows[index].path }).Grow(1).Padding(0, 8).Gap(1)
	if drop.from != "" {
		a.moveTreeEntry(drop)
	}
}

type fileRow struct {
	path  string
	depth int
	dir   bool
}

func (a *App) fileRows() []fileRow {
	var out []fileRow
	if a.root == "" {
		return nil
	}
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		for _, p := range a.children(dir) {
			a.dirMu.Lock()
			dir := a.isDir[p]
			a.dirMu.Unlock()
			out = append(out, fileRow{path: p, depth: depth, dir: dir})
			if dir && a.expanded[p] {
				walk(p, depth+1)
			}
		}
	}
	walk(a.root, 0)
	return out
}

func (a *App) outlineView(c *ui.Context) {
	t := c.Theme()
	if len(a.headings) == 0 {
		ui.Column(c).Fill().Center().Padding(20).Children(func() {
			ui.Text(c, locales.OutlineEmpty()).FontSize(12).TextColor(t.TextMuted)
		})
		return
	}
	current := -1
	if a.mindVisible() {
		current = a.mind.selected
	} else {
		for i, h := range a.headings {
			if h.offset > a.ed.Caret() {
				break
			}
			current = i
		}
	}
	if current >= 0 {
		a.outlineRow = current
	}
	ui.List(c, &a.outlineState, len(a.headings), func(i int) {
		h := a.headings[i]
		row := ui.Row(c).Height(26).Radius(6).Padding(0, 8, 0, 6+float32(h.level-1)*14).
			Gap(7).AlignItems(ui.Center).Cursor(ui.CursorPointer)
		switch {
		case i == a.outlineRow:
			row.Background(t.SurfaceHover)
		case row.Hovered():
			row.Background(t.SurfaceHover)
		}
		row.Children(func() {
			// 层级条：H1 实心强调点，深层弱化为细条，替代整行大色块
			if i == a.outlineRow {
				ui.Box(c).Width(2.5).Height(14).Radius(1.5).Background(t.Accent)
			} else {
				ui.Box(c).Width(2.5).Height(14).Radius(1.5).Opacity(0)
			}
			label := ui.Text(c, h.text).SingleLine().Ellipsis("…")
			switch {
			case h.level == 1:
				label.FontSize(12.5).FontWeight(600).TextColor(t.Text)
			case h.level == 2:
				label.FontSize(12).FontWeight(500).TextColor(t.Text)
			default:
				label.FontSize(11.5).TextColor(t.TextMuted)
			}
		})
		row.OnClick(func() {
			a.outlineRow = i
			if a.revealSticky(h.offset, h.offset) || a.revealMind(h.offset, false) || a.kanbanOutline(h.offset) || a.revealSlide(h.offset) {
				return
			}
			if a.stickyVisible() {
				a.showStickySource()
			}
			if a.whiteboardVisible() {
				if !a.finishWhiteboardDraft() {
					return
				}
				a.showWhiteboardSource()
			}
			if mindmap.IsPath(a.path) {
				a.ed.Select(h.offset, h.offset)
			} else {
				a.ed.ScrollToOffset(h.offset)
			}
			a.ed.Focus()
		})
	}).Grow(1).Padding(0, 8).Gap(0)
}

// ---------------------------------------------------------------------------
// Editor

func (a *App) editorContent(c *ui.Context) {
	ui.Column(c).Fill().Children(func() {
		a.editorHeader(c)
		opts := a.editorOptions()
		var render func(*ui.Context)
		switch {
		case sticky.IsPath(a.path):
			render = a.stickyContent
		case whiteboard.IsPath(a.path):
			render = a.whiteboardContent
		case kanban.IsPath(a.path):
			render = a.kanbanContent
		case mindmap.IsPath(a.path):
			render = a.mindContent
		case slides.IsPath(a.path):
			render = a.slidesContent
		default:
			if strings.EqualFold(filepath.Ext(a.path), ".md") && !a.ed.SourceMode() {
				opts.MaxWidthForViewport = markdownWritingWidth
			}
			render = func(c *ui.Context) { a.ed.View(c).Grow(1) }
		}
		a.ed.SetOptions(opts)
		render(c)
	})
}

func markdownWritingWidth(viewportWidth float32) float32 {
	switch {
	case viewportWidth >= 2000:
		return 1200
	case viewportWidth >= 1600:
		return 1080
	default:
		return 960
	}
}

func (a *App) canToggleSourceMode() bool {
	return codeLanguage(a.path) == ""
}

func (a *App) toggleSourceMode() {
	if !a.canToggleSourceMode() || a.busy || a.kanban.dialog.open {
		return
	}
	if sticky.IsPath(a.path) {
		a.toggleStickySource()
		return
	}
	if whiteboard.IsPath(a.path) {
		a.toggleWhiteboardSource()
		return
	}
	if slides.IsPath(a.path) {
		a.toggleSlidesSource()
		return
	}
	if mindmap.IsPath(a.path) {
		a.toggleMindSource()
		return
	}
	if !a.finishDocumentDraft() {
		return
	}
	if kanban.IsPath(a.path) {
		if a.kanban.source && !a.kanban.pendingBoard {
			a.showKanbanBoard()
		} else {
			a.showKanbanSource()
		}
		a.invalidate()
		return
	}
	a.ed.ToggleSourceMode()
	a.ed.Focus()
}

func (a *App) sourceModeCommand() string {
	if sticky.IsPath(a.path) {
		if a.sticky.source {
			return locales.BackToSticky()
		}
		return locales.ViewStickySource()
	}
	if whiteboard.IsPath(a.path) {
		if a.whiteboard.source {
			return locales.BackToWhiteboard()
		}
		return locales.ViewWhiteboardSource()
	}
	if slides.IsPath(a.path) {
		if a.slides.source {
			return locales.BackToSlides()
		}
		return locales.ViewSlidesSource()
	}
	if mindmap.IsPath(a.path) {
		if a.mind.source {
			return locales.BackToMind()
		}
		return locales.ViewMindSource()
	}
	if kanban.IsPath(a.path) {
		if a.kanban.source {
			return locales.BackToKanban()
		}
		return locales.ViewKanbanSource()
	}
	if a.ed.SourceMode() {
		return locales.ExitSourceMode()
	}
	return locales.EnterSourceMode()
}

func (a *App) editorHeader(c *ui.Context) {
	t := c.Theme()
	// Windows and Linux put the view's own window buttons at the top right
	// (frame.go); the header keeps them clear. macOS keeps the system's
	// traffic lights at the left, and c.TitleBar says how much they take.
	bar := c.TitleBar()
	padRight := 18 + bar.Right
	if controlsAtRight {
		padRight += windowButtonsRoom
	}
	// 左边要避开 macOS 的红绿灯：它们画在窗口左上角，卡片折叠后贴到窗口
	// 左边，标题行就压在它们身上——所以这里按 TitleBar().Left 让位，和面板
	// 头部是同一套做法。8 是卡片自己的边距，红绿灯比它宽多少就再让多少。
	padLeft := float32(40)
	if !a.panelOpen {
		padLeft = max(8, bar.Left)
	}
	ui.Row(c).Height(editorHeaderH).Shrink(0).Padding(0, padRight, 0, padLeft).Gap(8).
		DragWindow().
		AlignItems(ui.Center).Children(func() {
		// The panel's reopen slot: the icon that brings the panel back
		// keeps this room at the header's left whether it shows or not,
		// so the title never slides when the panel folds away.
		if !a.panelOpen {
			a.smallIcon(c, iconPanelLeftOpen, locales.OpenSidebar(), func() { a.showPanel(a.panel) })
		}
		a.documentNameButton(c)
		if a.dirty {
			ui.Box(c).Size(6, 6).Radius(3).Background(t.Accent)
		}
		if a.path != "" {
			ui.Row(c).Gap(4).Padding(2, 6).Radius(6).Background(t.Surface).Children(func() {
				ui.Icon(c, iconFolder).Size(11, 11).TextColor(iconTint(t))
				ui.Text(c, a.location()).FontSize(11).TextColor(t.TextMuted).SingleLine().Ellipsis("…")
			})
		}
		ui.Spacer(c)
		if hasVisualEditor(a.path) || a.visualSaveError != nil {
			label, color := locales.Saved(), t.TextMuted
			switch {
			case a.visualSaveError != nil:
				label, color = locales.SaveFailed(), t.Danger
			case a.visualSaving != nil:
				label = locales.Saving()
			case a.dirty:
				label = locales.WaitingForAutosave()
			}
			state := ui.Text(c, label).FontSize(11).TextColor(color).SingleLine().Shrink(0)
			if a.visualSaveError != nil {
				state.Tooltip(a.visualSaveError.Error())
				if errors.Is(a.visualSaveError, errFileChanged) {
					ui.ButtonBase(c).Label(locales.SaveAs()).Tooltip(locales.SaveAs()).Padding(3, 5).Shrink(0).
						KeepFocus().OnClick(a.saveAs).Children(func() {
						ui.Text(c, locales.SaveAs()).FontSize(11).TextColor(t.Accent)
					})
				}
			}
		} else {
			ui.Text(c, locales.DocumentCounts(a.docChars, a.docLines)).FontSize(11).TextColor(t.TextMuted).SingleLine().Shrink(0)
		}
		if a.canToggleSourceMode() {
			button := ui.ButtonBase(c).Height(smallIconSize).Shrink(0).Padding(0, 8).Radius(6).KeepFocus().
				Label(a.sourceModeCommand()).OnClick(a.toggleSourceMode)
			label, selected := locales.Source(), a.ed.SourceMode()
			if sticky.IsPath(a.path) {
				selected = a.sticky.source
				if selected {
					label = locales.Sticky()
				}
			} else if whiteboard.IsPath(a.path) {
				selected = a.whiteboard.source
				if selected {
					label = locales.Whiteboard()
				}
			} else if kanban.IsPath(a.path) {
				selected = a.kanban.source
				if selected {
					label = locales.Kanban()
				}
			} else if mindmap.IsPath(a.path) {
				selected = a.mind.source
				if selected {
					label = locales.MindMap()
				}
			} else if slides.IsPath(a.path) {
				selected = a.slides.source
				if selected {
					label = locales.Slides()
				}
			}
			if selected {
				button.Background(t.SurfaceHover)
			}
			button.Children(func() { ui.Text(c, label).FontSize(11).SingleLine() })
		}
		if a.dirty {
			a.smallIcon(c, iconSave, locales.Save(), func() { a.save() })
		}
	})
}

// ---------------------------------------------------------------------------
// Files

func (a *App) setWorkspace(root string) {
	a.stopWorkspaceWatch()
	a.root = root
	a.clearTreeCache()
	a.expanded = map[string]bool{}
	a.folderToggled = map[string]time.Time{}
	a.fileList = ui.ListState{}
	a.selectedPath = ""
	if a.win != nil && !a.win.IsDestroyed() {
		a.startWorkspaceWatch(mygo.RunOnMain)
	}
	a.children(root)
	a.addRecent(root, true)
	a.panel = panelFiles
	a.panelOpen = true
}

func (a *App) children(dir string) []string {
	a.dirMu.Lock()
	defer a.dirMu.Unlock()
	if entries, ok := a.dirs[dir]; ok {
		return entries
	}
	if a.workspaceWatch != nil && dir != a.root {
		// Watch a subdirectory when the tree first looks inside it.
		_ = a.workspaceWatch.Add(dir)
	}
	des, err := os.ReadDir(dir)
	if err != nil {
		a.dirs[dir] = nil
		if a.dirErrors == nil {
			a.dirErrors = map[string]error{}
		}
		a.dirErrors[dir] = err
		return nil
	}
	names := make([]string, 0, len(des))
	modified := make(map[string]time.Time)
	for _, de := range des {
		name := de.Name()
		if strings.HasPrefix(name, ".") || name == "node_modules" {
			continue
		}
		path := filepath.Join(dir, name)
		if de.IsDir() {
			a.isDir[path] = true
			names = append(names, path)
			continue
		}
		if isEditableFile(path) {
			if info, err := de.Info(); err == nil {
				modified[path] = info.ModTime()
			}
			names = append(names, path)
		}
	}
	sort.SliceStable(names, func(i, j int) bool {
		di, dj := a.isDir[names[i]], a.isDir[names[j]]
		if di != dj {
			return di
		}
		if !di && !modified[names[i]].Equal(modified[names[j]]) {
			return modified[names[i]].After(modified[names[j]])
		}
		return strings.ToLower(filepath.Base(names[i])) < strings.ToLower(filepath.Base(names[j]))
	})
	delete(a.dirErrors, dir)
	a.dirs[dir] = names
	return names
}

func (a *App) directoryError(path string) error {
	a.dirMu.Lock()
	defer a.dirMu.Unlock()
	return a.dirErrors[path]
}

func (a *App) startBusy() {
	if a.busy {
		return
	}
	a.settleVisualSave()
	a.busy = true
	if a.win != nil {
		a.win.Invalidate()
	}
}

// finish runs the state change on the UI thread and clears the busy guard.
// Every blocking desktop dialog runs in a goroutine: MyGo's dialogs wait for
// the main loop, so calling one from a click callback deadlocks the window.
func (a *App) onMain(fn func()) {
	if a.win == nil {
		// Headless: there is no event loop to post to, so the caller is a
		// background goroutine. Serialize with the frame it would race.
		a.mainMu.Lock()
		defer a.mainMu.Unlock()
		fn()
		return
	}
	mygo.RunOnMain(fn)
}

func (a *App) finish(fn func()) {
	a.onMain(func() {
		if fn != nil {
			fn()
		}
		a.busy = false
		a.scheduleVisualSave()
		a.openPendingSystemFile()
		if a.win != nil {
			a.win.Invalidate()
		}
	})
}

func (a *App) openFolderDialog() {
	if a.busy {
		return
	}
	a.startBusy()
	go func() {
		paths, err := openDialog(mygo.OpenDialogOptions{
			Parent:    a.win,
			Title:     locales.OpenFolder(),
			Directory: true,
		})
		a.finish(func() {
			if err != nil {
				a.notifyError(locales.OpenFolderFailed(), err)
			} else if len(paths) > 0 {
				a.setWorkspace(paths[0])
			}
		})
	}()
}

func (a *App) openFileDialog() {
	if a.busy || !a.finishDocumentDraft() {
		return
	}
	a.flushVisualSave()
	a.startBusy()
	go func() {
		paths, err := openDialog(mygo.OpenDialogOptions{
			Parent: a.win,
			Title:  locales.OpenTextFile(),
			Filters: []mygo.FileFilter{
				{Name: locales.TextFiles(), Extensions: textFileFilter()},
			},
		})
		if err != nil {
			a.finish(func() { a.notifyError(locales.OpenPickerFailed(), err) })
			return
		}
		if len(paths) == 0 {
			a.finish(nil)
			return
		}
		a.openAfterConfirmation(paths[0], nil, nil)
	}()
}

func (a *App) openPathNow(path string) bool {
	if !isEditableFile(path) {
		a.notice(locales.UnsupportedFileType(filepath.Base(path)))
		a.invalidate()
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		a.notice(locales.OpenFailedDetail(err.Error()))
		a.invalidate()
		return false
	}
	if !isTextData(data) {
		a.notice(locales.NonTextFile(filepath.Base(path)))
		a.invalidate()
		return false
	}
	a.applyOpen(path, string(data))
	a.invalidate()
	return true
}

// openFileFromSystem opens a path the system handed over: a .md double-clicked
// in the Finder, dropped on the Dock icon, or passed on the command line. It is
// requestOpen — the same confirm-if-dirty, same unsupported-type notice — because
// a file from the system is a file the user asked to open, exactly as one picked
// in the panel is.
//
// mygo delivers it on the main thread, and it can arrive before the window
// exists: the file then waits until the window opens, so launching GoNotes by
// double-clicking shows that file rather than an empty document.
func (a *App) openFileFromSystem(path string) {
	if a.win == nil || a.win.IsDestroyed() || a.busy {
		a.pendingOpen = path
		return
	}
	a.requestOpen(path)
}

func (a *App) openPendingSystemFile() {
	if a.busy || a.win == nil || a.win.IsDestroyed() {
		return
	}
	for len(a.pendingClippings) > 0 && !a.busy {
		clip := a.pendingClippings[0]
		a.pendingClippings[0] = ""
		a.pendingClippings = a.pendingClippings[1:]
		a.openClippedFile(clip)
	}
	if a.busy || a.pendingOpen == "" {
		return
	}
	path := a.pendingOpen
	a.pendingOpen = ""
	a.requestOpen(path)
}

// requestOpen opens a path from the UI. A clean document opens at once; an
// edited one asks first, with the dialog off the UI thread.
func (a *App) requestOpen(path string) {
	a.requestOpenThen(path, nil)
}

func (a *App) requestOpenThen(path string, afterOpen func()) {
	if a.busy || !a.finishDocumentDraft() {
		return
	}
	if !isEditableFile(path) {
		a.notice(locales.UnsupportedFileType(filepath.Base(path)))
		a.invalidate()
		return
	}
	a.flushVisualSave()
	if !a.dirty {
		if a.openPathNow(path) && afterOpen != nil {
			afterOpen()
		}
		return
	}
	if a.win == nil {
		return
	}
	a.startBusy()
	go a.openAfterConfirmation(path, afterOpen, nil)
}

func (a *App) openAfterConfirmation(path string, afterOpen, skipped func()) {
	if !isEditableFile(path) {
		a.finish(func() { a.notice(locales.ChooseTextFile()) })
		return
	}
	revision, ok := a.confirmDiscardOffUI()
	if !ok {
		a.finish(skipped)
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		a.finish(func() { a.notifyError(locales.OpenFileFailed(), err) })
		return
	}
	if !isTextData(data) {
		a.finish(func() { a.notice(locales.OpenNonTextFile()) })
		return
	}
	a.finish(func() {
		if !a.canReplaceDoc(revision) {
			if skipped != nil {
				skipped()
			}
			return
		}
		a.applyOpen(path, string(data))
		if afterOpen != nil {
			afterOpen()
		}
	})
}

func (a *App) applyOpen(path, data string) {
	previousPath := a.path
	a.dismissToast("save:" + previousPath)
	a.path = path
	a.selectedPath = path
	a.loadDoc(data)
	a.lastAutoSaveFailure = ""
	a.loadVisualEditor(previousPath)
	a.dirty = false
	a.updateTitle()
	a.addRecent(path, false)
	a.ed.Focus()
}

func (a *App) newDoc() {
	if a.busy || !a.finishDocumentDraft() {
		return
	}
	a.flushVisualSave()
	if !a.dirty {
		a.resetDoc()
		return
	}
	a.startBusy()
	go func() {
		revision, ok := a.confirmDiscardOffUI()
		a.finish(func() {
			if ok && a.canReplaceDoc(revision) {
				a.resetDoc()
			}
		})
	}()
}

func (a *App) resetDoc() {
	previousPath := a.path
	a.dismissToast("save:" + previousPath)
	a.path = ""
	a.selectedPath = ""
	a.loadDoc("")
	a.lastAutoSaveFailure = ""
	a.loadVisualEditor(previousPath)
	a.dirty = false
	a.updateTitle()
	a.ed.Focus()
}

// collapseAll folds every expanded directory in the tree.
func (a *App) collapseAll() {
	for p := range a.expanded {
		a.expanded[p] = false
	}
	a.folderToggled = map[string]time.Time{}
	a.invalidate()
}

// createTarget is where panel "new" actions land: the selected folder when
// one is selected, otherwise the workspace root.
func (a *App) createTarget() string {
	a.dirMu.Lock()
	isDir := a.isDir[a.selectedPath]
	a.dirMu.Unlock()
	if a.selectedPath != "" && isDir {
		return a.selectedPath
	}
	return a.root
}

func (a *App) newFileIn(dir string, rename bool) {
	if !a.finishDocumentDraft() {
		return
	}
	path := uniquePath(dir, locales.Untitled(), ".md")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		a.notice(locales.CreateFailed(err.Error()))
		a.invalidate()
		return
	}
	a.openCreatedNote(path, rename || a.fileNameHeading, a.fileNameHeading)
}

func (a *App) createNoteIn(dir, name, suffix, source string, rename bool) {
	path := uniquePath(dir, name, suffix)
	a.createNoteAt(path, source, rename)
}

func (a *App) createNoteAt(path, source string, rename bool) {
	if !a.finishDocumentDraft() {
		return
	}
	if err := writeNote(path, source, fileVersion{}); err != nil {
		a.notice(locales.CreateFailed(err.Error()))
		a.invalidate()
		return
	}
	a.openCreatedNote(path, rename, false)
}

func (a *App) openCreatedNote(path string, rename, heading bool) {
	a.clearTreeCache()
	var afterOpen func()
	if rename {
		afterOpen = func() { a.beginRename(path); a.headingOnRename = heading }
	}
	a.requestOpenThen(path, afterOpen)
}

func (a *App) newFolderIn(dir string) {
	path := uniquePath(dir, locales.NewFolder(), "")
	if err := os.Mkdir(path, 0o755); err != nil {
		a.notice(locales.CreateFailed(err.Error()))
	} else {
		a.clearTreeCache()
	}
	a.invalidate()
}

func (a *App) clearTreeCache() {
	a.dirMu.Lock()
	a.dirs = map[string][]string{}
	a.dirErrors = nil
	a.isDir = map[string]bool{}
	a.dirMu.Unlock()
}

// fileMenu is the file tree's context menu: directory actions, path copying
// (relative or absolute), rename, trash and reveal.
func (a *App) fileMenu(c *ui.Context, row ui.Element, path string) {
	row.ContextMenu(func(m *ui.Menu) {
		a.dirMu.Lock()
		isDir := a.isDir[path]
		a.dirMu.Unlock()
		if isDir {
			if m.Item(locales.NewFile()).Chosen() {
				a.newFileIn(path, true)
			}
			if m.Item(locales.NewKanban()).Chosen() {
				a.newKanbanIn(path, true)
			}
			if m.Item(locales.NewMind()).Chosen() {
				a.newMindIn(path, true)
			}
			if m.Item(locales.NewSlides()).Chosen() {
				a.newSlidesIn(path, true)
			}
			if m.Item(locales.NewWhiteboard()).Chosen() {
				a.newWhiteboardIn(path, true)
			}
			if m.Item(locales.NewStickyCollection()).Chosen() {
				a.newStickyIn(path, true)
			}
			if m.Item(locales.NewFolder()).Chosen() {
				a.newFolderIn(path)
			}
			m.Separator()
		}
		if !isDir && sticky.IsPath(path) {
			if m.Item(locales.SetGlobalSticky()).Chosen() {
				a.setDefaultSticky(path)
			}
			m.Separator()
		}
		if m.Item(locales.CopyRelativePath()).Chosen() {
			a.copyPath(path, true)
		}
		if m.Item(locales.CopyAbsolutePath()).Chosen() {
			a.copyPath(path, false)
		}
		m.Separator()
		if m.Item(locales.RenameMenu()).Chosen() {
			a.beginRename(path)
		}
		if m.Item(locales.MoveToTrash()).Chosen() {
			a.trash(path)
		}
		m.Separator()
		if m.Item(locales.RevealInFinder()).Chosen() {
			mygo.Shell.ShowItemInFolder(path)
		}
	})
}

func (a *App) copyPath(path string, relative bool) {
	text := path
	if relative {
		if rel, err := filepath.Rel(a.root, path); err == nil && a.root != "" && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			text = rel
		} else {
			relative = false
		}
	}
	clipboardWrite(text)
	if relative {
		a.notice(locales.CopiedRelativePath())
	} else {
		a.notice(locales.CopiedAbsolutePath())
	}
	a.invalidate()
}

func (a *App) trash(path string) {
	if a.busy || !a.finishDocumentDraft() {
		return
	}
	a.startBusy()
	go func() {
		name := filepath.Base(path)
		res, err := messageDialog(mygo.MessageOptions{
			Parent:        a.win,
			Type:          mygo.MessageWarning,
			Message:       locales.TrashConfirm(name),
			Detail:        locales.CanRestoreFromTrash(),
			Buttons:       []string{locales.MoveToTrash(), locales.Cancel()},
			DefaultButton: 0,
			CancelButton:  1,
		})
		if err != nil || res.Button != 0 {
			a.finish(nil)
			return
		}
		if err := trashItem(path); err != nil {
			a.finish(func() { a.notifyError(locales.MoveToTrashFailed(), err) })
			return
		}
		a.finish(func() {
			if a.path == path {
				a.resetDoc()
			}
			a.clearTreeCache()
			a.notice(locales.MovedToTrash())
		})
	}()
}

func uniquePath(dir, base, ext string) string {
	path := filepath.Join(dir, base+ext)
	for i := 2; ; i++ {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return path
		}
		path = filepath.Join(dir, fmt.Sprintf("%s %d%s", base, i, ext))
	}
}

// ---------------------------------------------------------------------------
// markdownDefaultNote says what this row can do. macOS owns the choice of
// default app and asks before changing it; there is no default-apps settings
// page. A running .app can be handed to the system from here. A bundle-less
// `go run` cannot, and then Finder's Get Info is the way.
func (a *App) markdownDefaultNote() string {
	if a.markdownDefaultApp == "" {
		return locales.DefaultAppUnpacked()
	}
	return locales.DefaultAppInstructions()
}

// The document

// revealCurrentMarkdown shows the document being edited in the Finder, where
// macOS also lets you change which app opens a .md by hand: select the file,
// press ⌘I, and pick an app under "Open with". The settings row's 设为默认
// button asks the system directly when GoNotes runs from a .app; this Finder
// route remains for the bundle-less case and as the manual fallback. A
// document that has never been saved has no path, so there is nothing to
// reveal and nothing happens.
func (a *App) revealCurrentMarkdown() {
	if a.path == "" {
		return
	}
	if a.revealMarkdownInFinder != nil {
		a.revealMarkdownInFinder(a.path)
		return
	}
	mygo.Shell.ShowItemInFolder(a.path)
}

// setMarkdownAsDefault hands this running GoNotes.app to macOS. The system asks
// the user before changing a handler, so this returns while the answer is
// still outstanding; done fires after that answer.
func (a *App) setMarkdownAsDefault() {
	if a.markdownDefaultBusy || a.markdownDefaultApp == "" || a.markdownDefaultRequest == nil {
		return
	}
	a.markdownDefaultBusy = true
	a.markdownDefaultMsg = ""
	err := a.markdownDefaultRequest(a.markdownDefaultApp, func(err error) {
		a.onMain(func() {
			a.markdownDefaultBusy = false
			if err != nil {
				a.markdownDefaultMsg = locales.DefaultAppFailed(err.Error())
			} else {
				a.markdownDefaultMsg = locales.DefaultAppChanged()
			}
			a.invalidate()
		})
	})
	if err != nil {
		// 请求根本没送到系统，别再等一个不会来的 completion。
		a.markdownDefaultBusy = false
		a.markdownDefaultMsg = locales.DefaultAppFailed(err.Error())
	}
}

// docDir is the folder images and links of the document resolve in.
func (a *App) docDir() string {
	if a.path != "" {
		return filepath.Dir(a.path)
	}
	return a.root
}

// editorOptions are the editor's options, from the settings and the
// document being edited.
func (a *App) editorOptions() mdedit.Options {
	return mdedit.Options{
		FontSize:         float32(a.fontSize),
		LineHeight:       float32(a.lineHeight),
		BaseDir:          a.docDir(),
		Placeholder:      locales.StartWriting(),
		TitlePlaceholder: locales.Heading(),
		Label:            locales.Document(),
		Code:             codeLanguage(a.path),
		Invalidate:       a.invalidate,
		OnChange:         a.docChanged,
		OnLink:           a.openLink,
		SaveImage:        a.saveImage,
		OnNotice:         a.notice,
		OnDropFiles:      a.openDropped,
	}
}

// openDropped opens the first document among files dropped on the editor.
func (a *App) openDropped(paths []string) {
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			a.setWorkspace(p)
			a.invalidate()
			return
		}
		if isEditableFile(p) {
			a.requestOpen(p)
			return
		}
	}
}

// codeLanguage returns the language a file is code in, for the editor to
// show it as code, or "" for Markdown: .md files, and README-like files
// without an extension.
func codeLanguage(path string) string {
	if path == "" {
		return ""
	}
	base := filepath.Base(path)
	ext := strings.ToLower(filepath.Ext(base))
	switch ext {
	case ".md", ".markdown", ".mdx":
		return ""
	}
	if lang := editor.LanguageFor(base); lang != nil {
		if strings.EqualFold(lang.Name, "markdown") {
			return ""
		}
		return lang.Name
	}
	if ext == "" {
		return ""
	}
	return "text"
}

// loadDoc makes src the document, as opening a file does: the history of
// undo starts over. Windows line endings are kept as \n while editing and
// written back as they were.
func (a *App) loadDoc(src string) {
	a.dismissDocumentFeedback()
	a.settleVisualSave()
	a.visualSaveError = nil
	a.docID++
	a.docRevision++
	a.diskVersion = versionOf(src)
	a.crlf = strings.Contains(src, "\r\n")
	if a.crlf {
		src = strings.ReplaceAll(src, "\r\n", "\n")
	}
	a.ed.SetOptions(a.editorOptions())
	a.ed.SetSource(src)
	a.source = src
	a.docChars, a.docLines = countText(src)
	a.searchKey = searchCacheKey{}
	a.searchMatcher, a.searchError = nil, nil
	a.refreshHeadings()
}

// docChanged takes a change of the document from the editor: the user's
// typing, or an edit the app made through it.
func (a *App) docChanged() {
	src := a.ed.Source()
	if src == a.source {
		return
	}
	a.source = src
	a.kanban.match = nil
	a.mind.match = -1
	a.docChars, a.docLines = countText(src)
	a.dismissDocumentFeedback()
	a.docRevision++
	a.dirty = true
	a.refreshHeadings()
	a.updateTitle()
	if hasVisualEditor(a.path) {
		a.retryVisualSaveOnEdit()
	}
}

// refreshHeadings reads the outline from the editor's parse.
func (a *App) refreshHeadings() {
	a.headings = a.headings[:0]
	if mindmap.IsPath(a.path) && a.mindOutline() {
		return
	}
	for _, h := range a.ed.Headings() {
		a.headings = append(a.headings, heading{level: h.Level, text: h.Text, offset: h.Offset})
	}
	if a.outlineRow >= len(a.headings) {
		a.outlineRow = -1
	}
}

// editDoc replaces the document with src as a single undoable edit.
func (a *App) editDoc(src string) {
	a.ed.ReplaceAll(src)
	a.docChanged()
	a.invalidate()
}

// diskSource is the document as it is written to disk.
func (a *App) diskSource() string {
	if a.crlf {
		return strings.ReplaceAll(a.source, "\n", "\r\n")
	}
	return a.source
}

// openLink opens a link Cmd-clicked in the document: a heading of the
// document by its anchor, a document of the workspace by its path, or a
// page in the browser.
func (a *App) openLink(href string) {
	href = strings.TrimSpace(href)
	switch {
	case strings.HasPrefix(href, "#"):
		a.openHeading(href[1:])
	default:
		a.openLinkInDir(href, a.docDir())
	}
}

func (a *App) openLinkInDir(href, dir string) {
	href = strings.TrimSpace(href)
	switch {
	case href == "":
		return
	case strings.Contains(href, "://") || strings.HasPrefix(href, "mailto:"):
		a.openExternalLink(href)
		return
	}
	p, anchor, _ := strings.Cut(href, "#")
	p, _, _ = strings.Cut(p, "?")
	if decoded, err := url.PathUnescape(p); err == nil {
		p = decoded
	}
	if p == "" {
		return
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, filepath.FromSlash(p))
	}
	if st, err := os.Stat(p); err == nil && !st.IsDir() && isEditableFile(p) {
		if anchor == "" {
			a.requestOpen(p)
		} else {
			a.requestOpenThen(p, func() { a.openHeading(anchor) })
		}
		return
	}
	a.openLinkedFile(p)
}

func (a *App) openHeading(anchor string) {
	if decoded, err := url.PathUnescape(anchor); err == nil {
		anchor = decoded
	}
	offset, ok := headingAnchor(a.headings, strings.ToLower(anchor))
	if !ok {
		a.notice(locales.LinkHeadingNotFound())
		return
	}
	if !a.revealMind(offset, false) && !a.kanbanOutline(offset) && !a.revealSlide(offset) {
		a.ed.ScrollToOffset(offset)
	}
}

func headingAnchor(headings []heading, anchor string) (int, bool) {
	seen := make(map[string]int, len(headings))
	for _, h := range headings {
		base := headingSlug(h.text)
		name := base
		if n, taken := seen[base]; taken {
			for next := n + 1; ; next++ {
				name = fmt.Sprintf("%s-%d", base, next)
				if _, exists := seen[name]; !exists {
					seen[base] = next
					break
				}
			}
		}
		seen[name] = 0
		if name == anchor {
			return h.offset, true
		}
	}
	return 0, false
}

// headingSlug turns a heading's text into its case-insensitive anchor.
func headingSlug(text string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(text)) {
		switch {
		case r == ' ' || r == '-':
			b.WriteRune('-')
		case r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r > 127:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func countText(s string) (chars, lines int) {
	lines = 1
	for _, r := range s {
		switch r {
		case '\n':
			lines++
		case '\r', '\t', ' ':
		default:
			chars++
		}
	}
	return
}

func (a *App) displayName() string {
	if a.path == "" {
		return locales.Untitled()
	}
	return filepath.Base(a.path)
}

// suggestedFileName is the name the save dialog offers a document never
// saved: its title, the level-one heading on its first line, or
// Untitled.md when it has none.
func (a *App) suggestedFileName() string {
	first, _, _ := strings.Cut(strings.TrimLeft(a.source, "\n"), "\n")
	if strings.HasPrefix(first, "# ") && len(a.headings) > 0 && a.headings[0].level == 1 {
		if name := fileNameOf(a.headings[0].text); name != "" {
			return name + ".md"
		}
	}
	return "Untitled.md"
}

// fileNameOf turns a title into a file name: characters file systems
// refuse become spaces, runs of space one, and leading dots (a hidden
// file) and trailing dots and spaces (which Windows drops) go. A long
// title is cut. "" means the title gives no name.
func fileNameOf(title string) string {
	s := strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return ' '
		}
		return r
	}, title)
	s = strings.Trim(strings.Join(strings.Fields(s), " "), ". ")
	if r := []rune(s); len(r) > 80 {
		s = strings.TrimRight(string(r[:80]), ". ")
	}
	return s
}

func (a *App) location() string {
	if a.path == "" {
		return locales.Unsaved()
	}
	rootName := func() string {
		if a.root == "" {
			return ""
		}
		return filepath.Base(a.root)
	}()
	if a.root != "" {
		if rel, err := filepath.Rel(a.root, a.path); err == nil && !strings.HasPrefix(rel, "..") {
			dir := filepath.Dir(rel)
			if dir == "." {
				return rootName
			}
			if rootName == "" {
				return dir
			}
			return filepath.Join(rootName, dir)
		}
	}
	return filepath.Dir(a.path)
}

func (a *App) openSettings() {
	if runtime.GOOS == "windows" {
		a.refreshClippingSettings(nil)
	}
	a.settingsDrag = ui.Point{}
	a.settingsOpen = true
}

// panelTargetWidth 是面板的默认宽度，也是双击边缘恢复到的宽度。三个模块
// 共用这一个宽度：切换模块时面板不伸缩，编辑器不会跟着重排。
// showPanel switches modules and opens the sidebar at its chosen width.
func (a *App) showPanel(v panelView) {
	a.panel = v
	a.restorePanelWidth()
	a.panelOpen = true
	a.invalidate()
}

// restorePanelWidth puts the panel back at the width it should have: the one
// the drag before a fold left it at (panelFoldedWidth), else whatever width it
// already holds, else the module's default for a first open.
func (a *App) restorePanelWidth() {
	if a.panelFoldedWidth > 0.5 {
		a.panelWidth = a.panelFoldedWidth
		a.panelFoldedWidth = 0
		return
	}
	if a.panelWidth <= 0 {
		a.panelWidth = panelDefaultWidth
	}
}

// collapsePanel is the panel header's dedicated close control.
func (a *App) collapsePanel() {
	a.panelDrag = 0
	a.panelOpen = false
	a.invalidate()
}

func (a *App) togglePanel(v panelView) {
	if a.panelOpen && a.panel == v {
		a.collapsePanel()
		return
	}
	a.showPanel(v)
}

func (a *App) updateTitle() {
	if a.win == nil {
		return
	}
	name := a.displayName()
	if a.dirty {
		name = "● " + name
	}
	a.win.SetTitle(name + " — GoNotes")
}

func (a *App) invalidate() {
	if a.win != nil {
		a.win.Invalidate()
	}
}

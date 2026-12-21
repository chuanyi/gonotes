// Upstream: https://github.com/egoist/godraw
// Original godraw code: copyright and licensing rights remain with the
// upstream rights holders. See godraw/UPSTREAM.md for attribution and changes.

// Package app is the window of a drawing: the canvas, its panels and its
// keyboard, in MyGo's native UI, around a package editor Editor.
package app

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	_ "golang.org/x/image/webp"

	"go-notes-app/internal/whiteboard/godraw/doc"
	"go-notes-app/internal/whiteboard/godraw/editor"
	"go-notes-app/internal/whiteboard/godraw/geo"
	"go-notes-app/locales"
)

// Host is what a window asks of what holds it.
type Host interface {
	// Changed tells that the document has a new snapshot.
	Changed(d *doc.Drawing)
	// Update runs fn on the main thread, and draws a frame after it.
	Update(fn func())
	// Window returns the window, nil in tests.
	Window() *mygo.Window
}

// App is one window's state.
type App struct {
	ed   *editor.Editor
	host Host
	meas *measurer
	t0   time.Time

	theme string // "", "light" or "dark"

	canvasHandle                 ui.Handle
	scope                        ui.Handle
	canvasBounds                 ui.Rect
	history                      *EmbeddedHistory
	composingText, composingPage bool
	opacity                      float64 // bound to the opacity slider
	opacityLive                  bool

	geoOpen, pagesOpen, menuOpen, helpOpen, moreOpen bool
	headsOpen                                        bool
	minimap                                          bool
	stylesOpen                                       bool
	renamingPage                                     doc.ID
	renameText                                       string
	editKey                                          int
	lastEditing                                      doc.ID

	services ui.Services
	hasSvc   bool
	toast    string

	bitmaps              map[doc.ID]*ui.Bitmap
	decoded              map[doc.ID]string
	pending              map[doc.ID]bool
	readAttachment       func(string) ([]byte, error)
	writeAttachment      func(string, []byte) (string, error)
	imageError           func(string)
	exportFeedback       func(message, path string)
	attachmentGeneration uint64
	dark                 bool

	sizeBadge bool
}

// New returns the state of a window showing a drawing.
func New(d *doc.Drawing, host Host) *App {
	m := newMeasurer()
	a := &App{
		meas: m, host: host, t0: time.Now(),
		bitmaps: map[doc.ID]*ui.Bitmap{}, decoded: map[doc.ID]string{}, pending: map[doc.ID]bool{},
		minimap: false, sizeBadge: true,
	}
	a.ed = editor.New(d, m.measure)
	a.ed.OnChange = host.Changed
	return a
}

// Editor returns the window's editor.
func (a *App) Editor() *editor.Editor { return a.ed }

func (a *App) showSizeBadge() bool { return a.sizeBadge }

func (a *App) seconds(t time.Time) float64 { return t.Sub(a.t0).Seconds() }

// bitmapOf returns the decoded bitmap of an asset, nil until it is ready.
func (a *App) bitmapOf(id doc.ID) *ui.Bitmap {
	return a.bitmaps[id]
}

// SetAttachmentReader changes the base directory used to display local images.
func (a *App) SetAttachmentReader(read func(string) ([]byte, error)) {
	a.readAttachment = read
	a.attachmentGeneration++
	clear(a.pending)
	for id, src := range a.decoded {
		if !strings.HasPrefix(src, "data:") {
			delete(a.decoded, id)
			delete(a.bitmaps, id)
		}
	}
}

// decodeAssets decodes file attachments and inline images off the UI thread.
func (a *App) decodeAssets() {
	for id, asset := range a.ed.Doc.Assets {
		src := asset.Src
		if a.decoded[id] == src || a.pending[id] {
			continue
		}
		inline := strings.HasPrefix(src, "data:")
		reader := a.readAttachment
		if !inline && (reader == nil || strings.Contains(src, "://")) {
			a.decoded[id] = src
			continue
		}
		a.pending[id] = true
		generation := a.attachmentGeneration
		go func() {
			var bitmap *ui.Bitmap
			if inline {
				bitmap = decodeDataURL(src)
			} else if data, err := reader(src); err == nil {
				bitmap, _ = ui.DecodeBitmap(data)
			}
			a.host.Update(func() {
				if generation != a.attachmentGeneration {
					return
				}
				delete(a.pending, id)
				if asset := a.ed.Doc.Assets[id]; asset == nil || asset.Src != src {
					return
				}
				a.decoded[id] = src
				if bitmap != nil {
					a.bitmaps[id] = bitmap
				}
			})
		}()
	}
}

func decodeDataURL(src string) *ui.Bitmap {
	i := strings.IndexByte(src, ',')
	if i < 0 {
		return nil
	}
	data, err := base64.StdEncoding.DecodeString(src[i+1:])
	if err != nil {
		return nil
	}
	b, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	return b
}

// View builds the window.
func (a *App) View(c *ui.Context) {
	e := a.ed
	a.services = c.Services()
	a.hasSvc = true
	if a.history == nil {
		a.applyTheme(c)
	} else {
		e.DarkMode = c.Theme().Dark
	}
	a.canvasBounds = a.canvasHandle.Bounds(c)
	// The camera works in the size the canvas had last.
	if b := a.canvasBounds; b.W > 0 {
		e.VW, e.VH = float64(b.W), float64(b.H)
		e.FitNewPage()
	} else if a.history != nil {
		// The first embedded frame has no committed canvas bounds yet.
		c.AnimationFrame()
	}
	a.decodeAssets()
	e.ModsChanged(modsOf(c.Modifiers()))
	if len(e.Trails) > 0 {
		if e.AgeTrails(a.seconds(c.Now())); len(e.Trails) > 0 {
			c.AnimationFrame()
		}
	}
	if a.history == nil || a.scope.FocusWithin(c) {
		a.shortcuts(c)
	}
	ui.Box(c).Fill().Bind(&a.scope).Children(func() {
		a.canvas(c)
		a.textEditor(c)
		if !e.FocusMode {
			a.topLeft(c)
			a.stylePanel(c)
			a.toolbar(c)
			a.zoomPanel(c)
		}
	})
	a.helpDialog(c)
}

func (a *App) applyTheme(c *ui.Context) {
	var t *ui.Theme
	switch a.theme {
	case "light":
		t = ui.LightTheme()
	case "dark":
		t = ui.DarkTheme()
	default:
		// As the system has it.
		a.ed.DarkMode = c.Theme().Dark
		return
	}
	c.SetTheme(t)
	a.ed.DarkMode = t.Dark
}

func modsOf(m ui.Modifiers) editor.Mods {
	return editor.Mods{Shift: m&ui.Shift != 0, Alt: m&ui.Alt != 0, Cmd: m&ui.Cmd != 0, Ctrl: m&ui.Ctrl != 0}
}

// canvas builds the element the drawing is painted on and takes input on.
func (a *App) canvas(c *ui.Context) {
	e := a.ed
	cv := ui.Box(c.Key("canvas")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Focusable().FocusRing(false).Bind(&a.canvasHandle).
		Cursor(cursorOf(e.CursorNow()))
	cv.Label(locales.WbCanvas())
	cv.Draw(a.paintCanvas)
	cv.HandleInput(func(ev ui.InputEvent) bool { return a.input(c, ev) })
	cv.ContextMenu(a.contextMenu)
}

func cursorOf(k editor.Cursor) ui.Cursor {
	switch k {
	case editor.CursorCross:
		return ui.CursorCrosshair
	case editor.CursorText:
		return ui.CursorText
	case editor.CursorGrab:
		return ui.CursorGrab
	case editor.CursorGrabbing:
		return ui.CursorGrabbing
	case editor.CursorEW:
		return ui.CursorResizeEW
	case editor.CursorNS:
		return ui.CursorResizeNS
	case editor.CursorNESW:
		return ui.CursorResizeNESW
	case editor.CursorNWSE:
		return ui.CursorResizeNWSE
	case editor.CursorRotate:
		return ui.CursorMove
	case editor.CursorPointer:
		return ui.CursorPointer
	case editor.CursorMove:
		return ui.CursorMove
	}
	return ui.CursorDefault
}

// input takes the canvas's input as it comes.
func (a *App) input(c *ui.Context, ev ui.InputEvent) bool {
	e := a.ed
	t := a.seconds(ev.Time)
	x, y := float64(ev.X), float64(ev.Y)
	switch ev.Kind {
	case ui.InputPointerDown:
		a.canvasHandle.Focus(c)
		e.PointerDown(x, y, ev.Button, ev.Clicks, modsOf(ev.Mods), t)
		// The right button's menu opens as the framework's: only its press
		// is the editor's, for what it selects.
		return ev.Button != 1
	case ui.InputPointerMove:
		e.PointerMove(x, y, modsOf(ev.Mods), t)
		return true
	case ui.InputPointerUp:
		e.PointerUp(x, y, modsOf(ev.Mods), t)
		return true
	case ui.InputScroll:
		if ev.Mods&(ui.Cmd|ui.Ctrl) != 0 {
			e.ZoomAt(geo.V(x, y), math.Exp(-float64(ev.DY)*0.01))
		} else {
			e.Pan(float64(ev.DX), float64(ev.DY))
		}
		e.PointerMove(x, y, modsOf(ev.Mods), t)
		return true
	case ui.InputZoom:
		e.ZoomAt(geo.V(x, y), float64(ev.Scale))
		return true
	case ui.InputCommand:
		if a.history != nil {
			return a.command(ev.Text)
		}
	case ui.InputKeyDown:
		if ev.Key == ui.KeySpace && e.Editing == "" {
			e.SetSpace(true)
			return true
		}
		if a.history != nil && e.Editing == "" && a.renamingPage == "" && !a.helpOpen {
			return a.editKeyDown(ev.Mods, ev.Key)
		}
	case ui.InputKeyUp:
		if ev.Key == ui.KeySpace {
			e.SetSpace(false)
			return true
		}
	}
	return false
}

// textEditor builds the input over the shape whose text is being edited.
func (a *App) textEditor(c *ui.Context) {
	e := a.ed
	if e.Editing == "" {
		a.lastEditing = ""
		a.composingText = false
		return
	}
	if a.lastEditing != e.Editing {
		a.lastEditing = e.Editing
		a.editKey++
	}
	box, size, font, align, col := e.EditBox()
	if size == 0 {
		return
	}
	cam := e.Cam()
	m := e.PageMat(e.Editing)
	// Text that sizes itself gets a little room, on the side it grows to, to
	// keep what is typed from wrapping before the shape has grown to hold it.
	// Text that wraps wraps as it will show.
	if s := e.Doc.Shapes[e.Editing]; s != nil && s.Type == doc.TypeText && s.AutoSize {
		switch align {
		case "middle":
			box.X -= size / 2
		case "end":
			box.X -= size
		}
		box.W += size
	}
	// Room below for rounding, without moving the lines.
	box.H += 2 / cam.Z
	center := e.ToScreen(m.Apply(box.Center()))
	sw, sh := box.W*cam.Z, box.H*cam.Z
	input := ui.TextAreaBase(c.Key(a.editKey), &e.EditText).
		Absolute().Left(float32(center.X-sw/2)).Top(float32(center.Y-sh/2)).Size(float32(sw), float32(sh)).
		Font(family(font)).FontSize(float32(size * cam.Z)).LineHeight(editor.LineHeight).
		TextColor(toUI(col)).Label(locales.WbText()).AutoFocus().FocusRing(false)
	switch align {
	case "middle":
		input.TextAlign(ui.Center)
	case "end":
		input.TextAlign(ui.End)
	default:
		input.TextAlign(ui.Start)
	}
	if deg := m.Rotation() * 180 / math.Pi; math.Abs(deg) > 0.01 {
		input.Rotate(float32(deg))
	}
	a.composingText = input.Composing()
	input.OnChange(e.EditChanged)
}

// --- clipboard ---

func (a *App) copySelection() bool {
	data, text, err := a.ed.CopyData(a.copyImageAsset)
	if err != nil {
		a.reportImageError(locales.WhiteboardCopyImageFailed(), err)
		return false
	}
	if data == nil {
		return false
	}
	item := []transfer.Representation{transfer.Bytes(transfer.Format(editor.ClipboardFormat), data)}
	if text != "" {
		item = append(item, transfer.Bytes(transfer.Text, []byte(text)))
	}
	a.services.WriteClipboardData(transfer.New(transfer.NewItem(item...)))
	return true
}

func (a *App) paste() {
	e := a.ed
	formats := a.services.ClipboardFormats()
	has := func(f transfer.Format) bool {
		for _, g := range formats {
			if g == f {
				return true
			}
		}
		return false
	}
	// As in tldraw, what is pasted comes where it was if that shows, not at
	// the pointer.
	var at *geo.Vec
	switch {
	case has(transfer.Format(editor.ClipboardFormat)):
		d := a.services.ReadClipboardData(transfer.Format(editor.ClipboardFormat))
		if b, err := d.Read(transfer.Format(editor.ClipboardFormat)); err == nil {
			if err := e.Paste(b, at, a.pasteImageAsset); err != nil {
				a.reportImageError(locales.WhiteboardPasteFailed(), err)
			}
		}
	case has(transfer.PNG):
		d := a.services.ReadClipboardData(transfer.PNG)
		if b, err := d.Read(transfer.PNG); err == nil {
			a.insertImageData("image.png", "image/png", b, at)
		}
	default:
		e.PasteText(a.services.ReadClipboard())
	}
}

// insertImageData adds an image from its bytes.
func (a *App) insertImageData(name, mime string, data []byte, at *geo.Vec) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		a.reportImageError(locales.WhiteboardReadImageFailed(), err)
		return
	}
	if a.ed.ReadOnly {
		return
	}
	src, err := a.imageSource(mime, data)
	if err != nil {
		a.reportImageError(locales.WhiteboardSaveImageFailed(), err)
		return
	}
	a.ed.InsertImage(name, mime, src, float64(cfg.Width), float64(cfg.Height), at)
}

// --- files ---

func mimeOf(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	}
	return ""
}

// DropFiles adds the images among files dropped at a point of the window, in
// DIPs.
func (a *App) DropFiles(files []string, x, y float64) {
	a.dropFiles(files, a.ed.ToPage(geo.V(x, y)))
}

// dropFiles adds the images among files, around a point of the page. Reading
// them happens on the side.
func (a *App) dropFiles(files []string, at geo.Vec) {
	go func() {
		offset := 0.0
		for _, path := range files {
			mime := mimeOf(path)
			if mime == "" {
				continue
			}
			data, err := readDroppedImage(path)
			if err != nil {
				a.host.Update(func() { a.reportImageError(locales.WhiteboardReadImageFailed(), err) })
				continue
			}
			p := at.Add(geo.V(offset, offset))
			offset += 24
			name := filepath.Base(path)
			a.host.Update(func() { a.insertImageData(name, mime, data, &p) })
		}
	}()
}

func readDroppedImage(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, doc.MaxImageBytes+1))
	if err == nil && len(data) > doc.MaxImageBytes {
		err = errors.New(locales.ImageTooLarge())
	}
	return data, err
}

// InsertImageFromDialog asks for images, and adds them.
func (a *App) InsertImageFromDialog() {
	win := a.host.Window()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win, Title: locales.WbInsertImage(), Filters: []mygo.FileFilter{{Name: locales.Images(), Extensions: []string{"png", "jpg", "jpeg", "gif", "webp"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.host.Update(func() { a.dropFiles(paths, a.ed.ViewBox().Center()) })
	}()
}

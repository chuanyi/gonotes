package nativeui

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/clipapp"
	"go-notes-app/internal/platform"
	"go-notes-app/internal/sticky"
	"go-notes-app/locales"
)

const defaultStickyShortcut = "Ctrl+Alt+N"

type stickyPreferences struct {
	Path     string  `json:"path,omitempty"`
	Shortcut *string `json:"shortcut,omitempty"`
}

type stickyCapture struct {
	prefs                                  stickyPreferences
	defaultPath                            string
	pathError                              string
	shortcut, shortcutInput, settingsError string

	win       *mygo.Window
	target    string
	draft     *stickyDraft
	meta      sticky.Metadata
	clips     []clipapp.StickyRequest
	clipRetry bool
}

func stickyPreferencesPath() string {
	return filepath.Join(filepath.Dir(appearancePath()), "sticky.json")
}

func (a *App) loadStickyPreferences() {
	p := &a.capture.prefs
	if b, err := os.ReadFile(stickyPreferencesPath()); err == nil {
		if err := json.Unmarshal(b, p); err != nil {
			*p = stickyPreferences{}
		}
	}
	a.prepareStickyDefault()
	a.capture.shortcutInput = defaultStickyShortcut
	if p.Shortcut != nil {
		a.capture.shortcutInput = *p.Shortcut
	}
	if err := a.registerStickyShortcut(a.capture.shortcutInput); err != nil {
		a.capture.settingsError = err.Error()
	}
}

func (a *App) stickyPath() string {
	if a.capture.prefs.Path != "" {
		return a.capture.prefs.Path
	}
	return a.capture.defaultPath
}

func (a *App) prepareStickyDefault() {
	v := &a.capture
	v.pathError = ""
	var err error
	if v.prefs.Path != "" {
		err = a.validateDefaultSticky(v.prefs.Path)
	} else {
		v.defaultPath, err = platform.GoNotesDocumentsPath("inbox.sticky.md")
		if err == nil {
			err = ensureStickyInbox(v.defaultPath)
		}
		if err == nil {
			var resolved string
			resolved, err = filepath.EvalSymlinks(v.defaultPath)
			if err == nil {
				v.defaultPath = resolved
			}
		}
	}
	if err != nil {
		v.pathError = locales.GlobalStickyUseFailed(a.stickyPath(), err.Error())
	}
}

func ensureStickyInbox(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		info, err := os.Stat(path)
		if err == nil && !info.Mode().IsRegular() {
			return errors.New(locales.NotRegularFile(path))
		}
		return err
	}
	if err != nil {
		return err
	}
	_, err = f.WriteString(locales.StickyTemplate())
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}

func (a *App) openGlobalSticky() {
	if a.capture.pathError != "" {
		a.prepareStickyDefault()
	}
	path := a.stickyPath()
	if path == "" || a.capture.pathError != "" {
		message := a.capture.pathError
		if message == "" {
			message = locales.GlobalStickyNotReady()
		}
		a.notice(message)
		a.invalidate()
		return
	}
	if !sameSavePath(a.path, path) {
		a.requestOpen(path)
	}
}

func saveStickyPreferences(p stickyPreferences) error {
	path := stickyPreferencesPath()
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	version, err := readVersion(path)
	if err != nil {
		return err
	}
	return writeNote(path, string(b), version)
}

func (a *App) registerStickyShortcut(shortcut string) error {
	v := &a.capture
	if runtime.GOOS != "windows" || v.shortcut == shortcut {
		return nil
	}
	if shortcut != "" {
		if !strings.Contains(shortcut, "+") {
			return errors.New(locales.InvalidCaptureShortcut())
		}
		if !mygo.GlobalShortcut.IsRegistered(shortcut) {
			if err := mygo.GlobalShortcut.Register(shortcut, a.openStickyCapture); err != nil {
				return fmt.Errorf("%s: %w", locales.CaptureShortcutRegisterFailed(), err)
			}
			if v.shortcut != "" {
				mygo.GlobalShortcut.Unregister(v.shortcut)
			}
		}
	} else if v.shortcut != "" {
		mygo.GlobalShortcut.Unregister(v.shortcut)
	}
	v.shortcut = shortcut
	return nil
}

func (a *App) setDefaultSticky(path string) {
	v := &a.capture
	p := v.prefs
	if path != "" {
		var err error
		p.Path, err = filepath.EvalSymlinks(path)
		if err == nil {
			p.Path, err = filepath.Abs(p.Path)
		}
		if err == nil {
			err = a.validateDefaultSticky(p.Path)
		}
		if err != nil || !sticky.IsPath(path) {
			a.notice(locales.ChooseExistingSticky())
			return
		}
	} else {
		p.Path = ""
	}
	if err := saveStickyPreferences(p); err != nil {
		a.notice(locales.DefaultStickySaveFailed(err.Error()))
		return
	}
	v.prefs = p
	a.prepareStickyDefault()
	if p.Path == "" {
		if v.pathError != "" {
			a.notice(v.pathError)
		} else {
			a.notice(locales.DefaultStickyRestored(filepath.Base(a.stickyPath())))
		}
	} else {
		a.notice(locales.DefaultStickySet(filepath.Base(p.Path)))
	}
	a.invalidate()
}

func (a *App) applyStickyShortcut() {
	v := &a.capture
	next := strings.TrimSpace(v.shortcutInput)
	old := v.shortcut
	v.settingsError = ""
	if err := a.registerStickyShortcut(next); err != nil {
		v.settingsError = err.Error()
		return
	}
	p := v.prefs
	p.Shortcut = &next
	if err := saveStickyPreferences(p); err != nil {
		_ = a.registerStickyShortcut(old)
		v.settingsError = err.Error()
		return
	}
	v.prefs, v.shortcutInput = p, next
	a.notice(locales.CaptureShortcutUpdated())
}

func (a *App) openStickyCapture() {
	v := &a.capture
	if v.win != nil && !v.win.IsDestroyed() {
		v.win.Show()
		v.win.Focus()
		return
	}
	returnFocus := stickyForeground()
	v.target = a.stickyPath()
	v.draft = a.newStickyDraft("", "", &v.target)
	v.meta = sticky.NewMetadata(time.Now(), "")
	v.win = mygo.NewWindow(mygo.WindowOptions{
		Title: locales.CaptureTitle(), Width: 520, Height: 340, MinWidth: 360, MinHeight: 280,
		AlwaysOnTop: true, DisableMinimize: true, DisableMaximize: true, SkipTaskbar: true,
		AutoHideMenuBar: true, Content: ui.View(a.stickyCaptureView),
	})
	v.win.OnClosed(func() {
		v.win, v.draft = nil, nil
		restoreStickyForeground(returnFocus)
	})
	v.win.Show()
	v.win.Focus()
}

func (a *App) stickyCaptureView(c *ui.Context) {
	v := &a.capture
	d := v.draft
	if d == nil {
		return
	}
	save := func() {
		if d.editor.Composing() {
			return
		}
		body := d.editor.Source()
		if strings.TrimSpace(body) == "" {
			v.win.Close()
			return
		}
		err := a.validateDefaultSticky(v.target)
		if err == nil {
			if v.meta.Created == "" {
				v.meta = sticky.NewMetadata(time.Now(), "")
			}
			_, err = a.appendSticky(v.target, v.meta, body, true)
		}
		if err != nil {
			if errors.Is(err, sticky.ErrCreatedConflict) {
				v.meta = sticky.Metadata{}
			}
			d.problem = err.Error()
			return
		}
		v.win.Close()
	}
	c.OnWindowShortcut(ui.Ctrl, ui.KeyEnter, save)
	c.OnWindowShortcut(0, ui.KeyEscape, func() {
		if !d.editor.Composing() {
			v.win.Close()
		}
	})
	t := c.Theme()
	ui.Column(c).Fill().Padding(12).Gap(8).Background(t.Background).Children(func() {
		label := locales.ChooseCaptureTarget()
		if v.target != "" {
			label = locales.CaptureTarget(filepath.Base(v.target))
		}
		ui.Text(c, label).SingleLine().Ellipsis("…").Tooltip(v.target).TextColor(t.TextMuted)
		ui.Box(c).Grow(1).MinHeight(0).FillWidth().Radius(6).Clip().Border(1, t.Border).Children(func() { a.stickyEditorView(c, d) })
		if d.problem != "" {
			ui.Text(c, d.problem).FillWidth().TextColor(t.Danger)
		}
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, locales.SaveCaptureShortcut()).FontSize(11).TextColor(t.TextMuted).Grow(1)
			ui.Button(c, locales.Cancel()).OnClick(func() { v.win.Close() })
			ui.PrimaryButton(c, locales.SaveSticky()).OnClick(save)
		})
	})
}

// appendSticky is called on the application's main thread, serializing all
// producers with document switches and with each other.
func (a *App) appendSticky(path string, m sticky.Metadata, body string, durable bool) (bool, error) {
	if !sticky.IsPath(path) {
		return false, errors.New(locales.ChooseDefaultSticky())
	}
	if strings.TrimSpace(body) == "" {
		return false, nil
	}
	if a.busy || a.ed.Composing() {
		return false, errors.New(locales.FinishCurrentBeforeCapture())
	}
	if sameSavePath(a.path, path) {
		// Append at EOF without flushing the independent inline draft. The
		// draft's eventual commit resolves its record by stable ID.
		c, err := a.stickyCollection()
		if err != nil {
			return false, err
		}
		next, added, err := sticky.Append(a.source, c, m, body)
		if err != nil {
			return false, err
		}
		if added {
			if first, _ := a.sticky.browse.list.Visible(); first == 0 && a.sticky.tag == "" {
				a.sticky.browse.list.ScrollTo(0, ui.Start)
			}
			position := a.ed.ViewPosition()
			a.ed.Replace(len(a.source), len(a.source), next[len(a.source):])
			a.ed.RestoreViewPosition(position)
			a.docChanged()
		}
		if durable {
			if !added && !a.dirty {
				actual, err := readVersion(path)
				if err != nil {
					return false, err
				}
				if actual != a.diskVersion {
					return false, errFileChanged
				}
			}
			a.flushVisualSave()
			if a.visualSaveError != nil {
				return false, fmt.Errorf("%s: %w", locales.StickyHeldInEditor(), a.visualSaveError)
			}
			if a.dirty {
				return false, errors.New(locales.StickyEditsRetained())
			}
		}
		a.invalidate()
		return !added, nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, errors.New(locales.TargetStickyNotRegular())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	if !isTextData(data) {
		return false, errors.New(locales.TargetStickyNotText())
	}
	source := string(data)
	normalized := strings.ReplaceAll(source, "\r\n", "\n")
	c, err := sticky.Parse(normalized)
	if err != nil {
		return false, err
	}
	next, added, err := sticky.Append(normalized, c, m, body)
	if err != nil {
		return false, err
	}
	if !added {
		return true, nil
	}
	tail := next[len(normalized):]
	if strings.Contains(source, "\r\n") {
		tail = strings.ReplaceAll(tail, "\n", "\r\n")
	}
	if err := writeNote(path, source+tail, versionOf(source)); err != nil {
		return false, err
	}
	a.invalidateFileOrder(path)
	a.invalidate()
	return false, nil
}

func (a *App) enqueueStickyClip(arg string) {
	req, err := clipapp.TakeStickyRequest(arg)
	if err != nil {
		a.notice(locales.ClipReceiveDetail(err.Error()))
		a.invalidate()
		return
	}
	a.capture.clips = append(a.capture.clips, req)
	a.deliverStickyClips()
}

func (a *App) deliverStickyClips() {
	v := &a.capture
	if len(v.clips) == 0 {
		return
	}
	if a.busy || a.ed.Composing() || a.win == nil {
		if !v.clipRetry {
			v.clipRetry = true
			time.AfterFunc(200*time.Millisecond, func() {
				mygo.RunOnMain(func() { v.clipRetry = false; a.deliverStickyClips() })
			})
		}
		return
	}
	requests := v.clips
	v.clips = nil
	for _, req := range requests {
		path := a.stickyPath()
		clip := req.Clip
		created, _ := time.Parse(time.RFC3339, clip.Created)
		meta := sticky.NewMetadata(created, clip.Source)
		err := a.validateDefaultSticky(path)
		duplicate := false
		if err == nil {
			duplicate, err = a.appendSticky(path, meta, clip.Markdown, true)
		}
		status := locales.ClipAppended(filepath.Base(path))
		if err != nil {
			status = locales.ClipAppendFailed(err.Error())
		} else if duplicate {
			status = locales.ClipAlreadySaved()
		}
		if resultErr := req.Record(path, duplicate, err); resultErr != nil {
			status += locales.ClipStatusWriteFailed()
		}
		a.notice(status)
	}
	a.invalidate()
}

func (a *App) validateDefaultSticky(path string) error {
	if !sticky.IsPath(path) || !filepath.IsAbs(path) {
		return errors.New(locales.ChooseDefaultSticky())
	}
	resolved, err := filepath.EvalSymlinks(path)
	if errors.Is(err, os.ErrNotExist) && sameSavePath(a.path, path) {
		// The open version can still accept the capture and report a save
		// conflict for the removed file.
		return nil
	}
	if err != nil {
		return err
	}
	if resolved == path || (runtime.GOOS == "windows" && strings.EqualFold(resolved, path)) {
		info, err := os.Stat(path)
		if err == nil && !info.Mode().IsRegular() {
			return errors.New(locales.NotRegularFile(path))
		}
		return err
	}
	return errors.New(locales.DefaultStickyPathChanged())
}

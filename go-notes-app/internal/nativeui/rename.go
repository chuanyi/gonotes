package nativeui

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/kanban"
	"go-notes-app/internal/mindmap"
	"go-notes-app/internal/slides"
	"go-notes-app/internal/sticky"
	"go-notes-app/internal/whiteboard"
	"go-notes-app/locales"
)

// Markdown names are shown and edited without their extension. Keep the
// original spelling of the extension when renaming, including .MD.
func markdownExtension(path string) string {
	if sticky.IsPath(path) {
		return path[len(path)-len(sticky.Suffix):]
	}
	if whiteboard.IsPath(path) {
		return path[len(path)-len(whiteboard.Suffix):]
	}
	if slides.IsPath(path) {
		return path[len(path)-len(slides.Suffix):]
	}
	if mindmap.IsPath(path) {
		return path[len(path)-len(mindmap.Suffix):]
	}
	if kanban.IsPath(path) {
		return path[len(path)-len(kanban.Suffix):]
	}
	ext := filepath.Ext(path)
	switch strings.ToLower(ext) {
	case ".md", ".markdown", ".mdx":
		return ext
	}
	return ""
}

func (a *App) documentNameButton(c *ui.Context) {
	t := c.Theme()
	name := strings.TrimSuffix(a.displayName(), markdownExtension(a.path))
	label, tip := locales.RenameCurrent(), locales.ClickToRename()
	if a.path == "" {
		label, tip = locales.NameAndSave(), locales.ClickToNameAndSave()
	}
	b := ui.ButtonBase(c).Height(28).MaxWidth(280).Shrink(1).Padding(0, 6).Margin(0, 0, 0, -6).
		Radius(6).Cursor(ui.CursorPointer).Label(label).Tooltip(tip)
	switch {
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case b.Hovered():
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		ui.Text(c, name).FontSize(13).FontWeight(600).SingleLine().Ellipsis("…")
	})
	b.OnClick(a.renameCurrentDocument)
}

func (a *App) renameCurrentDocument() {
	if a.path == "" {
		a.saveAs()
		return
	}
	a.beginRename(a.path)
}

func (a *App) beginRename(path string) {
	a.headingOnRename = false
	a.renamePath = path
	a.renameExt = ""
	if st, err := os.Stat(path); err == nil && !st.IsDir() {
		a.renameExt = markdownExtension(path)
	}
	a.renameValue = strings.TrimSuffix(filepath.Base(path), a.renameExt)
	a.renameError = ""
	a.renameOpen = true
	a.invalidate()
}

func (a *App) renameDialog(c *ui.Context) {
	t := c.Theme()
	ui.Modal(c, &a.renameOpen, func() {
		ui.Text(c, locales.Rename()).FontSize(14).FontWeight(600)
		ui.Text(c, locales.NewName()).FontSize(12).TextColor(t.TextMuted)
		input := ui.TextInput(c, &a.renameValue).AutoFocus().Label(locales.NewName()).
			Invalid(a.renameError != "")
		if input.Changed() {
			a.renameError = ""
		}
		if a.renameExt != "" {
			ui.Text(c, locales.KeepExtension(a.renameExt)).FontSize(12).TextColor(t.TextMuted)
		}
		if a.renameError != "" {
			ui.Text(c, a.renameError).FontSize(12).TextColor(t.Danger)
		}
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if ui.Button(c, locales.Cancel()).Clicked() {
				a.renameOpen = false
			}
			if ui.PrimaryButton(c, locales.Rename()).Clicked() || input.Submitted() {
				a.applyRename()
			}
		})
	}).Width(420)
	if !a.renameOpen {
		a.headingOnRename = false
	}
}

func (a *App) applyRename() {
	name := strings.TrimSpace(a.renameValue)
	if name == "" || name == "." || name == ".." ||
		strings.ContainsAny(name, `/\:*?"<>|`) || strings.ContainsFunc(name, unicode.IsControl) {
		a.renameError = locales.InvalidFileName()
		a.invalidate()
		return
	}
	old := a.renamePath
	if old == "" {
		return
	}
	if a.renameExt != "" && (hasVisualEditor(old) || !hasVisualEditor(name)) {
		name = strings.TrimSuffix(name, markdownExtension(name)) + a.renameExt
	}
	newPath := filepath.Join(filepath.Dir(old), name)
	if newPath == old {
		a.renameOpen = false
		a.invalidate()
		return
	}
	// os.Rename can replace an existing file on Unix. A name conflict must
	// keep both documents and leave the dialog open for another name.
	if _, err := os.Lstat(newPath); !os.IsNotExist(err) {
		if err == nil {
			a.renameError = locales.FileNameExists()
		} else {
			a.renameError = locales.CannotUseName(err.Error())
		}
		a.invalidate()
		return
	}
	if !a.finishDocumentDraft() {
		return
	}
	a.settleVisualSave()
	if err := os.Rename(old, newPath); err != nil {
		a.scheduleVisualSave()
		a.renameError = locales.RenameFailed(err.Error())
		a.invalidate()
		return
	}
	title := strings.TrimSuffix(name, a.renameExt)
	initialize := a.headingOnRename && a.path == old && a.source == "" && !a.dirty &&
		!hasVisualEditor(newPath) && title != "" && title != locales.Untitled()
	a.followRenamedPath(old, newPath)
	if initialize {
		heading := "# " + headingEscape.Replace(title)
		src := heading + "\n\n"
		if err := writeNote(newPath, src, versionOf("")); err != nil {
			a.saveFailure(locales.SaveFailed(), err)
		} else {
			a.diskVersion = versionOf(src)
			a.ed.StartWithHeading(heading)
			a.docChanged()
			a.dirty = false

			a.ed.Focus()
		}
	}
	a.headingOnRename = false
	a.renameOpen = false
	a.renamePath = ""
	a.renameError = ""
	a.clearTreeCache()
	a.updateTitle()
	a.invalidate()
}

// The same dialog serves the file tree, so a renamed folder also updates
// any open document and recent entries inside it. The editor buffer and
// its undo history are left intact.
func (a *App) followRenamedPath(old, next string) {
	remap := func(path string) string {
		if path == "" {
			return path
		}
		rel, err := filepath.Rel(old, path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return path
		}
		return filepath.Join(next, rel)
	}
	if nextPath := remap(a.path); nextPath != a.path {
		previousPath := a.path
		a.path = nextPath
		a.docRevision++
		if whiteboard.IsPath(previousPath) && whiteboard.IsPath(nextPath) && a.whiteboard.revision+1 == a.docRevision {
			a.whiteboard.revision = a.docRevision
		}
		a.ed.SetOptions(a.editorOptions())
		if visualEditorChanged(previousPath, nextPath) {
			a.loadVisualEditor(previousPath)
		}
		a.refreshHeadings()
	}
	if path := remap(a.capture.prefs.Path); path != a.capture.prefs.Path {
		a.setDefaultSticky(path)
	}
	if a.capture.target != "" {
		a.capture.target = remap(a.capture.target)
	}
	a.selectedPath = remap(a.selectedPath)
	a.root = remap(a.root)
	for path, open := range a.expanded {
		if newPath := remap(path); newPath != path {
			delete(a.expanded, path)
			a.expanded[newPath] = open
		}
	}
	for i := range a.recents {
		a.recents[i].Path = remap(a.recents[i].Path)
	}
	a.persistRecents()
	a.scheduleVisualSave()
}

// Keep inline Markdown delimiters in file names literal.
var headingEscape = strings.NewReplacer("_", "\\_", "[", "&#91;", "]", "\\]", "#", "\\#", "~", "\\~", "$", "\\$", "&", "\\&", "`", "\\`")

package nativeui

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"

	"go-notes-app/internal/kanban"
	"go-notes-app/internal/mindmap"
	"go-notes-app/internal/slides"
	"go-notes-app/internal/sticky"
	"go-notes-app/internal/whiteboard"
	"go-notes-app/locales"
)

func hasVisualEditor(path string) bool {
	return kanban.IsPath(path) || mindmap.IsPath(path) || slides.IsPath(path) || whiteboard.IsPath(path) || sticky.IsPath(path)
}

func visualEditorChanged(from, to string) bool {
	return kanban.IsPath(from) != kanban.IsPath(to) || mindmap.IsPath(from) != mindmap.IsPath(to) || slides.IsPath(from) != slides.IsPath(to) || whiteboard.IsPath(from) != whiteboard.IsPath(to) || sticky.IsPath(from) != sticky.IsPath(to)
}

func (a *App) finishDocumentDraft() bool {
	if sticky.IsPath(a.path) {
		return a.finishStickyDraft()
	}
	if whiteboard.IsPath(a.path) {
		return a.finishWhiteboardDraft()
	}
	if slides.IsPath(a.path) {
		return a.finishSlidesDraft()
	}
	if mindmap.IsPath(a.path) {
		return a.finishMindDraft(true, false)
	}
	return a.finishKanbanDraft(true, false)
}

func (a *App) loadVisualEditor(previousPath string) {
	if sticky.IsPath(previousPath) {
		a.ed.SetSourceMode(a.sticky.previousSource)
	}
	a.sticky = stickyViewState{}
	if whiteboard.IsPath(previousPath) {
		a.ed.SetSourceMode(a.whiteboard.previousSource)
	}
	a.whiteboard = whiteboardViewState{}
	if slides.IsPath(previousPath) {
		if a.slides.presenting {
			a.exitSlides()
		}
		a.ed.SetSourceMode(a.slides.previousSource)
	}
	a.slides = slidesViewState{}
	if mindmap.IsPath(previousPath) {
		a.ed.SetSourceMode(a.mind.previousSource)
	}
	a.loadKanban(kanban.IsPath(previousPath))
	a.mind = mindViewState{match: -1, zoom: 1}
	if mindmap.IsPath(a.path) {
		a.mind.previousSource = a.ed.SourceMode()
		a.ed.SetSourceMode(true)
		_, err := a.mindMap()
		a.mind.source = err != nil
		a.mind.showFormatError = err != nil
		if err != nil {
			a.formatNotice(locales.MindOpenedInSource(), err)
		}
		a.mind.focus = err == nil
		a.mind.reveal = err == nil
	}
	if slides.IsPath(a.path) {
		a.loadSlides()
	}
	if whiteboard.IsPath(a.path) {
		a.loadWhiteboard()
	}
	if sticky.IsPath(a.path) {
		a.loadSticky()
	}
}

func (a *App) newMindIn(dir string, rename bool) {
	if a.busy || !a.finishDocumentDraft() {
		return
	}
	template := locales.MindTemplate()
	if dir == "" && a.path != "" {
		dir = filepath.Dir(a.path)
	}
	if dir != "" {
		a.createNoteIn(dir, locales.NewMind(), mindmap.Suffix, template, rename)
		return
	}
	a.startBusy()
	go func() {
		path, err := a.chooseSavePath(locales.NewMind() + mindmap.Suffix)
		if err != nil {
			a.finish(func() { a.notifyError(locales.ChooseNewFileFailed(), err) })
			return
		}
		a.finish(nil)
		a.onMain(func() {
			if path == "" {
				return
			}
			if !mindmap.IsPath(path) {
				path = strings.TrimSuffix(path, markdownExtension(path)) + mindmap.Suffix
			}
			a.createNoteAt(path, template, false)
		})
	}()
}

type mindViewState struct {
	source, previousSource, pendingToggle bool
	parsed, showFormatError               bool
	revision                              uint64
	tree                                  *mindmap.Map
	err                                   *mindmap.FormatError
	selected, match                       int
	focus, reveal, fit                    bool
	layout                                *mindLayout
	expanded                              map[int]bool
	draft                                 *mindDraft
	press                                 *mindPress
	panX, panY, zoom, width, height       float32
	anchor                                *ui.Point
}

type mindDraft struct {
	preview                  *mindmap.Map
	previewLayout            *mindLayout
	previewID                int
	size                     ui.Point
	measuredDraft            string
	value, problem           string
	node, parent, before     int
	revision                 uint64
	adding, focus, composing bool
	action                   draftAction
	advance                  ui.Key
}

func (a *App) mindMap() (*mindmap.Map, *mindmap.FormatError) {
	v := &a.mind
	if !v.parsed || v.revision != a.docRevision {
		tree, err := mindmap.Parse(a.source)
		v.installTree(tree, a.docRevision, err)
	}
	return v.tree, v.err
}

func (a *App) mindVisible() bool { return mindmap.IsPath(a.path) && !a.mind.source }

func mindInlines(title string) []parser.Inline {
	doc := parser.Parse("# " + title)
	for i := range doc.Children(0) {
		return doc.Inlines(i)
	}
	return nil
}

func mindBreak(in parser.Inline) bool {
	if in.Kind != parser.HTML {
		return false
	}
	switch strings.ToLower(in.Text) {
	case "<br>", "<br/>", "<br />":
		return true
	}
	return false
}

// Keep Markdown inline formatting in the draft. Only actual break tags
// become editable line feeds, so code spans and escaped tags survive.
func mindEditTitle(title, separator string) string {
	var out strings.Builder
	at := 0
	for _, in := range mindInlines(title) {
		if !mindBreak(in) {
			continue
		}
		start, end := in.Start-2, in.End-2 // the synthetic "# " prefix
		if start < at || end > len(title) {
			continue
		}
		out.WriteString(title[at:start])
		out.WriteString(separator)
		at = end
	}
	out.WriteString(title[at:])
	return out.String()
}

func mindTitle(title string) string {
	if text := parser.PlainText(mindInlines(mindEditTitle(title, " "))); text != "" {
		return text
	}
	return title
}

func (a *App) mindOutline() bool {
	v := &a.mind
	var nodes []mindmap.Node
	if v.revision == a.docRevision && v.tree != nil {
		nodes = v.tree.Nodes
	} else {
		nodes = mindmap.Outline(a.source)
	}
	if len(nodes) == 0 {
		return false
	}
	for _, n := range nodes {
		a.headings = append(a.headings, heading{level: n.Depth + 1, text: mindTitle(n.Title), offset: n.TextStart})
	}
	if a.outlineRow >= len(a.headings) {
		a.outlineRow = -1
	}
	return true
}

func (a *App) revealMind(offset int, match bool) bool {
	if !a.mindVisible() {
		return false
	}
	tree, err := a.mindMap()
	if err != nil {
		return false
	}
	id := tree.At(offset)
	d, revision := a.mind.draft, a.docRevision
	if !a.finishDocumentDraft() {
		return true
	}
	if d != nil && a.docRevision != revision {
		tree, err = a.mindMap()
		if err != nil {
			return false
		}
		if d.adding && id >= d.previewID {
			id++
		}
	}
	a.selectMind(tree, id, true)
	if match {
		a.mind.match = id
	}
	a.mind.focus = true
	a.invalidate()
	return true
}

func (a *App) selectMind(tree *mindmap.Map, id int, reveal bool) {
	v := &a.mind
	for p := tree.Nodes[id].Parent; p >= 0; p = tree.Nodes[p].Parent {
		v.expandForNavigation(tree, p)
	}
	v.selected, v.reveal = id, reveal
}

func (v *mindViewState) isFolded(tree *mindmap.Map, id int) bool {
	return tree.Nodes[id].Collapsed && !v.expanded[id]
}

func (v *mindViewState) expandForNavigation(tree *mindmap.Map, id int) {
	if v.isFolded(tree, id) {
		if v.expanded == nil {
			v.expanded = make(map[int]bool)
		}
		v.expanded[id] = true
		v.layout = nil
	}
}

func (a *App) showMindSource() {
	v := &a.mind
	if !v.source {
		if tree, err := a.mindMap(); err == nil && v.selected < len(tree.Nodes) {
			at := tree.Nodes[v.selected].TextStart
			a.ed.Select(at, at)
		}
	}
	v.source, v.pendingToggle, v.press = true, false, nil
	v.showFormatError = false
	a.ed.Focus()
	a.invalidate()
}

func (a *App) toggleMindSource() {
	v := &a.mind
	if a.ed.Composing() || v.draft != nil && v.draft.composing {
		v.pendingToggle = true
		return
	}
	v.pendingToggle = false
	if !a.finishDocumentDraft() {
		return
	}
	if !v.source {
		a.showMindSource()
		return
	}
	tree, err := a.mindMap()
	v.showFormatError = err != nil
	if err != nil {
		a.formatNotice(locales.MindCannotReturn(), err)
		a.ed.Select(err.Offset, err.Offset)
		a.ed.Focus()
		a.invalidate()
		return
	}
	v.source, v.focus = false, true
	a.selectMind(tree, tree.At(a.ed.Caret()), true)
	a.invalidate()
}

func (a *App) startMindDraft(tree *mindmap.Map, id int, adding, child bool) {
	v := &a.mind
	if a.busy || v.draft != nil {
		return
	}
	n := tree.Nodes[id]
	d := &mindDraft{node: id, parent: n.Parent, before: -1, value: mindEditTitle(n.Title, "\n"),
		preview: tree, previewID: id, adding: adding, focus: true, revision: a.docRevision}
	if adding {
		d.value = ""
		if child || id == 0 {
			d.parent = id
			v.expandForNavigation(tree, id)
		} else {
			siblings := tree.Nodes[n.Parent].Children
			for i, sibling := range siblings {
				if sibling == id && i+1 < len(siblings) {
					d.before = siblings[i+1]
					break
				}
			}
		}
	}
	if d.adding {
		source, offset := tree.Add(d.parent, d.before, locales.NewTopic())
		preview, err := mindmap.Parse(source)
		if err != nil {
			a.notice(err.Error())
			return
		}
		d.preview, d.previewID = preview, preview.At(offset)
	}
	v.selected, v.press, v.draft = id, nil, d
	v.reveal = true
	a.invalidate()
}

func (a *App) finishMindDraft(implicit, focus bool) bool {
	v, d := &a.mind, a.mind.draft
	if d == nil {
		return true
	}
	if d.composing || a.busy {
		return false
	}
	value := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(d.value)
	title := strings.TrimSpace(value)
	if d.adding && title == "" && implicit {
		v.draft, v.focus = nil, focus
		a.invalidate()
		return true
	}
	if title == "" {
		d.problem = locales.EnterTopicOrCancel()
		a.invalidate()
		return false
	}
	tree, err := a.mindMap()
	if err != nil || d.revision != a.docRevision {
		d.problem = locales.MindEditingConflict()
		a.invalidate()
		return false
	}
	original := tree.Nodes[d.node].Title
	title = strings.ReplaceAll(title, "\n", "<br>")
	if !d.adding && value == mindEditTitle(original, "\n") {
		title = original
	}
	source, offset := tree.Rename(d.node, title), tree.Nodes[d.node].Start
	if d.adding {
		source, offset = tree.Add(d.parent, d.before, title)
	}
	if err := a.commitMind(source, offset, true); err != nil {
		d.problem = err.Error()
		a.invalidate()
		return false
	}
	v.draft, v.focus = nil, focus
	return true
}

func (a *App) commitMind(source string, offset int, anchor bool) error {
	if a.busy || !a.mindVisible() {
		return errors.New(locales.MindCannotEdit())
	}
	if source == a.source {
		return nil
	}
	tree, err := mindmap.Parse(source)
	if err != nil {
		return err
	}
	v := &a.mind
	if anchor && v.layout != nil && v.selected < len(v.layout.nodes) {
		r := v.screen(v.layout.nodes[v.selected].rect)
		if v.draft != nil {
			r = v.draftRect()
		}
		v.anchor = &ui.Point{X: r.X, Y: r.Y + r.H/2}
	}
	// Stage the already validated parse for docChanged's outline refresh.
	v.installTree(tree, a.docRevision+1, nil)
	a.editDoc(source)
	a.selectMind(tree, tree.At(offset), true)
	return nil
}

func (v *mindViewState) installTree(tree *mindmap.Map, revision uint64, err *mindmap.FormatError) {
	if tree != nil && ((v.tree != nil && v.tree.Layout != tree.Layout) ||
		(v.tree == nil && tree.Layout == mindmap.Bilateral)) {
		v.fit = true
	}
	v.expanded = nil
	v.tree, v.revision, v.parsed, v.err, v.layout = tree, revision, true, err, nil
}

func (a *App) mindUndo(redo bool) {
	v := &a.mind
	if a.busy || v.draft != nil {
		return
	}
	old, err := a.mindMap()
	offset := 0
	if err == nil && v.selected < len(old.Nodes) {
		offset = old.Nodes[v.selected].Start
	}
	changed := false
	if redo {
		changed = a.ed.Redo()
	} else {
		changed = a.ed.Undo()
	}
	if changed {
		if tree, err := a.mindMap(); err == nil {
			a.selectMind(tree, tree.At(offset), true)
		}
		a.invalidate()
	}
}

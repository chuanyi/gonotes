package nativeui

import (
	"crypto/sha256"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/mdedit"
	"go-notes-app/internal/slides"
	"go-notes-app/locales"
)

type slidesViewState struct {
	source, previousSource, pendingToggle bool
	revision                              uint64
	deck                                  *slides.Deck
	err                                   error
	page                                  int
	list                                  ui.ListState
	viewport, body, railFocus             ui.Handle
	hits                                  slideHits
	notesOpen, previewDraft               bool
	positions                             map[int]slideEditPosition
	measuredWindow                        ui.Point
	measuredPage                          int
	measuredRevision                      uint64
	measuredNotes                         bool
	projection                            slideRenderer
	draft                                 *slideDraft
	confirm                               *slideChange
	property                              *slideProperty
	presenting                            bool
	playback                              slidePlayback
}

type slideEditPosition struct {
	source [32]byte
	view   mdedit.ViewPosition
	resume bool
}

type slideDraft struct {
	editor       *mdedit.Editor
	deck         *slides.Deck
	page         int
	notes        bool
	note         *slides.Comment
	body         slides.PageBody
	previewText  string
	preview      slides.Page
	previewReady bool
}

type slideChange struct {
	open                   bool
	revision               uint64
	source                 string
	page                   int
	order                  []int
	editTitle              bool
	title, message, action string
}

type slideProperty struct {
	open              bool
	revision          uint64
	page              int
	key, label, value string
	color             ui.Color
	picker            bool
	inputError        string
}

func (p *slideProperty) isColor() bool {
	return p.key == "color" || p.key == "backgroundColor"
}

func (a *App) slidesDeck() (*slides.Deck, error) {
	s := &a.slides
	if s.revision != a.docRevision || s.deck == nil && s.err == nil {
		s.deck, s.err = slides.Parse(a.source)
		s.revision = a.docRevision
	}
	return s.deck, s.err
}

func (a *App) slidesVisible() bool { return slides.IsPath(a.path) && !a.slides.source }

func (a *App) loadSlides() {
	s := &a.slides
	*s = slidesViewState{previousSource: a.ed.SourceMode()}
	a.ed.SetSourceMode(true)
	_, err := a.slidesDeck()
	s.source = err != nil
	if err != nil {
		a.formatNotice(locales.SlidesOpenedInSource(), err)
	}
}

func (a *App) newSlidesIn(dir string, rename bool) {
	if a.busy || !a.finishDocumentDraft() {
		return
	}
	if dir == "" && a.path != "" {
		dir = filepath.Dir(a.path)
	}
	if dir != "" {
		a.createNoteIn(dir, locales.NewSlides(), slides.Suffix, locales.SlidesTemplate(), rename)
		return
	}
	a.startBusy()
	go func() {
		path, err := a.chooseSavePath(locales.NewSlides() + slides.Suffix)
		if err != nil {
			a.finish(func() { a.notifyError(locales.ChooseNewFileFailed(), err) })
			return
		}
		a.finish(nil)
		a.onMain(func() {
			if path == "" {
				return
			}
			if !slides.IsPath(path) {
				path = strings.TrimSuffix(path, markdownExtension(path)) + slides.Suffix
			}
			a.createNoteAt(path, locales.SlidesTemplate(), false)
		})
	}()
}

func (a *App) slidesDraftEditor() *mdedit.Editor {
	if a.slidesVisible() && a.slides.draft != nil {
		return a.slides.draft.editor
	}
	return nil
}

func (a *App) showSlidesSource(offset int) {
	s := &a.slides
	s.source, s.pendingToggle = true, false
	a.ed.SetSourceMode(true)
	a.ed.Select(offset, offset)
	a.ed.Focus()
	a.invalidate()
}

func (a *App) toggleSlidesSource() {
	s := &a.slides
	if a.ed.Composing() || s.draft != nil && s.draft.editor.Composing() {
		s.pendingToggle = true
		return
	}
	s.pendingToggle = false
	if draft := s.draft; draft != nil && !draft.notes && draft.deck.Source == a.source {
		page := draft.deck.Pages[draft.page]
		if !a.finishSlidesDraft() {
			// An explicit source switch can keep an edit that changed the page boundaries.
			value, caret := draft.body.Restore(draft.editor.Source(), draft.editor.TrackedOffsets(), draft.editor.Caret())
			s.draft = nil
			a.editDoc(a.source[:page.Start] + value + a.source[page.End:])
			a.showSlidesSource(page.Start + caret)
			return
		}
	} else if !a.finishSlidesDraft() {
		return
	}
	d, err := a.slidesDeck()
	if s.source {
		if err != nil {
			a.formatNotice(locales.SlidesCannotReturn(), err)
			return
		}
		s.source = false
		a.selectSlide(d, d.At(a.ed.Caret()))
		return
	}
	if d != nil {
		a.showSlidesSource(d.Pages[min(s.page, len(d.Pages)-1)].Start)
	}
}

func (a *App) selectSlide(d *slides.Deck, index int) {
	s := &a.slides
	s.page = max(0, min(index, len(d.Pages)-1))
	s.list.ScrollIntoView(s.page)
	a.invalidate()
}

func (a *App) navigateSlide(index int) {
	a.navigateToSlide(index, true)
}

func (a *App) navigateToSlide(index int, restore bool) {
	s := &a.slides
	leaving := s.page
	editing := s.draft != nil && !s.draft.notes
	if index == leaving || !a.finishSlidesDraft() {
		return
	}
	if pos, ok := s.positions[leaving]; editing && ok {
		pos.resume = true
		s.positions[leaving] = pos
	}
	if d, err := a.slidesDeck(); err == nil {
		a.selectSlide(d, index)
		if pos, ok := s.positions[s.page]; restore && ok && pos.resume {
			if body := d.EditBody(a.slides.page); sha256.Sum256([]byte(body.Text)) == pos.source {
				a.startSlideDraft(false, nil)
			}
		}
	}
}

func (a *App) revealSlide(offset int) bool {
	if !a.slidesVisible() {
		return false
	}
	d, err := a.slidesDeck()
	if err != nil || !a.finishSlidesDraft() {
		return false
	}
	d, err = a.slidesDeck()
	if err != nil {
		return false
	}
	a.selectSlide(d, d.At(offset))
	return true
}

func (a *App) startSlideDraft(notes bool, note *slides.Comment) {
	a.openSlideDraft(notes, note, -1)
}

func (a *App) openSlideDraft(notes bool, note *slides.Comment, sourceOffset int) {
	if a.busy || !a.finishSlidesDraft() {
		return
	}
	d, err := a.slidesDeck()
	if err != nil {
		return
	}
	i := a.slides.page
	opt := a.editorOptions()
	opt.Label = locales.SlideBody()
	opt.TitlePlaceholder, opt.Placeholder = "", locales.EnterSlideMarkdown()
	opt.OnChange = a.invalidate
	opt.OnLink = nil
	opt.OnDropFiles = nil
	opt.FontSize = 18
	if notes {
		opt.Code = "text"
		opt.Label = locales.SpeakerNotes()
		opt.Placeholder = locales.EnterSpeakerNotes()
		opt.SaveImage = nil
	}
	draft := &slideDraft{deck: d, page: i, notes: notes, note: note}
	var src string
	if notes {
		if note != nil {
			src = note.Text
		}
	} else {
		draft.body = d.EditBody(i)
		src = draft.body.Text
		opt.TrackedOffsets = draft.body.Offsets
	}
	draft.editor = mdedit.New(src, opt)
	s := &a.slides
	s.draft = draft
	s.previewDraft = false
	if notes {
		s.notesOpen = true
	} else if sourceOffset >= 0 {
		draft.editor.ScrollToOffset(draft.body.EditOffset(sourceOffset - d.Pages[i].Start))
	} else if pos, ok := s.positions[i]; ok && pos.source == sha256.Sum256([]byte(src)) {
		draft.editor.RestoreViewPosition(pos.view)
	}
	draft.editor.Focus()
	a.invalidate()
}

func (a *App) finishSlidesDraft() bool {
	s := &a.slides
	d := s.draft
	if d == nil {
		return true
	}
	if d.editor.Composing() {
		return false
	}
	if d.deck.Source != a.source {
		a.notice(locales.SlidesEditingConflict())
		return false
	}
	var src string
	var err error
	value := d.editor.Source()
	if d.notes {
		if d.note != nil && value == d.note.Text {
			src = a.source
		} else {
			src, err = d.deck.SetNote(d.page, d.note, value)
		}
	} else {
		src, err = d.body.Commit(d.deck, d.page, value, d.editor.TrackedOffsets())
	}
	if err != nil {
		a.notice(err.Error())
		return false
	}
	s.draft = nil
	s.previewDraft = false
	a.editDoc(src)
	if !d.notes {
		if current, err := a.slidesDeck(); err == nil {
			saved := current.EditBody(d.page).Text
			if s.positions == nil {
				s.positions = make(map[int]slideEditPosition)
			}
			if strings.HasPrefix(saved, value) {
				s.positions[d.page] = slideEditPosition{source: sha256.Sum256([]byte(saved)), view: d.editor.ViewPosition()}
			} else {
				delete(s.positions, d.page)
			}
		}
	}
	return true
}

func (a *App) arrangeSlides(order []int, index int) {
	if a.busy || !a.finishSlidesDraft() {
		return
	}
	d, err := a.slidesDeck()
	if err != nil {
		return
	}
	src, changed, err := d.Arrange(order)
	if err != nil {
		a.notice(err.Error())
		return
	}
	change := &slideChange{open: changed, revision: a.docRevision, source: src, page: index, order: order, editTitle: order[index] < 0}
	if changed {
		a.slides.confirm = change
		a.invalidate()
		return
	}
	a.applySlideOrder(change)
}

func (a *App) applySlideOrder(change *slideChange) {
	s := &a.slides
	if len(s.positions) != 0 {
		old := s.positions
		s.positions = make(map[int]slideEditPosition, len(old))
		for i, id := range change.order {
			if pos, ok := old[id]; ok {
				s.positions[i] = pos
				delete(old, id)
			}
		}
	}
	a.applySlideChange(change.source, change.page)
	if change.editTitle {
		a.startSlideDraft(false, nil)
		if d := s.draft; d != nil {
			title := locales.NewSlides()
			if i := strings.Index(d.editor.Source(), title); i >= 0 {
				d.editor.Select(i, i+len(title))
			}
		}
	}
}

func (a *App) addSlide() { a.insertSlideAfter(a.slides.page, false) }

func (a *App) duplicateSlide() { a.insertSlideAfter(a.slides.page, true) }

func (a *App) insertSlideAfter(page int, duplicate bool) {
	d, err := a.slidesDeck()
	if err != nil || page < 0 || page >= len(d.Pages) {
		return
	}
	entry := -1
	if duplicate {
		entry = page
	}
	a.arrangeSlides(slices.Insert(slideOrder(len(d.Pages)), page+1, entry), page+1)
}

func slideOrder(count int) []int {
	out := make([]int, count)
	for i := range out {
		out[i] = i
	}
	return out
}

func (a *App) moveSlide(count, from, to int) {
	if from == to || to < 0 || to >= count {
		return
	}
	order := slideOrder(count)
	order = slices.Delete(order, from, from+1)
	a.arrangeSlides(slices.Insert(order, to, from), to)
}

func (a *App) applySlideChange(source string, index int) {
	a.editDoc(source)
	if d, err := a.slidesDeck(); err == nil {
		a.selectSlide(d, index)
	}
}

func (a *App) setSlideDirective(page int, key, value string) {
	if !a.finishSlidesDraft() {
		return
	}
	d, err := a.slidesDeck()
	if err != nil {
		return
	}
	src, err := d.SetDirective(page, key, value)
	if err != nil {
		a.notice(err.Error())
		return
	}
	a.applySlideChange(src, page)
}

func (a *App) slideUndo(redo bool) {
	if a.busy || a.slides.draft != nil {
		return
	}
	if redo {
		a.ed.Redo()
	} else {
		a.ed.Undo()
	}
	if d, err := a.slidesDeck(); err == nil {
		a.selectSlide(d, a.slides.page)
	}
}

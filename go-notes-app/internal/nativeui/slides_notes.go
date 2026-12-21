package nativeui

import (
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/slides"
	"go-notes-app/locales"
)

func (a *App) toggleSlideNotes() {
	s := &a.slides
	if s.notesOpen && s.draft != nil && s.draft.notes && !a.finishSlidesDraft() {
		return
	}
	s.notesOpen = !s.notesOpen
	a.invalidate()
}

func (a *App) slideNotes(c *ui.Context, p slides.Page) {
	s := &a.slides
	draft := s.draft
	editing := draft != nil && draft.notes
	ui.Column(c).Key("slide-notes-pane").Label(locales.SlideSpeakerNotes()).Height(140).Shrink(0).MinWidth(0).
		Background(c.Theme().Surface).Children(func() {
		ui.Box(c).Height(1).FillWidth().Background(c.Theme().Border)
		ui.Row(c).Gap(6).Padding(4, 10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.SlideSpeakerNotes()).FontSize(12).FontWeight(600)
			ui.Spacer(c)
			if !editing {
				ui.Button(c, locales.AddNotes()).OnClick(func() { a.startSlideDraft(true, nil) })
			}
			ui.Button(c, locales.Collapse()).Label(locales.CollapseNotes()).OnClick(a.toggleSlideNotes)
		})
		if editing {
			draft.editor.View(c).Grow(1).MinHeight(0)
			return
		}
		ui.Scroll(c).Grow(1).MinHeight(0).Padding(4, 10).Children(func() {
			n := 0
			for i := range p.Comments {
				note := &p.Comments[i]
				if note.Directives != nil {
					continue
				}
				n++
				ui.ButtonBase(c).Key(i).Label(locales.EditNotesNumber(n)).FillWidth().
					Padding(5, 6).Radius(4).Justify(ui.Start).AlignItems(ui.Start).OnClick(func() { a.startSlideDraft(true, note) }).
					Children(func() { ui.Text(c, note.Text).FillWidth().TextAlign(ui.Start).FontSize(12).TextColor(c.Theme().Text) })
			}
		})
	})
}

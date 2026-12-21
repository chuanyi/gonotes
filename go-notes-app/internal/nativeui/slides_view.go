package nativeui

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/slides"
	"go-notes-app/locales"
)

type slideDrag struct {
	revision uint64
	index    int
}

func (a *App) slidesContent(c *ui.Context) {
	s := &a.slides
	if s.pendingToggle && !a.ed.Composing() && (s.draft == nil || !s.draft.editor.Composing()) {
		a.toggleSlidesSource()
	}
	if s.source {
		if s.err != nil && s.revision == a.docRevision {
			ui.Text(c, s.err.Error()).TextColor(c.Theme().Danger).Padding(5, 12)
		}
		a.ed.View(c).Grow(1).MinHeight(0)
		return
	}
	d, err := a.slidesDeck()
	if err != nil {
		a.showSlidesSource(a.ed.Caret())
		a.formatNotice(locales.ReturnedToSlidesSource(), err)
		ui.Text(c, err.Error()).TextColor(c.Theme().Danger).Padding(5, 12)
		a.ed.View(c).Grow(1).MinHeight(0)
		return
	}
	i := min(s.page, len(d.Pages)-1)
	s.page = i
	w, _ := c.Size()
	rail := w-a.panelW >= 620
	var move *slideDrag
	target := 0
	if rail && s.railFocus.Focused(c) {
		switch {
		case c.Shortcut(ui.Alt, ui.KeyUp):
			a.moveSlide(len(d.Pages), i, i-1)
		case c.Shortcut(ui.Alt, ui.KeyDown):
			a.moveSlide(len(d.Pages), i, i+1)
		case c.Shortcut(ui.Cmd, ui.KeyD):
			a.duplicateSlide()
		case c.Shortcut(ui.Cmd, ui.KeyEnter):
			a.addSlide()
		case c.Shortcut(0, ui.KeyUp):
			a.navigateToSlide(max(0, i-1), false)
		case c.Shortcut(0, ui.KeyDown):
			a.navigateToSlide(min(len(d.Pages)-1, i+1), false)
		case c.Shortcut(0, ui.KeyEnter):
			a.startSlideDraft(false, nil)
		}
		d, _ = a.slidesDeck()
		i = s.page
	}
	p := d.Pages[i]
	a.slideToolbar(c, d, i)
	ui.Row(c).Grow(1).MinHeight(0).MinWidth(0).Children(func() {
		if rail {
			list := ui.List(c.Key("slides-pages"), &s.list, len(d.Pages)).Width(133).FillHeight().Shrink(0).Focusable().Bind(&s.railFocus).Label(locales.SlideSidebar())
			list.Rows(func(row ui.ListRow) {
				j := row.Index
				page := d.Pages[j]
				item := ui.ButtonBase(c).Key(fmt.Sprintf("slide-thumb-%d", j)).Label(locales.SlidePageNumber(j + 1)).
					Height(93).FillWidth().Padding(5).Radius(6).KeepFocus().OnClick(func() {
					a.navigateSlide(j)
					if s.draft == nil {
						s.railFocus.Focus()
					}
				})
				item.ContextMenu(func(m *ui.Menu) { a.slidePageMenu(m, d, j) })
				if j == i {
					item.Background(c.Theme().SurfacePressed)
				} else if item.Hovered() {
					item.Background(c.Theme().SurfaceHover)
				}
				if s.draft == nil && !a.busy {
					item.Drag(slideDrag{a.docRevision, j})
				}
				drag, over := ui.DragOver[slideDrag](item)
				drop, dropped := ui.Drop[slideDrag](item)
				before := j
				if over || dropped {
					if _, y, _ := item.PointerPosition(); y > 46.5 {
						before++
					}
				}
				if dropped && drop.revision == a.docRevision {
					move, target = &drop, before
					if drop.index < before {
						target--
					}
				}
				insertion := over && drag.revision == a.docRevision && before != drag.index && before != drag.index+1
				item.Children(func() {
					ui.Column(c).Width(110).Gap(3).Children(func() {
						ui.Box(c).Key("thumb-sheet").Width(110).Height(62).Clip().IgnoreInput(true).AccessHidden(true).Children(func() {
							r := s.projection.page(c, filepath.Dir(a.path), j, nativeSlideLook(d, page), page.Background.URL)
							slideCanvas(c, page, r, 110, 62, nil, true, nil)
						})
						title := page.Title
						if title == "" {
							title = locales.NoSlideTitle()
						}
						ui.Text(c, fmt.Sprintf("%d  %s", j+1, title)).FontSize(11).SingleLine().Ellipsis("…").FillWidth()
					})
					if insertion {
						line := ui.Box(c).Absolute().Left(2).Right(2).Height(2).ZIndex(1).Background(c.Theme().Accent).IgnoreInput(true).AccessHidden(true)
						if before == j {
							line.Top(0)
						} else {
							line.Bottom(0)
						}
					}
				})
			})
		}
		ui.Column(c).Grow(1).FillHeight().MinWidth(0).MinHeight(0).Children(func() {
			a.slideViewport(c, d, i, p)
			if s.notesOpen {
				a.slideNotes(c, p)
			}
		})
	})
	if move != nil {
		a.moveSlide(len(d.Pages), move.index, target)
	}
}

type slideToolStyle uint8

const (
	slideToolPlain slideToolStyle = iota
	slideToolMenu
	slideToolPrimary
	slideToolSelected
)

func slideTool(c *ui.Context, icon *ui.SVG, label string, style slideToolStyle) ui.Element {
	t := c.Theme()
	width := float32(34)
	if style == slideToolMenu {
		width = 42
	}
	b := ui.ButtonBase(c).Size(width, 32).Radius(6).Gap(2).
		Label(label).Tooltip(label).Cursor(ui.CursorPointer)
	ink := t.Text
	switch {
	case style == slideToolPrimary:
		bg := t.Accent
		if b.Hovered() {
			bg = t.AccentHover
		}
		if b.Pressed() {
			bg = t.AccentPressed
		}
		b.Background(bg)
		ink = t.AccentText
	case style == slideToolSelected:
		b.Background(t.Selection)
		ink = t.Accent
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case b.Hovered():
		b.Background(t.SurfaceHover)
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(18, 18).TextColor(ink).AccessHidden(true)
		if style == slideToolMenu {
			ui.Icon(c, iconChevronDown).Size(9, 9).TextColor(t.TextMuted).AccessHidden(true)
		}
	})
	return b
}

func (a *App) slideToolbar(c *ui.Context, d *slides.Deck, i int) {
	s := &a.slides
	w, _ := c.Size()
	notes := func() {
		style, tip := slideToolPlain, locales.ExpandSlideNotes()
		if s.notesOpen {
			style, tip = slideToolSelected, locales.CollapseSlideNotes()
		}
		slideTool(c, iconSlideNotes, locales.Notes(), style).Tooltip(tip).
			Role(ui.RoleToggleButton).Checked(s.notesOpen).KeepFocus().OnClick(a.toggleSlideNotes)
	}
	gap := float32(5)
	if w-a.panelW < 460 {
		gap = 2
	}
	ui.Row(c).Gap(gap).Padding(4, 9).AlignItems(ui.Center).Shrink(0).Children(func() {
		a.slidePager(c, i, len(d.Pages))
		if draft := s.draft; draft != nil {
			if draft.notes && w-a.panelW >= 330 {
				ui.Text(c, locales.EditSpeakerNotes()).FontSize(12).SingleLine()
			}
			ui.Spacer(c)
			if !draft.notes {
				notes()
				icon, label := iconSlidePreview, locales.PreviewFullSlide()
				if s.previewDraft {
					icon, label = iconSlideEdit, locales.ContinueEditing()
				}
				slideTool(c, icon, label, slideToolPlain).KeepFocus().OnClick(func() {
					if draft.editor.Composing() {
						return
					}
					s.previewDraft = !s.previewDraft
					if !s.previewDraft {
						draft.editor.Focus()
					}
					a.invalidate()
				})
			}
			slideTool(c, iconClose, locales.CancelEditing(), slideToolPlain).OnClick(func() {
				if !draft.editor.Composing() {
					s.draft = nil
					s.previewDraft = false
					a.invalidate()
				}
			})
			slideTool(c, iconSlideDone, locales.Done(), slideToolPrimary).Tooltip(locales.FinishEditing()).
				OnClick(func() { a.finishSlidesDraft(); a.invalidate() })
			return
		}
		ui.Spacer(c)
		slideTool(c, iconFilePlus, locales.AddSlide(), slideToolPlain).Disabled(a.busy).OnClick(a.addSlide)
		slideTool(c, iconSlidePages, locales.Page(), slideToolMenu).Tooltip(locales.SlideActions()).
			Menu(func(m *ui.Menu) { a.slidePageMenu(m, d, i) })
		slideTool(c, iconSlideLayout, locales.Layout(), slideToolMenu).Tooltip(locales.CurrentSlideLayout()).
			Menu(func(m *ui.Menu) { a.slideLayoutMenu(m, d, i) })
		slideTool(c, iconSlideProperties, locales.Properties(), slideToolMenu).Tooltip(locales.SlideProperties()).
			Menu(func(m *ui.Menu) { a.slideProperties(m, d, i) })
		notes()
		slideTool(c, iconSlidePlay, locales.Play(), slideToolPrimary).Tooltip(locales.FullScreenPlayback()).
			Disabled(a.busy).OnClick(a.playSlides)
	})
}

func (a *App) slidePager(c *ui.Context, i, total int) {
	slideTool(c, iconChevronLeft, locales.PreviousSlide(), slideToolPlain).Disabled(i == 0).KeepFocus().
		OnClick(func() { a.navigateSlide(i - 1) })
	ui.Text(c, fmt.Sprintf("%d / %d", i+1, total)).FontSize(12).SingleLine().Shrink(0)
	slideTool(c, iconChevron, locales.NextSlide(), slideToolPlain).Disabled(i+1 == total).KeepFocus().
		OnClick(func() { a.navigateSlide(i + 1) })
}

func (a *App) slidePageMenu(m *ui.Menu, d *slides.Deck, page int) {
	n := len(d.Pages)
	if m.Item(locales.EditSlideBody()).Disabled(a.busy).Chosen() {
		a.navigateToSlide(page, false)
		if a.slides.page == page {
			a.startSlideDraft(false, nil)
		}
	}
	if m.Item(locales.AddSlide()).Disabled(a.busy).Chosen() {
		a.insertSlideAfter(page, false)
	}
	if m.Item(locales.DuplicateSlide()).Disabled(a.busy).Chosen() {
		a.insertSlideAfter(page, true)
	}
	m.Separator()
	if m.Item(locales.MoveSlideUp()).Disabled(a.busy || page == 0).Chosen() {
		a.moveSlide(n, page, page-1)
	}
	if m.Item(locales.MoveSlideDown()).Disabled(a.busy || page+1 == n).Chosen() {
		a.moveSlide(n, page, page+1)
	}
	if m.Item(locales.DeleteSlide()).Disabled(a.busy || n == 1).Chosen() {
		a.arrangeSlides(slices.Delete(slideOrder(n), page, page+1), min(page, n-2))
	}
	m.Separator()
	m.Submenu(locales.Layout(), func(m *ui.Menu) { a.slideLayoutMenu(m, d, page) })
}

func (d *slideDraft) renderPreview(original slides.Page) (slides.Page, bool) {
	text := d.editor.Source()
	if d.previewReady && d.previewText == text {
		return d.preview, false
	}
	d.previewReady, d.previewText = true, text
	d.preview = original
	if text == d.body.Text {
		return d.preview, true
	}
	// The current page already has its effective theme and directives. Parse
	// just the draft body for its rendered Markdown and any background edits.
	restored, _ := d.body.Restore(text, d.editor.TrackedOffsets(), 0)
	if draft, err := slides.Parse("\n" + restored); err == nil && len(draft.Pages) == 1 {
		d.preview.Markdown = draft.Pages[0].Markdown
		d.preview.Background = draft.Pages[0].Background
		d.preview.Warning = draft.Pages[0].Warning
	} else {
		d.preview.Warning = locales.SlideBoundaryWarning
	}
	return d.preview, true
}

func (a *App) slideViewport(c *ui.Context, d *slides.Deck, i int, p slides.Page) {
	s := &a.slides
	draft := s.draft
	editing := draft != nil && !draft.notes
	if editing {
		var changed bool
		p, changed = draft.renderPreview(p)
		if changed {
			c.After(time.Millisecond)
		}
	}
	look := nativeSlideLook(d, p)
	winW, winH := c.Size()
	win := ui.Point{X: winW, Y: winH}
	if win != s.measuredWindow || s.measuredPage != i || s.measuredRevision != a.docRevision || s.notesOpen != s.measuredNotes {
		s.measuredWindow, s.measuredPage, s.measuredRevision, s.measuredNotes = win, i, a.docRevision, s.notesOpen
		c.After(time.Millisecond)
	}
	host := s.viewport.Bounds(c)
	ui.Box(c).Key("slides-viewport").Grow(1).MinWidth(0).MinHeight(0).
		Background(c.Theme().Surface).Clip().Bind(&s.viewport).Children(func() {
		if host.W == 0 || host.H == 0 {
			c.After(time.Millisecond)
			return
		}
		w, h := max(1, host.W-32), max(1, host.H-44)
		scale := max(.01, min(w/look.width, h/look.height))
		sw, sh := scale*look.width, scale*look.height
		x, y := (host.W-sw)/2, (h-sh)/2+10
		ui.Box(c).Absolute().Left(x-1).Top(y-1).Size(sw+2, sh+2).
			Border(1, c.Theme().Text.Alpha(.28)).IgnoreInput(true).AccessHidden(true)
		stage := ui.Box(c).Absolute().Left(x).Top(y).Size(sw, sh).
			Background(c.Theme().Background).Clip()
		stage.Children(func() {
			showEditor := editing && !s.previewDraft
			canvas := ui.Box(c).Key("slide-preview-layer").Absolute().Top(0).Left(0).Size(sw, sh).
				IgnoreInput(true).AccessHidden(showEditor)
			if showEditor {
				canvas.Opacity(0)
			}
			canvas.Children(func() {
				r := s.projection.previewPage(c, filepath.Dir(a.path), i, look, p.Background.URL)
				var hits *slideHits
				if !editing {
					s.hits.begin(i, p.Markdown)
					hits = &s.hits
				}
				slideCanvas(c, p, r, sw, sh, &s.body, false, hits)
			})
			if showEditor {
				ui.Column(c).Key("slide-edit-window").Fill().Padding(0, 8).Children(func() {
					draft.editor.View(c).Grow(1).MinHeight(0)
				})
			} else if !editing {
				overlay := ui.ButtonBase(c).Key("slide-edit-overlay").Absolute().Top(0).Left(0).Right(0).Bottom(0).
					Label(locales.EditCurrentSlideBody()).Tooltip(locales.DoubleClickSlide()).Disabled(a.busy)
				editBody := func() { a.startSlideDraft(false, nil) }
				overlay.OnShortcut(0, ui.KeyEnter, editBody).OnShortcut(0, ui.KeySpace, editBody)
				if overlay.DoubleClicked() {
					offset := -1
					if x, y, over := overlay.PointerPosition(); over {
						if at, ok := s.hits.at(c, x/scale, y/scale); ok {
							offset = p.SourceOffset(at)
						}
					}
					a.openSlideDraft(false, nil, offset)
				}
			}
		})
		warning := p.Warning
		if size := s.body.Bounds(c); size.H > look.height-2*look.pad+1 {
			warning = locales.SlideOverflow
		}
		if warning == nil {
			warning = d.Warning
		}
		if warning != nil {
			ui.Text(c, warning()).FontSize(11).TextColor(c.Theme().TextMuted).SingleLine().Ellipsis("…").
				Absolute().Bottom(8).Left(16).Right(16)
		}
	})
}

func (a *App) slideProperties(m *ui.Menu, d *slides.Deck, i int) {
	a.slidePageProperties(m, d, i)
	m.Separator()
	m.Submenu(locales.EntireDeck(), func(m *ui.Menu) { a.slideDeckProperties(m, d, i) })
}

func (a *App) slideDeckProperties(m *ui.Menu, d *slides.Deck, i int) {
	m.Submenu(locales.Theme(), func(m *ui.Menu) {
		for _, theme := range []string{"default", "gaia", "uncover"} {
			if m.Item(theme).Disabled(d.Theme == theme).Chosen() {
				a.setSlideDirective(i, "theme", theme)
			}
		}
	})
	m.Submenu(locales.SlideAspectRatio(), func(m *ui.Menu) {
		for _, size := range []string{"16:9", "4:3"} {
			if m.Item(size).Disabled(d.Size == size).Chosen() {
				a.setSlideDirective(i, "size", size)
			}
		}
	})
}

func (a *App) slidePageProperties(m *ui.Menu, d *slides.Deck, i int) {
	p := d.Pages[i]
	if p.Number > 0 {
		menuItem(m, locales.HideSlideNumber(), func() { a.setSlideDirective(i, "_paginate", "false") })
	} else {
		menuItem(m, locales.ShowSlideNumber(), func() { a.setSlideDirective(i, "_paginate", "true") })
	}
	m.Separator()
	for _, field := range []struct{ key, label string }{{"backgroundColor", locales.BackgroundColor()}, {"color", locales.TextColor()}, {"header", locales.Header()}, {"footer", locales.Footer()}} {
		menuItem(m, locales.ThisSlide()+field.label+"…", func() {
			property := &slideProperty{
				open: true, revision: a.docRevision, page: i,
				key: field.key, label: field.label, value: p.Style[field.key],
			}
			look := nativeSlideLook(d, p)
			switch field.key {
			case "backgroundColor":
				property.color = look.background
			case "color":
				property.color = look.text
			}
			a.slides.property = property
			a.invalidate()
		})
	}
}

func (a *App) slidesDialogs(c *ui.Context) {
	s := &a.slides
	if s.confirm != nil && !s.confirm.open {
		s.confirm = nil
	}
	if s.property != nil && !s.property.open {
		s.property = nil
	}
	if d := s.confirm; d != nil && d.open {
		ui.Modal(c, &d.open, func() {
			title, message, action := d.title, d.message, d.action
			if title == "" {
				title, message, action = locales.MarpInheritanceChange(), locales.MarpInheritanceDetail(), locales.Continue()
			}
			ui.Text(c, title).FontWeight(600)
			ui.Text(c, message)
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				ui.Button(c, locales.Cancel()).OnClick(func() { d.open = false })
				ui.PrimaryButton(c, action).OnClick(func() {
					d.open = false
					if d.revision == a.docRevision && !a.busy {
						if d.order != nil {
							a.applySlideOrder(d)
						} else {
							a.applySlideChange(d.source, d.page)
						}
					}
				})
			})
		}).Width(390)
	}
	if p := s.property; p != nil && p.open {
		a.slidePropertyDialog(c, p)
	}
}

func (p *slideProperty) updateColorValue() {
	p.value = fmt.Sprintf("#%02x%02x%02x", p.color.R, p.color.G, p.color.B)
	if p.color.A != 255 {
		p.value += fmt.Sprintf("%02x", p.color.A)
	}
	p.inputError = ""
}

func (a *App) slidePropertyDialog(c *ui.Context, p *slideProperty) {
	apply := func() {
		if p.revision != a.docRevision || a.busy {
			p.open = false
			return
		}
		value := p.value
		if p.isColor() {
			value = strings.TrimSpace(value)
			if _, ok := slideColor(value); value != "" && !ok {
				p.inputError = locales.InvalidCSSColor()
				a.invalidate()
				return
			}
		}
		p.open = false
		a.setSlideDirective(p.page, "_"+p.key, value)
	}
	ui.Modal(c, &p.open, func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.ThisSlide()+p.label).FontWeight(600)
			if p.picker {
				ui.Spacer(c)
				ui.Button(c, locales.EnterColorValue()).OnClick(func() { p.picker = false })
			}
		})
		if p.picker {
			_, height := c.Size()
			ui.Scroll(c).Height(min(330, max(120, height-118))).FillWidth().Children(func() {
				if ui.ColorPicker(c, &p.color).FillWidth().Changed() {
					p.updateColorValue()
				}
			})
		} else {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				input := ui.TextInput(c, &p.value).Label(p.label).Grow(1).MinWidth(0).
					AutoFocus().OnSubmit(apply)
				if p.isColor() {
					input.Placeholder(locales.ColorExamples()).OnChange(func() {
						p.inputError = ""
						if color, ok := slideColor(p.value); ok {
							p.color = color
						}
					})
					ui.ButtonBase(c).Gap(5).Padding(5, 8).Radius(5).Border(1, c.Theme().Border).
						Label(locales.ChooseColor()).OnClick(func() {
						p.picker = true
						p.updateColorValue()
					}).Children(func() {
						ui.Box(c).Size(15, 15).Radius(3).Border(1, c.Theme().Border).Background(p.color)
						ui.Text(c, locales.PickColor()).FontSize(12)
					})
				}
			})
		}
		if p.inputError != "" {
			ui.Text(c, p.inputError).FontSize(12).TextColor(c.Theme().Danger)
		}
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			ui.Button(c, locales.Cancel()).OnClick(func() { p.open = false })
			ui.PrimaryButton(c, locales.Apply()).OnClick(apply)
		})
	}).Width(350)
}

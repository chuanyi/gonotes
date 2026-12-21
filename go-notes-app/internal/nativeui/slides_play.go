package nativeui

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/slides"
	"go-notes-app/locales"
)

type slidePlayback struct {
	tools, jump, overview     bool
	number, errorText         string
	skipJumpKey               bool
	cursor, columns, revealed int
	list                      ui.ListState
}

func (a *App) playSlides() {
	if a.busy || !a.finishSlidesDraft() {
		return
	}
	if _, err := a.slidesDeck(); err != nil {
		a.notifyError(locales.PlaySlidesFailed(), err)
		return
	}
	a.slides.presenting = true
	a.slides.playback = slidePlayback{}
	if a.win != nil && !a.win.IsDestroyed() {
		a.win.SetFullScreen(true)
	}
	a.invalidate()
}

func (a *App) exitSlides() {
	a.slidesLeftFullScreen()
	if a.win != nil && !a.win.IsDestroyed() && a.win.IsFullScreen() {
		a.win.SetFullScreen(false)
	}
}

func (a *App) slidesLeftFullScreen() {
	if a.slides.presenting {
		a.slides.presenting = false
		a.slides.playback = slidePlayback{}
		a.invalidate()
	}
}

func (a *App) openSlideJump(fromShortcut bool) {
	p := &a.slides.playback
	p.jump, p.errorText, p.number = true, "", ""
	p.skipJumpKey = fromShortcut
	a.invalidate()
}

func (a *App) openSlideOverview() {
	p := &a.slides.playback
	p.overview, p.cursor, p.columns = true, a.slides.page, 0
	a.invalidate()
}

func (a *App) presentSlide(d *slides.Deck, index int) {
	p := &a.slides.playback
	p.jump, p.overview, p.tools = false, false, false
	a.selectSlide(d, index)
}

func (a *App) slidePresentation(c *ui.Context) {
	d, err := a.slidesDeck()
	if err != nil {
		a.exitSlides()
		return
	}
	s := &a.slides
	p := &s.playback
	if !p.jump && !p.overview {
		switch {
		case c.Shortcut(0, ui.KeyEscape):
			a.exitSlides()
			return
		case c.Shortcut(0, ui.KeyG):
			a.openSlideJump(true)
		case c.Shortcut(0, ui.KeyO):
			a.openSlideOverview()
		case c.Shortcut(0, ui.KeyHome):
			a.selectSlide(d, 0)
		case c.Shortcut(0, ui.KeyEnd):
			a.selectSlide(d, len(d.Pages)-1)
		case c.Shortcut(0, ui.KeyRight), c.Shortcut(0, ui.KeyDown), c.Shortcut(0, ui.KeyPageDown), c.Shortcut(0, ui.KeySpace):
			a.selectSlide(d, s.page+1)
		case c.Shortcut(0, ui.KeyLeft), c.Shortcut(0, ui.KeyUp), c.Shortcut(0, ui.KeyPageUp):
			a.selectSlide(d, s.page-1)
		}
	}
	if p.overview {
		a.slideOverview(c, d)
	}
	if !p.overview {
		i := min(s.page, len(d.Pages)-1)
		page := d.Pages[i]
		r := s.projection.previewPage(c, filepath.Dir(a.path), i, nativeSlideLook(d, page), page.Background.URL)
		w, h := c.Size()
		ui.Box(c).Fill().Background(ui.Hex("#101010")).Clip().Label(locales.NumberedSlide(i + 1)).Children(func() {
			slideCanvas(c, page, r, w, h, nil, false, nil)
			ui.ButtonBase(c).Absolute().Top(0).Bottom(0).Left(0).Right(0).KeepFocus().
				Label(locales.ShowPlaybackControls()).OnClick(func() { p.tools = true; a.invalidate() })
			edge := ui.Box(c).Key("slides-playback-edge").Absolute().Bottom(0).Left(0).Right(0).Height(8)
			if edge.Hovered() && !p.jump {
				p.tools = true
			}
			if p.tools {
				a.slidePlaybackTools(c, d)
			}
		})
	}
	if p.jump {
		a.slideJumpDialog(c, d)
	}
}

func (a *App) slidePlaybackTools(c *ui.Context, d *slides.Deck) {
	i := a.slides.page
	ui.Row(c).Absolute().Bottom(16).Left(16).Gap(6).Padding(6).
		Radius(8).Background(c.Theme().Background).Border(1, c.Theme().Border).Children(func() {
		ui.Button(c, locales.PreviousSlide()).Disabled(i == 0).OnClick(func() { a.selectSlide(d, i-1) })
		ui.Button(c, locales.NextSlide()).Disabled(i+1 == len(d.Pages)).OnClick(func() { a.selectSlide(d, i+1) })
		ui.Button(c, fmt.Sprintf("%d / %d", i+1, len(d.Pages))).Label(locales.GoToSlide()).Tooltip(locales.GoToSlideShortcut()).OnClick(func() { a.openSlideJump(false) })
		ui.Button(c, locales.SlideOverview()).Tooltip(locales.SlideOverviewShortcut()).OnClick(a.openSlideOverview)
		ui.Button(c, locales.HidePlaybackControls()).OnClick(func() { a.slides.playback.tools = false; a.invalidate() })
	})
}

func (a *App) slideJumpDialog(c *ui.Context, d *slides.Deck) {
	p := &a.slides.playback
	submit := func() {
		page, err := strconv.Atoi(strings.TrimSpace(p.number))
		if err != nil || page < 1 || page > len(d.Pages) {
			p.errorText = locales.SlideRange(len(d.Pages))
			a.invalidate()
			return
		}
		a.presentSlide(d, page-1)
	}
	ui.Modal(c, &p.jump, func() {
		ui.Text(c, locales.GoToSlide()).FontWeight(600)
		ui.TextInput(c, &p.number).Label(locales.SlideNumber()).Placeholder(fmt.Sprintf("1–%d", len(d.Pages))).
			AutoFocus().OnChange(func() {
			// Windows can deliver the shortcut's character after the input gains focus.
			if p.skipJumpKey {
				p.skipJumpKey = false
				p.number = strings.TrimPrefix(strings.TrimPrefix(p.number, "g"), "G")
			}
			p.errorText = ""
		}).OnSubmit(submit)
		if p.errorText != "" {
			ui.Text(c, p.errorText).FontSize(12).TextColor(c.Theme().Danger)
		}
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			ui.Button(c, locales.Cancel()).OnClick(func() { p.jump = false })
			ui.PrimaryButton(c, locales.GoTo()).OnClick(submit)
		})
	}).Width(300)
}

func (a *App) slideOverview(c *ui.Context, d *slides.Deck) {
	s := &a.slides
	p := &s.playback
	w, _ := c.Size()
	columns := max(1, int((w-20)/160))
	width := min(200, (w-20)/float32(columns)-10)
	switch {
	case c.Shortcut(0, ui.KeyEscape), c.Shortcut(0, ui.KeyO):
		p.overview = false
		p.tools = false
		return
	case c.Shortcut(0, ui.KeyG):
		// Enter a page number from the slide itself.
		p.overview = false
		a.openSlideJump(true)
		return
	case c.Shortcut(0, ui.KeyHome):
		p.cursor = 0
	case c.Shortcut(0, ui.KeyEnd):
		p.cursor = len(d.Pages) - 1
	case c.Shortcut(0, ui.KeyLeft):
		p.cursor--
	case c.Shortcut(0, ui.KeyRight):
		p.cursor++
	case c.Shortcut(0, ui.KeyUp):
		p.cursor -= columns
	case c.Shortcut(0, ui.KeyDown):
		p.cursor += columns
	case c.Shortcut(0, ui.KeyEnter):
		a.presentSlide(d, p.cursor)
		return
	}
	p.cursor = max(0, min(p.cursor, len(d.Pages)-1))
	if p.columns != columns || p.revealed != p.cursor {
		p.list.ScrollIntoView(p.cursor / columns)
		p.columns, p.revealed = columns, p.cursor
	}
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		ui.Row(c).Padding(8, 12).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.SlideOverview()).FontWeight(600)
			ui.Text(c, fmt.Sprintf("%d / %d", p.cursor+1, len(d.Pages))).FontSize(12).TextColor(c.Theme().TextMuted)
			ui.Spacer(c)
			ui.Button(c, locales.ReturnToPlayback()).OnClick(func() { p.overview = false; p.tools = false; a.invalidate() })
		})
		ui.List(c.Key("slides-overview-list"), &p.list, (len(d.Pages)+columns-1)/columns).Grow(1).MinHeight(0).
			Rows(func(row ui.ListRow) {
				ui.Row(c).Gap(10).Padding(5, 10).Children(func() {
					for i := row.Index * columns; i < min((row.Index+1)*columns, len(d.Pages)); i++ {
						a.slideOverviewTile(c, d, i, width)
					}
				})
			})
	})
}

func (a *App) slideOverviewTile(c *ui.Context, d *slides.Deck, index int, width float32) {
	page := d.Pages[index]
	s := &a.slides
	look := nativeSlideLook(d, page)
	w, h := width-12, (width-12)*9/16
	btn := ui.ButtonBase(c).Key(index).Width(width).Padding(6).Radius(6).
		Label(locales.PlaySlideNumber(index + 1)).KeepFocus().OnClick(func() { a.presentSlide(d, index) })
	if index == s.playback.cursor {
		btn.Background(c.Theme().Selection)
	} else if btn.Hovered() {
		btn.Background(c.Theme().SurfaceHover)
	}
	btn.Children(func() {
		ui.Column(c).Width(w).Gap(5).Children(func() {
			ui.Box(c).Size(w, h).Clip().IgnoreInput(true).AccessHidden(true).Children(func() {
				r := s.projection.page(c, filepath.Dir(a.path), index, look, page.Background.URL)
				slideCanvas(c, page, r, w, h, nil, true, nil)
			})
			ui.Text(c, fmt.Sprintf("%d  %s", index+1, page.Title)).FontSize(12).SingleLine().Ellipsis("…")
		})
	})
}

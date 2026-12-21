package nativeui

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/slides"
	"go-notes-app/locales"
)

var slideLayouts = []struct {
	layout slides.Layout
	label  func() string
}{
	{slides.LayoutBody, locales.SlideLayoutBody},
	{slides.LayoutCover, locales.SlideLayoutCover},
	{slides.LayoutImageLeft, locales.SlideLayoutLeftImage},
	{slides.LayoutImageRight, locales.SlideLayoutRightImage},
	{slides.LayoutImageBackground, locales.SlideLayoutBackground},
}

func (a *App) slideLayoutMenu(m *ui.Menu, d *slides.Deck, page int) {
	current := d.Pages[page].Layout(d.Theme)
	for _, choice := range slideLayouts {
		if m.Item(choice.label()).Radio(current == choice.layout).Disabled(a.busy).Chosen() {
			a.setSlideLayout(page, choice.layout, false)
		}
	}
	m.Separator()
	layout, label := current, locales.ChangeImage()
	if !layout.UsesImage() {
		layout, label = slides.LayoutImageBackground, locales.ChooseBackgroundImageMenu()
	}
	if m.Item(label).Disabled(a.busy).Chosen() {
		a.setSlideLayout(page, layout, true)
	}
}

func (a *App) setSlideLayout(page int, layout slides.Layout, choose bool) {
	if a.busy || !a.finishSlidesDraft() {
		return
	}
	d, err := a.slidesDeck()
	if err != nil || page < 0 || page >= len(d.Pages) {
		return
	}

	if layout.UsesImage() && (choose || d.Pages[page].Background.URL == "") {
		a.chooseSlideLayoutImage(page, layout)
		return
	}
	if layout == slides.LayoutCover && d.Theme != "gaia" {
		source, err := d.SetDirective(page, "theme", "gaia")
		if err == nil {
			d, err = slides.Parse(source)
		}
		if err == nil {
			source, err = d.SetLayout(page, layout, "")
		}
		if err != nil {
			a.notice(err.Error())
			return
		}
		a.slides.confirm = &slideChange{
			open: true, revision: a.docRevision, source: source, page: page,
			title: locales.UseGaiaCover(), message: locales.UseGaiaCoverDetail(),
			action: locales.ApplyGaiaTheme(),
		}
		a.invalidate()
		return
	}
	a.applySlideLayout(page, layout, "")
}

func (a *App) applySlideLayout(page int, layout slides.Layout, reference string) {
	d, err := a.slidesDeck()
	if err != nil || page >= len(d.Pages) {
		return
	}
	source, err := d.SetLayout(page, layout, reference)
	if err != nil {
		a.notice(err.Error())
		return
	}
	a.applySlideChange(source, page)
}

func (a *App) chooseSlideLayoutImage(page int, layout slides.Layout) {
	path, id, revision, window := a.path, a.docID, a.docRevision, a.win
	a.startBusy()
	go func() {
		selected, err := openDialog(mygo.OpenDialogOptions{
			Parent: window, Title: locales.ChooseSlideBackground(), DefaultPath: filepath.Dir(path),
			Filters: []mygo.FileFilter{{Name: locales.Images(), Extensions: []string{"png", "jpg", "jpeg", "gif", "webp", "bmp", "svg"}}},
		})
		var ref string
		if err == nil && len(selected) > 0 {
			info, statErr := os.Stat(selected[0])
			switch {
			case statErr != nil:
				err = statErr
			case !info.Mode().IsRegular():
				err = errors.New(locales.ChooseImageFile())
			default:
				ref = slideImageReference(filepath.Dir(path), selected[0])
			}
		}
		a.finish(func() {
			if path != a.path || id != a.docID || revision != a.docRevision {
				return
			}
			if err != nil {
				a.notice(locales.BackgroundChooseFailed(err.Error()))
				return
			}
			if ref != "" {
				a.applySlideLayout(page, layout, ref)
			}
		})
	}()
}

func slideImageReference(dir, path string) string {
	if relative, err := filepath.Rel(dir, path); err == nil {
		return (&url.URL{Path: filepath.ToSlash(relative)}).EscapedPath()
	}
	absolute := filepath.ToSlash(path)
	ref := url.URL{Scheme: "file", Path: absolute}
	if strings.HasPrefix(absolute, "//") {
		host, tail, _ := strings.Cut(strings.TrimPrefix(absolute, "//"), "/")
		ref.Host, ref.Path = host, "/"+tail
	} else if !strings.HasPrefix(absolute, "/") {
		ref.Path = "/" + absolute
	}
	return ref.String()
}

package nativeui

import (
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"golang.org/x/image/colornames"

	"go-notes-app/internal/mdoc"
	"go-notes-app/internal/slides"
	"go-notes-app/locales"
)

type slideLook struct {
	width, height, pad, font float32
	background, text, accent ui.Color
	center, lead             bool
}

func nativeSlideLook(d *slides.Deck, p slides.Page) slideLook {
	l := slideLook{1280, 720, 72, 35, ui.Hex("#ffffff"), ui.Hex("#24292f"), ui.Hex("#0969da"), true, false}
	if d.Size == "4:3" {
		l.width = 960
	}
	classes := strings.Fields(p.Style["class"])
	has := func(class string) bool {
		for _, c := range classes {
			if c == class {
				return true
			}
		}
		return false
	}
	switch d.Theme {
	case "gaia":
		l.background, l.text, l.accent = ui.Hex("#fff8e1"), ui.Hex("#455a64"), ui.Hex("#009688")
		l.lead = has("lead")
		l.center = l.lead
		if has("gaia") {
			l.background, l.text = ui.Hex("#009688"), ui.Hex("#fff8e1")
		}
	case "uncover":
		l.background, l.text, l.accent = ui.Hex("#f4f4f4"), ui.Hex("#202735"), ui.Hex("#51719c")
	}
	if has("invert") {
		l.background, l.text = l.text, l.background
	}
	if color, ok := slideColor(p.Style["backgroundColor"]); ok {
		l.background = color
	}
	if color, ok := slideColor(p.Style["color"]); ok {
		l.text = color
	}
	return l
}

func slideColor(raw string) (ui.Color, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "transparent" {
		return ui.Transparent, true
	}
	if c, ok := colornames.Map[s]; ok {
		return ui.RGB(c.R, c.G, c.B), true
	}
	if !strings.HasPrefix(s, "#") {
		return ui.Color{}, false
	}
	switch len(s) {
	case 4, 5, 7, 9:
		for _, r := range s[1:] {
			if !strings.ContainsRune("0123456789abcdef", r) {
				return ui.Color{}, false
			}
		}
		return ui.Hex(s), true
	}
	return ui.Color{}, false
}

type slideImage struct {
	mu      sync.Mutex
	started bool
	src     ui.ImageSource
	err     error
}

func (i *slideImage) get(c *ui.Context, load func(string) (ui.ImageSource, error), url string) (ui.ImageSource, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.started {
		i.started = true
		services := c.Services()
		go func() {
			src, err := load(url)
			i.mu.Lock()
			i.src, i.err = src, err
			i.mu.Unlock()
			services.Invalidate()
		}()
	}
	return i.src, i.err
}

func slideImageLoader(dir string, maxWidth float32) func(string) (ui.ImageSource, error) {
	svg := markdown.FileImages(dir)
	// Each loader runs off the UI thread. Limit simultaneous full-resolution
	// decodes while several newly visible pages request images.
	decode := make(chan struct{}, 1)
	return func(path string) (ui.ImageSource, error) {
		if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
			return nil, fs.ErrNotExist
		}
		if strings.HasPrefix(path, "file://") {
			file, err := url.Parse(path)
			if err != nil {
				return nil, err
			}
			local := file.Path
			if file.Host != "" && file.Host != "localhost" {
				local = "//" + file.Host + file.Path
			} else if strings.HasPrefix(local, "/") && filepath.VolumeName(local[1:]) != "" {
				local = local[1:]
			}
			path = (&url.URL{Path: local}).EscapedPath()
		}
		decode <- struct{}{}
		defer func() { <-decode }()
		if strings.EqualFold(filepath.Ext(path), ".svg") {
			local, err := url.PathUnescape(path)
			if err != nil {
				return nil, err
			}
			return svg(local)
		}
		if image := mdoc.LoadImage(path, dir, mdoc.ImageLayout{MaxWidth: maxWidth}, nil); image != nil {
			return image.Bitmap, nil
		}
		return nil, fs.ErrNotExist
	}
}

type slideRenderer struct {
	pages               map[int]*slideRenderPage
	active              *slideRenderPage
	dir                 string
	load, loadThumbnail func(string) (ui.ImageSource, error)
	clock               uint64
}

type slideRenderPage struct {
	options, chrome, editOptions *markdown.Options
	look                         slideLook
	backgroundURL                string
	image                        *slideImage
	thumbnail                    slideImage
	loadThumbnail                func(string) (ui.ImageSource, error)
	used                         uint64
	loadedAssets                 atomic.Uint64
	measuredAssets               uint64
}

func (r *slideRenderer) previewPage(c *ui.Context, dir string, index int, look slideLook, bg string) *slideRenderPage {
	p := r.page(c, dir, index, look, bg)
	if r.active != p {
		if r.active != nil {
			r.active.image = nil
		}
		p.image = &slideImage{}
		r.active = p
	}
	return p
}

func (r *slideRenderer) page(c *ui.Context, dir string, index int, look slideLook, bg string) *slideRenderPage {
	if r.pages == nil || r.dir != dir {
		r.pages = make(map[int]*slideRenderPage)
		r.dir = dir
		r.load = slideImageLoader(dir, 0)
		r.loadThumbnail = slideImageLoader(dir, 180)
	}
	r.clock++
	if p := r.pages[index]; p != nil && p.look == look && p.backgroundURL == bg {
		p.used = r.clock
		return p
	}
	if len(r.pages) >= 18 {
		old := index
		least := r.clock
		for key, p := range r.pages {
			if p.used < least {
				old, least = key, p.used
			}
		}
		delete(r.pages, old)
	}
	t := *c.Theme()
	t.Dark = int(look.background.R)+int(look.background.G)+int(look.background.B) < 325
	t.FontSize, t.Text, t.Accent = look.font, look.text, look.accent
	t.TextMuted, t.Border = look.text.Alpha(.8), look.text.Alpha(.25)
	th := markdown.DefaultTheme(&t)
	th.BlockSpacing, th.LineHeight = .55, 1.32
	for i := range th.Headings {
		th.Headings[i].Top, th.Headings[i].Bottom = .25, .35
	}
	p := &slideRenderPage{
		options: &markdown.Options{Theme: th, WrapCode: true, OnLink: func(string) {}, HTML: func(*ui.Context, string) {}},
		look:    look, backgroundURL: bg, used: r.clock, loadThumbnail: r.loadThumbnail,
	}
	load := r.load
	p.options.LoadImage = func(url string) (ui.ImageSource, error) {
		image, err := load(url)
		p.loadedAssets.Add(1)
		return image, err
	}
	r.pages[index] = p
	return p
}

// slideCanvas always lays out the same logical page. Only its placement
// and transform depend on the target, including when used in the page rail.
func slideCanvas(c *ui.Context, p slides.Page, r *slideRenderPage, w, h float32, body *ui.Handle, thumbnail bool, hits *slideHits) {
	l := r.look
	if loaded := r.loadedAssets.Load(); body != nil && loaded != r.measuredAssets {
		r.measuredAssets = loaded
		c.After(time.Millisecond)
	}
	scale := max(.01, min(w/l.width, h/l.height))
	sw, sh := l.width*scale, l.height*scale
	sheet := ui.Box(c).Key("slide-sheet").Absolute().Left((w-sw)/2).Top((h-sh)/2).
		Size(l.width, l.height).TransformOrigin(0, 0).Transform(ui.Scaling(scale, scale)).
		Background(l.background).Clip()
	if hits != nil {
		sheet.Bind(&hits.sheet)
	}
	sheet.Children(func() {
		x, width := float32(0), l.width
		if bg := p.Background; bg.URL != "" {
			bw, bx := l.width, float32(0)
			if bg.Side != "" {
				bw = l.width * bg.Percent / 100
				width -= bw
				if bg.Side == "left" {
					x = bw
				} else {
					bx = width
				}
			}
			asset, load := r.image, r.options.LoadImage
			if thumbnail {
				asset, load = &r.thumbnail, r.loadThumbnail
			}
			image, err := asset.get(c, load, bg.URL)
			if image != nil {
				fit := ui.Cover
				if bg.Fit == "contain" || bg.Fit == "auto" {
					fit = ui.Contain
				}
				ui.Image(c, image).Absolute().Left(bx).Top(0).Size(bw, l.height).Fit(fit)
			} else if err != nil && body != nil {
				ui.Text(c, locales.BackgroundImageUnreadable()).Absolute().Left(bx + 12).Top(12).FontSize(18).TextColor(l.text)
			}
		}
		margins := l.pad
		if width < 650 {
			margins = 36
		}
		contentWidth := max(60, width-2*margins)
		region := ui.Column(c).Absolute().Top(l.pad).Left(x + margins).Width(contentWidth).
			Height(l.height - 2*l.pad).Clip()
		if l.center {
			region.Justify(ui.Center)
		}
		region.Children(func() {
			stack := ui.Column(c).FillWidth().Shrink(0)
			if l.lead {
				stack.TextAlign(ui.Center)
			}
			if body != nil {
				stack.Bind(body)
			}
			options := r.options
			if hits != nil {
				if r.editOptions == nil {
					r.editOptions = &markdown.Options{
						Theme: options.Theme, LoadImage: options.LoadImage, WrapCode: options.WrapCode,
						OnLink: options.OnLink, HTML: options.HTML, Block: hits.mark,
					}
				}
				options = r.editOptions
			}
			stack.Children(func() { markdown.View(c, p.Markdown, options).FillWidth().Shrink(0) })
		})
		// Page chrome occupies the margins, independently of the body.
		if p.Style["header"] != "" {
			ui.Box(c).Absolute().Top(20).Left(x + margins).Width(contentWidth).Height(40).Clip().
				Children(func() { markdown.View(c, p.Style["header"], slideChromeOptions(r)).FillWidth() })
		}
		if p.Style["footer"] != "" {
			ui.Box(c).Absolute().Bottom(15).Left(x + margins).Width(max(40, contentWidth-80)).Height(45).Clip().
				Children(func() { markdown.View(c, p.Style["footer"], slideChromeOptions(r)).FillWidth() })
		}
		if p.Number > 0 {
			ui.Text(c, fmt.Sprint(p.Number)).Absolute().Right(l.width - x - width + margins).
				Bottom(22).FontSize(22).TextColor(l.text.Alpha(.75))
		}
	})
}

func slideChromeOptions(r *slideRenderPage) *markdown.Options {
	if r.chrome == nil {
		t := *r.options.Theme
		t.FontSize = 22
		r.chrome = &markdown.Options{Theme: &t, LoadImage: r.options.LoadImage, HTML: r.options.HTML, OnLink: r.options.OnLink}
	}
	return r.chrome
}

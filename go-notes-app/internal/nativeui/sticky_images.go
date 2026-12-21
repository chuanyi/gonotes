package nativeui

import (
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"

	"go-notes-app/internal/mdoc"
	"go-notes-app/internal/sticky"
	"go-notes-app/locales"
)

const stickyImageSize = 480

// Bound the number of full-size decodes when several cards enter the list.
var stickyImageDecode = make(chan struct{}, 1)

type stickyPreviewImage struct {
	started bool
	image   atomic.Pointer[mdoc.DocumentImage]
}

func (a *App) stickyMarkdownBlock(c *ui.Context, doc *parser.Document, index int) bool {
	block := doc.Block(index)
	switch block.Kind {
	case parser.HTMLBlock:
		if src, alt, _, _, _, ok := mdoc.HTMLOnlyImage(doc.Source()[block.Start:block.End]); ok {
			stickyImage(c, a.docDir(), src, alt)
			return true
		}
	case parser.Paragraph:
		if block.Parent == 0 && sticky.TagParagraph(doc.Source()[block.Start:block.End]) {
			return true
		}
		inlines := doc.Inlines(index)
		shown, imagesOnly := false, true
		for i, inline := range inlines {
			if inline.Kind == parser.Image && inline.Dest != "" {
				stickyImage(c.Key(i), a.docDir(), inline.Dest, parser.PlainText(inlines[i+1:inline.Next]))
				shown = true
			}
		}
		if !shown {
			return false
		}
		// Keep the Markdown paragraph for mixed text. MyGo's inline renderer
		// supplies the alt text there while the card shows the image above it.
		for i := 0; i < len(inlines); i = inlines[i].Next {
			inline := inlines[i]
			switch inline.Kind {
			case parser.Image, parser.SoftBreak, parser.LineBreak:
			case parser.Text:
				imagesOnly = imagesOnly && strings.TrimSpace(inline.Text) == ""
			default:
				imagesOnly = false
			}
		}
		return imagesOnly
	}
	return false
}

func stickyImage(c *ui.Context, dir, src, alt string) {
	key := struct{ dir, src string }{dir, src}
	box := ui.Box(c.Key(key)).MaxWidthPercent(100).Shrink(0)
	state := ui.Local(box, "sticky-image", func() stickyPreviewImage { return stickyPreviewImage{} })
	if !state.started {
		state.started = true
		go state.load(dir, src, c.Services().Invalidate)
	}
	box.Children(func() {
		if img := state.image.Load(); img != nil {
			w, h := img.Size()
			scale := min(1, float32(stickyImageSize)/float32(max(w, h)))
			ui.Image(c, img.Bitmap).Width(float32(w) * scale).AspectRatio(float32(w) / float32(h)).
				MaxWidthPercent(100).Radius(4).Label(alt)
			return
		}
		if alt == "" {
			alt = locales.Picture()
		}
		ui.Text(c, alt).TextColor(c.Theme().TextMuted)
	})
}

func (s *stickyPreviewImage) load(dir, src string, invalidate func()) {
	stickyImageDecode <- struct{}{}
	image := mdoc.LoadImage(src, dir, mdoc.ImageLayout{MaxWidth: stickyImageSize}, func() {
		s.load(dir, src, invalidate)
	})
	<-stickyImageDecode
	if image != nil {
		s.image.Store(image)
		invalidate()
	}
}

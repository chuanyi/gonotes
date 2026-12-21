package nativeui

import (
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"go-notes-app/internal/mdedit"
	"go-notes-app/internal/sticky"
	"go-notes-app/locales"
)

const stickyBatch = 30

type stickyDraft struct {
	id, tag string
	editor  *mdedit.Editor
	target  *string
	problem string
}

type stickyFeed struct {
	list  ui.ListState
	limit int
}

type stickyCard struct {
	note           sticky.Note
	preview, match string
	more           bool
}

type stickyViewState struct {
	source, previousSource bool
	pendingToggle          bool
	linkPath, linkAnchor   string
	cached                 bool
	revision               uint64
	collection             sticky.Collection
	problem                error
	tree                   []*sticky.Tag
	ordered                []sticky.Note
	filterValid            bool
	filterQuery, filterTag string
	cards                  []stickyCard
	query, tag             string
	folded                 map[string]bool
	browse, search         stickyFeed
	draft                  *stickyDraft
	expanded               map[string]bool
	markdownTheme          markdown.Theme
	addFocus               ui.Handle
	tagRows                []stickyTagRow
	tagList                ui.ListState
}

func (a *App) stickyCollection() (sticky.Collection, error) {
	v := &a.sticky
	if !v.cached || v.revision != a.docRevision {
		v.cached, v.revision = true, a.docRevision
		v.collection, v.problem = sticky.Parse(a.source)
		v.tree = v.collection.TagTree()
		v.tagRows = nil
		v.ordered = slices.Clone(v.collection.Notes)
		slices.SortStableFunc(v.ordered, func(n, m sticky.Note) int {
			if order := strings.Compare(m.Created, n.Created); order != 0 {
				return order
			}
			return m.Start - n.Start
		})
		v.filterValid = false
	}
	return v.collection, v.problem
}

func (a *App) stickyVisible() bool { return sticky.IsPath(a.path) && !a.sticky.source }

func (a *App) loadSticky() {
	a.sticky.previousSource = a.ed.SourceMode()
	a.ed.SetSourceMode(true)
	_, err := a.stickyCollection()
	a.sticky.source = err != nil
	if err != nil {
		a.formatNotice(locales.StickyOpenedInSource(), err)
	}
}

func (a *App) showStickySource() {
	a.sticky.source, a.sticky.pendingToggle = true, false
	a.ed.SetSourceMode(true)
	a.ed.Focus()
	a.invalidate()
}

func (a *App) toggleStickySource() {
	v := &a.sticky
	if a.ed.Composing() || v.draft != nil && v.draft.editor.Composing() {
		v.pendingToggle = true
		return
	}
	v.pendingToggle = false
	if !v.source {
		if a.finishStickyDraft() {
			a.showStickySource()
		}
		return
	}
	if _, err := a.stickyCollection(); err != nil {
		a.formatNotice(locales.StickyCannotReturn(), err)
		a.invalidate()
		return
	}
	v.source = false
	a.invalidate()
}

func (a *App) newStickyIn(dir string, rename bool) {
	if a.busy || !a.finishDocumentDraft() {
		return
	}
	if dir == "" && a.path != "" {
		dir = filepath.Dir(a.path)
	}
	if dir != "" {
		a.createNoteIn(dir, locales.NewStickyCollection(), sticky.Suffix, locales.StickyTemplate(), rename)
		return
	}
	a.startBusy()
	go func() {
		path, err := a.chooseSavePath(locales.NewStickyCollection() + sticky.Suffix)
		if err != nil {
			a.finish(func() { a.notifyError(locales.ChooseNewFileFailed(), err) })
			return
		}
		a.finish(nil)
		if path == "" {
			return
		}
		if !sticky.IsPath(path) {
			path = strings.TrimSuffix(path, markdownExtension(path)) + sticky.Suffix
		}
		a.onMain(func() { a.createNoteAt(path, locales.StickyTemplate(), false) })
	}()
}

func (a *App) newStickyDraft(body, id string, target *string) *stickyDraft {
	d := &stickyDraft{id: id, target: target}
	d.editor = mdedit.New(body, mdedit.Options{
		Label: locales.StickyBody(), FontSize: float32(a.fontSize), LineHeight: float32(a.lineHeight),
		OnNotice: func(message string) {
			if target != nil {
				if d.problem == "" {
					d.problem = message
				}
			} else if d.problem == "" {
				a.notice(message)
			}
		},
		PadX: 12, MaxWidth: 1040, BaseDir: d.directory(),
		SaveImage: func(data []byte, ext string) (string, error) {
			d.problem = ""
			dir := d.directory()
			if dir == "" {
				d.problem = locales.ChooseDefaultSticky()
				return "", errors.New(d.problem)
			}
			ref, err := saveImageIn(dir, data, ext)
			if err != nil {
				d.problem = locales.StickyImageSaveFailed(err.Error())
			}
			return ref, err
		},
		OnLink: func(href string) {
			href = strings.TrimSpace(href)
			if anchor, ok := strings.CutPrefix(href, "#"); ok {
				for _, h := range d.editor.Headings() {
					if headingSlug(h.Text) == strings.ToLower(anchor) {
						d.editor.ScrollToOffset(h.Offset)
						break
					}
				}
				return
			}
			a.openLinkInDir(href, d.directory())
		},
	})
	d.editor.Focus()
	return d
}

func (d *stickyDraft) directory() string {
	if path := *d.target; sticky.IsPath(path) && filepath.IsAbs(path) {
		return filepath.Dir(path)
	}
	return ""
}

func (a *App) stickyEditorView(c *ui.Context, d *stickyDraft) {
	opts := d.editor.Options()
	opts.FontSize, opts.LineHeight = float32(a.fontSize), float32(a.lineHeight)
	opts.BaseDir, opts.Invalidate = d.directory(), c.Services().Invalidate
	d.editor.SetOptions(opts)
	d.editor.View(c)
}

func (a *App) finishStickyDraft() bool {
	v := &a.sticky
	d := v.draft
	if d == nil {
		return true
	}
	if d.editor.Composing() {
		return false
	}
	body := d.editor.Source()
	v.draft = nil
	if strings.TrimSpace(body) == "" {
		return true
	}
	if d.id == "" {
		body = sticky.BodyInTag(body, d.tag)
		m := sticky.NewMetadata(time.Now(), "")
		if _, err := a.appendSticky(a.path, m, body, false); err != nil {
			v.draft = d
			a.notice(err.Error())
			return false
		}
		v.feed().list.ScrollTo(0, ui.Start)
		return true
	}
	c, err := a.stickyCollection()
	if err == nil {
		if note, ok := c.Find(d.id); ok && note.Body != body {
			a.ed.Replace(note.Start, note.End, sticky.Encode(note.Metadata, body))
			a.docChanged()
		}
	}
	return true
}

func (a *App) deleteStickyCard(id string) {
	if a.busy || !a.stickyVisible() || !a.finishStickyDraft() {
		return
	}
	collection, err := a.stickyCollection()
	if err != nil {
		a.notice(locales.StickyFormatIssue(err.Error()))
		return
	}
	note, ok := collection.Find(id)
	if !ok {
		return
	}
	a.ed.Replace(note.Start, note.End, "")
	a.docChanged()
	delete(a.sticky.expanded, id)
	a.sticky.addFocus.Focus()
	docID, revision := a.docID, a.docRevision
	a.enqueueToast(ui.Toast{
		ID: "sticky-delete", Title: locales.StickyDeleted(), Action: locales.Undo(),
		OnAction: func() {
			if a.docID == docID && a.docRevision == revision && !a.busy && a.sticky.draft == nil {
				a.ed.Undo()
				return
			}
			a.notice(locales.StickyUndoChanged())
		},
	})
	a.invalidate()
}

func (a *App) revealSticky(offset, end int) bool {
	if !a.stickyVisible() {
		return false
	}
	c, err := a.stickyCollection()
	if err != nil {
		return false
	}
	note, ok := c.At(offset)
	if !ok {
		return false
	}
	start := note.BodyOffset(a.source, offset)
	stop := note.BodyOffset(a.source, end)
	if !a.finishStickyDraft() {
		return true
	}
	c, err = a.stickyCollection()
	if err != nil {
		return false
	}
	note, ok = c.Find(note.ID)
	if !ok {
		return false
	}
	v := &a.sticky
	v.draft = a.newStickyDraft(note.Body, note.ID, &a.path)
	v.draft.editor.Select(start, stop)
	cards := v.visibleCards()
	if !slices.ContainsFunc(cards, func(card stickyCard) bool { return card.note.ID == note.ID }) {
		v.query, v.tag = "", ""
		v.browse = stickyFeed{}
		cards = v.visibleCards()
	}
	feed := v.feed()
	for i, card := range cards {
		if card.note.ID == note.ID {
			feed.limit = max(feed.limit, (i/stickyBatch+1)*stickyBatch)
			feed.list.ScrollTo(i, ui.Center)
			break
		}
	}
	a.invalidate()
	return true
}

func (v *stickyViewState) feed() *stickyFeed {
	if strings.TrimSpace(v.query) != "" {
		return &v.search
	}
	return &v.browse
}

func (v *stickyViewState) visibleCards() []stickyCard {
	q := strings.TrimSpace(v.query)
	if v.filterValid && v.filterQuery == q && v.filterTag == v.tag {
		return v.cards
	}
	v.filterValid = true
	v.filterQuery, v.filterTag = q, v.tag
	v.cards = nil
	var match *regexp.Regexp
	if q != "" {
		match, _ = regexp.Compile("(?i)" + regexp.QuoteMeta(q))
	}
	for _, note := range v.ordered {
		if !note.HasTag(v.tag) {
			continue
		}
		at := []int(nil)
		if match != nil {
			at = match.FindStringIndex(note.Body)
			if at == nil {
				continue
			}
		} else if q != "" {
			i := strings.Index(note.Body, q)
			if i < 0 {
				continue
			}
			at = []int{i, i + len(q)}
		}
		preview := stickyPreview(note.Body)
		card := stickyCard{note: note, preview: preview, more: len(preview) != len(note.Body)}
		if len(at) != 0 && at[1] > len(preview) {
			card.match = stickyHitPreview(note.Body, at[0], at[1])
		}
		v.cards = append(v.cards, card)
	}
	return v.cards
}

func stickyHitPreview(body string, start, end int) string {
	left := start
	for range 24 {
		if left == 0 || body[left-1] == '\n' {
			break
		}
		_, size := utf8.DecodeLastRuneInString(body[:left])
		left -= size
	}
	right := left
	for range 100 {
		if right == len(body) || (right >= min(start+1, end) && body[right] == '\n') {
			break
		}
		_, size := utf8.DecodeRuneInString(body[right:])
		right += size
	}
	snippet := strings.TrimSpace(body[left:right])
	if left > 0 && body[left-1] != '\n' {
		snippet = "…" + snippet
	}
	if right < len(body) && body[right] != '\n' {
		snippet += "…"
	}
	return snippet
}

const stickyPreviewLines = 10

func stickyPreview(body string) string {
	lines, offset, end := 0, 0, 0
	for line := range strings.SplitSeq(body, "\n") {
		if strings.TrimSpace(line) != "" {
			if lines == stickyPreviewLines {
				return body[:end]
			}
			lines++
			end = offset + len(line)
		}
		offset += len(line) + 1
	}
	return body
}

func (a *App) stickyDraftContent(c *ui.Context, d *stickyDraft) {
	t := c.Theme()
	box := ui.Column(c).FillWidth().Shrink(0).Gap(6)
	box.OnShortcut(ui.Cmd, ui.KeyEnter, func() { a.finishStickyDraft() }).
		OnShortcut(0, ui.KeyEscape, func() {
			if !d.editor.Composing() {
				a.sticky.draft = nil
			}
		}).Children(func() {
		ui.Box(c).Height(176).Shrink(0).FillWidth().Radius(6).Clip().Border(1, t.Border).Children(func() {
			a.stickyEditorView(c, d)
		})
		if d.problem != "" {
			ui.Text(c, d.problem).FillWidth().TextColor(t.Danger)
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.SaveCaptureShortcut()).FontSize(11).TextColor(t.TextMuted).Grow(1)
			ui.Button(c, locales.Cancel()).OnClick(func() {
				if !d.editor.Composing() {
					a.sticky.draft = nil
				}
			})
			ui.PrimaryButton(c, locales.SaveSticky()).OnClick(func() { a.finishStickyDraft() })
		})
	})
}

func (a *App) filterStickyTag(path string) {
	if !a.finishStickyDraft() {
		return
	}
	v := &a.sticky
	v.tag = path
	v.browse, v.search = stickyFeed{}, stickyFeed{}
}

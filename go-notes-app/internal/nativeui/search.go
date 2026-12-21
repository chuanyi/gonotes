package nativeui

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/kanban"
	"go-notes-app/internal/mdedit"
	"go-notes-app/internal/mindmap"
	"go-notes-app/internal/slides"
	"go-notes-app/internal/sticky"
	"go-notes-app/internal/whiteboard"
	"go-notes-app/locales"
)

func (a *App) searchView(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(10).Gap(8).Children(func() {
		ui.TextInput(c, &a.query).Placeholder(locales.FindInDocument()).Label(locales.Find())
		ui.Row(c).FillWidth().Gap(6).Children(func() {
			ui.Checkbox(c, &a.searchOptions.matchCase, locales.MatchCase())
			ui.Checkbox(c, &a.searchOptions.wholeWord, locales.WholeWord())
			ui.Checkbox(c, &a.searchOptions.regex, locales.Regex())
		})
		a.refreshSearch()
		canViewSource := a.stickyVisible() || a.whiteboardVisible() || a.mindVisible() || a.slidesVisible() ||
			kanban.IsPath(a.path) && !a.kanban.source ||
			!hasVisualEditor(a.path) && a.canToggleSourceMode() && !a.ed.SourceMode()
		if canViewSource && a.searchRow >= 0 && a.searchRow < len(a.searchHits) {
			ui.Button(c, locales.ViewInSource()).OnClick(func() { a.selectSearchSource(a.searchRow) })
		}
		if a.query == "" {
			ui.Text(c, locales.SearchInstructions()).FontSize(11.5).TextColor(t.TextMuted).Wrap()
			return
		}
		if a.searchError != nil {
			ui.Text(c, locales.InvalidRegex()).Tooltip(a.searchError.Error()).FontSize(11.5).TextColor(t.TextMuted)
			return
		}
		if a.matches == 0 {
			ui.Text(c, locales.NoMatches()).FontSize(11.5).TextColor(t.TextMuted)
			return
		}
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			ui.TextInput(c, &a.replaceWith).Placeholder(locales.ReplaceWith()).Label(locales.ReplaceWith()).Grow(1).MinWidth(0)
			if ui.Button(c, locales.Replace()).Clicked() {
				a.replaceHit()
			}
			if ui.Button(c, locales.All()).Tooltip(locales.ReplaceAll()).Clicked() {
				a.replaceAllHits()
			}
		})
		ui.Text(c, locales.SearchMatches(a.matches)).FontSize(11).TextColor(t.TextMuted)
		ui.List(c, &a.searchState, len(a.searchHits), func(i int) {
			row := ui.Row(c).Height(28).Radius(6).Clip().Padding(0, 8).AlignItems(ui.Center).Cursor(ui.CursorPointer)
			switch {
			case i == a.searchRow:
				if t.Dark {
					row.Background(ui.RGBA(255, 255, 255, 0.08))
				} else {
					row.Background(t.Background)
					row.Shadow(0, 0.5, 2, 0, ui.RGBA(0, 0, 0, 0.06))
				}
			case row.Hovered():
				row.Background(t.SurfaceHover)
			}
			row.Children(func() {
				before, hit, after := a.searchHits[i].snippet(a.source)
				ui.RichText(c, ui.Span{Text: before}, ui.Span{Text: hit, Weight: 620, Color: t.Accent}, ui.Span{Text: after}).
					FontSize(11.5).TextColor(t.Text).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
			})
			row.OnClick(func() { a.goToHit(i) })
		}).Grow(1).Gap(1)
	})
}

// searchHit is one match of the search in the document.
type searchHit struct {
	start, end int
	groups     []int
}

type searchOptions struct {
	matchCase, wholeWord, regex bool
}

type searchCacheKey struct {
	query string
	src   string
	opts  searchOptions
}

// refreshSearch finds the query in the document again when either changed,
// and shows the matches in the editor.
func (a *App) refreshSearch() {
	key := searchCacheKey{query: a.query, src: a.source, opts: a.searchOptions}
	if key == a.searchKey {
		return
	}
	if a.searchKey.query != key.query || a.searchKey.opts != key.opts {
		a.kanban.match = nil
		a.mind.match = -1
		a.searchRow = -1
		a.searchMatcher, a.searchError = compileSearch(key.query, key.opts)
	}
	a.searchKey = key
	a.searchHits = findHits(a.source, a.searchMatcher, key.opts)
	a.matches = len(a.searchHits)
	if a.searchRow >= a.matches {
		a.searchRow = -1
	}
	ranges := make([]mdedit.Range, len(a.searchHits))
	for i, h := range a.searchHits {
		ranges[i] = mdedit.Range{Start: h.start, End: h.end}
	}
	a.ed.SetHighlights(ranges, a.searchRow)
}

func (a *App) selectSearchSource(i int) {
	switch {
	case sticky.IsPath(a.path), whiteboard.IsPath(a.path), mindmap.IsPath(a.path),
		kanban.IsPath(a.path), slides.IsPath(a.path):
	default:
		a.ed.SetSourceMode(true)
	}
	a.goToSourceHit(i)
}

// goToHit selects match i in the editor.
func (a *App) goToHit(i int) {
	if !a.finishDocumentDraft() {
		return
	}
	a.refreshSearch()
	if i < 0 || i >= len(a.searchHits) {
		return
	}
	a.searchRow = i
	h := a.searchHits[i]
	if a.revealSticky(h.start, h.end) || a.revealMind(h.start, true) || a.revealKanbanHit(h.start) || a.revealSlide(h.start) {
		return
	}
	a.goToSourceHit(i)
}

func (a *App) goToSourceHit(i int) {
	if i < 0 || i >= len(a.searchHits) || !a.finishDocumentDraft() {
		return
	}
	a.refreshSearch()
	if i >= len(a.searchHits) {
		return
	}
	a.searchRow = i
	if a.stickyVisible() {
		a.showStickySource()
	} else if a.whiteboardVisible() {
		a.showWhiteboardSource()
	} else if kanban.IsPath(a.path) {
		a.showKanbanSource()
	} else if a.mindVisible() {
		a.showMindSource()
	} else if a.slidesVisible() {
		a.showSlidesSource(a.searchHits[i].start)
	}
	h := a.searchHits[i]
	ranges := make([]mdedit.Range, len(a.searchHits))
	for k, x := range a.searchHits {
		ranges[k] = mdedit.Range{Start: x.start, End: x.end}
	}
	a.ed.SetHighlights(ranges, i)
	a.ed.Select(h.start, h.end)
	a.ed.Focus()
}

// replaceHit replaces the chosen match, or the first, and goes to the next.
func (a *App) replaceHit() {
	if !a.finishDocumentDraft() {
		return
	}
	a.refreshSearch()
	i := max(a.searchRow, 0)
	if i >= len(a.searchHits) {
		return
	}
	h := a.searchHits[i]
	if a.stickyVisible() {
		a.showStickySource()
	} else if a.whiteboardVisible() {
		a.showWhiteboardSource()
	} else if kanban.IsPath(a.path) {
		a.showKanbanSource()
	} else if a.mindVisible() {
		a.showMindSource()
	} else if a.slidesVisible() {
		a.showSlidesSource(h.start)
	}
	a.ed.Replace(h.start, h.end, a.searchReplacement(h))
	a.docChanged()
	a.refreshSearch()
	if a.matches > 0 {
		a.goToHit(min(i, a.matches-1))
	}
}

// replaceAllHits replaces every match, as one step of undo.
func (a *App) replaceAllHits() {
	if !a.finishDocumentDraft() {
		return
	}
	a.refreshSearch()
	if len(a.searchHits) == 0 {
		return
	}
	if a.stickyVisible() {
		a.showStickySource()
	} else if a.whiteboardVisible() {
		a.showWhiteboardSource()
	} else if kanban.IsPath(a.path) {
		a.showKanbanSource()
	} else if a.mindVisible() {
		a.showMindSource()
	} else if a.slidesVisible() {
		a.showSlidesSource(a.searchHits[0].start)
	}
	var b strings.Builder
	at := 0
	for _, h := range a.searchHits {
		b.WriteString(a.source[at:h.start])
		b.WriteString(a.searchReplacement(h))
		at = h.end
	}
	b.WriteString(a.source[at:])
	n := len(a.searchHits)
	a.editDoc(b.String())
	a.refreshSearch()
	a.notice(locales.SearchReplacements(n))
}

func (a *App) searchReplacement(h searchHit) string {
	if h.groups == nil {
		return a.replaceWith
	}
	return string(a.searchMatcher.ExpandString(nil, a.replaceWith, a.source, h.groups))
}

func compileSearch(query string, opts searchOptions) (*regexp.Regexp, error) {
	if query == "" {
		return nil, nil
	}
	if !opts.regex {
		query = regexp.QuoteMeta(query)
	}
	if !opts.matchCase {
		query = "(?i)" + query
	}
	return regexp.Compile(query)
}

func findHits(src string, match *regexp.Regexp, opts searchOptions) []searchHit {
	if match == nil {
		return nil
	}
	var hits []searchHit
	appendHit := func(a, z int, groups []int) {
		if !opts.wholeWord || wholeSearchWord(src, a, z) {
			hits = append(hits, searchHit{start: a, end: z, groups: groups})
		}
	}
	if opts.regex {
		for _, m := range match.FindAllStringSubmatchIndex(src, -1) {
			appendHit(m[0], m[1], m)
		}
		return hits
	}
	for at := 0; at < len(src); {
		m := match.FindStringIndex(src[at:])
		if m == nil {
			break
		}
		appendHit(at+m[0], at+m[1], nil)
		at += m[1]
	}
	return hits
}

func wholeSearchWord(src string, a, z int) bool {
	before, _ := utf8.DecodeLastRuneInString(src[:a])
	after, _ := utf8.DecodeRuneInString(src[z:])
	word := func(r rune) bool {
		return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
	}
	return !word(before) && !word(after)
}

// snippet builds a short preview around the actual match, only for visible rows.
func (h searchHit) snippet(src string) (string, string, string) {
	a, z := h.start, h.end
	for n := 0; n < 20 && a > 0 && src[a-1] != '\n'; n++ {
		_, size := utf8.DecodeLastRuneInString(src[:a])
		a -= size
	}
	for n := 0; n < 40 && z < len(src) && src[z] != '\n'; n++ {
		_, size := utf8.DecodeRuneInString(src[z:])
		z += size
	}
	before, hit, after := src[a:h.start], src[h.start:h.end], src[h.end:z]
	if a > 0 && src[a-1] != '\n' {
		before = "…" + before
	}
	if z < len(src) && src[z] != '\n' {
		after += "…"
	}
	return before, hit, after
}

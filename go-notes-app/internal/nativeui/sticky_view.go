package nativeui

import (
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"go-notes-app/internal/sticky"
	"go-notes-app/locales"
)

const stickyVisibleTags = 4

func (a *App) stickyContent(c *ui.Context) {
	v := &a.sticky
	if v.pendingToggle && !a.ed.Composing() && (v.draft == nil || !v.draft.editor.Composing()) {
		a.toggleStickySource()
	}
	if !v.source {
		if _, err := a.stickyCollection(); err != nil {
			a.showStickySource()
			a.formatNotice(locales.ReturnedToStickySource(), err)
		}
	}
	if v.source {
		if v.revision == a.docRevision && v.problem != nil {
			ui.Text(c, v.problem.Error()).TextColor(c.Theme().Danger).Wrap().Padding(6, 14)
		}
		a.ed.View(c).Grow(1).MinHeight(0)
		return
	}

	v.markdownTheme = markdown.Theme{FontSize: float32(a.fontSize), LineHeight: float32(a.lineHeight), BlockSpacing: .55}

	width, _ := c.Size()
	available := width - a.panelW - 2*canvasPadding
	tagWidth := float32(0)
	if !a.stickyTagsHidden {
		tagWidth = max(168, float32(a.fontSize)*9+24)
		if available < 600 {
			tagWidth = max(120, float32(a.fontSize)*6+18)
		}
	}
	ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
		if !a.stickyTagsHidden {
			a.stickyTags(c, tagWidth)
		}
		ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Gap(8).Padding(10, 12).Children(func() {
			a.stickyToolbar(c, available-tagWidth)
			if d := v.draft; d != nil && d.id == "" {
				ui.Column(c).FillWidth().Radius(9).Padding(10).Gap(7).Background(c.Theme().Background).
					Border(1, c.Theme().Border).Children(func() {
					if d.tag != "" {
						ui.Text(c, locales.AddToTag(d.tag)).FontSize(float32(a.fontSize) - 2).TextColor(c.Theme().Accent).SingleLine().Ellipsis("…")
					}
					a.stickyDraftContent(c, d)
				})
			}
			a.stickyList(c)
		})
	})
}

func (a *App) stickyToolbar(c *ui.Context, width float32) {
	v := &a.sticky
	compact := width < 470
	ui.Row(c).Gap(9).Shrink(0).AlignItems(ui.Center).Children(func() {
		if a.stickyTagsHidden {
			a.smallIcon(c, iconPanelLeftOpen, locales.ShowTagTree(), func() { a.stickyTagsHidden = false })
		}
		scope := locales.AllStickyNotes()
		color := c.Theme().Text
		if v.tag != "" {
			scope = "#" + v.tag
			color = c.Theme().Accent
		}
		ui.Text(c, scope).Grow(1).MinWidth(0).FontSize(float32(a.fontSize) + 1).FontWeight(650).
			TextColor(color).SingleLine().Ellipsis("…").Tooltip(scope)
		t := c.Theme()
		add := ui.ButtonBase(c).Size(32, 32).Shrink(0).Radius(7).Padding(0).Center().
			Label(locales.NewSticky()).Tooltip(locales.NewSticky()).Disabled(a.busy).Background(t.Accent).Bind(&v.addFocus)
		if add.Hovered() {
			add.Background(t.AccentHover)
		}
		add.OnClick(func() {
			if a.finishStickyDraft() {
				d := a.newStickyDraft("", "", &a.path)
				d.tag = v.tag
				v.draft = d
			}
		}).Children(func() {
			ui.Icon(c, iconMindPlus).Size(17, 17).TextColor(t.AccentText)
		})
		if !compact {
			a.stickySearch(c)
		}
	})
	if compact {
		ui.Row(c).Shrink(0).Children(func() { ui.Spacer(c); a.stickySearch(c) })
	}
}

func (a *App) stickySearch(c *ui.Context) {
	v := &a.sticky
	t := c.Theme()
	ui.Row(c).Width(204).MaxWidthPercent(100).Height(32).Shrink(0).Gap(6).Padding(0, 7).
		AlignItems(ui.Center).Radius(7).Background(t.Surface).Border(1, t.Border).
		Children(func() {
			ui.Icon(c, iconSearch).Size(14, 14).Shrink(0).TextColor(t.TextMuted)
			ui.TextInputBase(c, &v.query).Grow(1).MinWidth(0).Height(30).Padding(0, 1).FontSize(float32(a.fontSize) - 1).
				Placeholder(locales.SearchCollection()).Label(locales.SearchCollection()).OnChange(func() {
				if v.draft != nil && v.draft.id != "" && !a.finishStickyDraft() {
					return
				}
				v.search = stickyFeed{}
			})
			if v.query != "" {
				ui.ButtonBase(c).Size(20, 24).Shrink(0).Radius(4).Label(locales.Clear()).Tooltip(locales.ClearSearch()).
					OnClick(func() {
						if v.draft != nil && v.draft.id != "" && !a.finishStickyDraft() {
							return
						}
						v.query = ""
						v.search = stickyFeed{}
					}).Children(func() {
					ui.Icon(c, iconClose).Size(13, 13).TextColor(t.TextMuted)
				})
			}
		})
}

func (a *App) stickyList(c *ui.Context) {
	v := &a.sticky
	cards := v.visibleCards()
	if len(cards) == 0 {
		ui.Text(c, locales.NoStickyMatches()).Grow(1).TextColor(c.Theme().TextMuted).Padding(8)
		return
	}
	feed := v.feed()
	feed.limit = max(stickyBatch, feed.limit)
	n := min(feed.limit, len(cards))
	feed.list.Key = func(row int) any { return cards[row].note.ID }
	feed.list.EndReached = func(_ int) {
		if n < len(cards) {
			feed.limit = n + stickyBatch
			a.invalidate()
		}
	}
	key := "sticky-feed"
	if feed == &v.search {
		key = "sticky-search-feed"
	}
	ui.List(c.Key(key), &feed.list, n, func(i int) {
		a.stickyCardContent(c, cards[i])
	}).Grow(1).MinWidth(0).MinHeight(0).Gap(9).Padding(0, 2, 4, 0)
}

func (a *App) stickyCardContent(c *ui.Context, card stickyCard) {
	note := card.note
	v := &a.sticky
	t := c.Theme()
	d := v.draft
	editing := d != nil && d.id == note.ID
	expanded := v.expanded[note.ID]
	root := ui.Column(c.Key(a.path)).FillWidth().MinWidth(0).Padding(9, 13, 12).Gap(7).Radius(9).
		Background(t.Background).Border(1, t.Border)
	root.Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Height(24).Children(func() {
			title := ui.Text(c, note.Created[:len("2006-01-02 15:04")]).FontSize(float32(a.fontSize) - 3).
				TextColor(t.TextMuted).Grow(1).MinWidth(0)
			if !editing && title.DoubleClicked() {
				a.editStickyCard(note.ID)
			}
			if !editing {
				a.stickyCardMenu(c, card)
			}
		})
		if editing {
			a.stickyDraftContent(c, d)
			return
		}
		tags, body := note.Tags, note.Body
		if card.more && !expanded {
			tags, body = tags[:min(len(tags), stickyVisibleTags)], card.preview
		}
		a.stickyTagChips(c, tags)
		options := ui.Local(root, "markdown", func() markdown.Options {
			return markdown.Options{Theme: &v.markdownTheme, WrapCode: true, Block: a.stickyMarkdownBlock}
		})
		services := c.Services()
		linkClicked := ui.Local(root, "link-clicked", func() bool { return false })
		options.OnLink = func(dest string) {
			*linkClicked = true
			if ui.SafeToOpen(dest) {
				services.OpenURL(dest)
				return
			}
			ref, err := url.Parse(dest)
			if err != nil || ref.Scheme != "" || ref.Host != "" {
				return
			}
			if ref.Path == "" && ref.Fragment != "" {
				if card.more && !expanded {
					a.toggleStickyCard(note.ID)
				}
				options.Anchor = ref.Fragment
				options.AnchorVersion++
				a.invalidate()
				return
			}
			if ref.Path == "" || strings.ContainsAny(ref.Path, "\\\x00") ||
				strings.HasPrefix(ref.Path, "/") || filepath.VolumeName(ref.Path) != "" {
				return
			}
			path := filepath.Join(a.docDir(), filepath.FromSlash(ref.Path))
			if isEditableFile(path) {
				// Opening a document resets the current list. Do it
				// before the next view starts building its rows.
				v.linkPath, v.linkAnchor = path, ref.Fragment
				services.Invalidate()
			}
		}
		content := markdown.View(c, body, options).FillWidth().MinWidth(0).Shrink(0)
		// Selectable Markdown consumes double clicks on its text nodes.
		// Observe the press without taking selection or link events away.
		content.ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind != ui.InputPointerDown || ev.Button != 0 {
				return
			}
			// A link handled the first click of this pair. Leave the
			// second one to the link too, in both preview and full view.
			if ev.Clicks == 2 && !*linkClicked {
				a.editStickyCard(note.ID)
			}
			*linkClicked = false
		})
		if !expanded && card.match != "" {
			ui.Text(c, card.match).MaxLines(2).TextColor(t.TextMuted).FontSize(float32(a.fontSize) - 2)
		}
		if card.more {
			text, label := locales.More(), locales.ExpandSticky()
			if expanded {
				text, label = locales.Collapse(), locales.CollapseSticky()
			}
			a.stickyTextButton(c, text, label, func() { a.toggleStickyCard(note.ID) })
		}
	})
	if !editing && root.RowDoubleClicked() {
		a.editStickyCard(note.ID)
	}
}

func (a *App) followStickyLink() {
	path, anchor := a.sticky.linkPath, a.sticky.linkAnchor
	if path == "" {
		return
	}
	a.sticky.linkPath, a.sticky.linkAnchor = "", ""
	a.requestOpenThen(path, func() {
		if anchor != "" {
			a.openLink("#" + anchor)
		}
	})
}

func (a *App) editStickyCard(id string) {
	if a.busy || (a.sticky.draft != nil && a.sticky.draft.id == id) || !a.finishStickyDraft() {
		return
	}
	collection, _ := a.stickyCollection()
	if note, ok := collection.Find(id); ok {
		a.sticky.draft = a.newStickyDraft(note.Body, id, &a.path)
		a.invalidate()
	}
}

func (a *App) toggleStickyCard(id string) {
	v := &a.sticky
	if v.expanded[id] {
		delete(v.expanded, id)
	} else {
		if v.expanded == nil {
			v.expanded = make(map[string]bool)
		}
		v.expanded[id] = true
	}
	a.invalidate()
}

func (a *App) stickyCardMenu(c *ui.Context, card stickyCard) {
	note := card.note
	docID := a.docID
	ui.ButtonBase(c).Size(30, 24).Shrink(0).Radius(5).KeepFocus().Label(locales.StickyActions()).
		Tooltip(locales.StickyActions()).Children(func() {
		ui.Text(c, "···").FontSize(20).FontWeight(650).TextColor(c.Theme().TextMuted)
	}).PopoverMenuButton(func(m *ui.Menu) {
		menuItem(m, locales.EditSticky(), func() { a.editStickyCard(note.ID) })
		if card.more {
			label := locales.ExpandSticky()
			if a.sticky.expanded[note.ID] {
				label = locales.CollapseSticky()
			}
			menuItem(m, label, func() { a.toggleStickyCard(note.ID) })
		}
		menuItem(m, locales.CopyMarkdown(), func() {
			clipboardWrite(note.Body)
			a.notice(locales.StickyTextCopied())
		})
		if sticky.WebSource(note.Source) {
			menuItem(m, locales.OpenWebSource(), func() {
				if err := mygo.Shell.OpenExternal(note.Source); err != nil {
					a.notifyError(locales.OpenWebSourceFailed(), err)
				}
			})
		}
		m.Separator()
		menuItem(m, locales.DeleteSticky(), func() {
			if a.docID == docID {
				a.deleteStickyCard(note.ID)
			}
		})
	}, ui.PopoverMenuButtonOptions{At: ui.AnchorBottomEnd, Self: ui.AnchorTopEnd})
}

func (a *App) stickyTagChips(c *ui.Context, tags []string) {
	if len(tags) == 0 {
		return
	}
	t := c.Theme()
	ui.Row(c).FillWidth().Wrap().Gap(5).Children(func() {
		for _, tag := range tags {
			label := "#" + tag
			btn := ui.ButtonBase(c).Label(label).Tooltip(label).OnClick(func() { a.filterStickyTag(tag) })
			btn.MaxWidthPercent(100).Padding(3, 7).Radius(5).Background(t.Accent.Alpha(.10))
			btn.Children(func() {
				ui.Text(c, label).MinWidth(0).FontSize(float32(a.fontSize) - 2).TextColor(t.Accent).SingleLine().Ellipsis("…")
			})
		}
	})
}

func (a *App) stickyTextButton(c *ui.Context, text, label string, action func()) {
	ui.ButtonBase(c).AlignSelf(ui.Start).Height(24).Padding(0, 5).Radius(4).Label(label).OnClick(action).
		Children(func() { ui.Text(c, text).FontSize(float32(a.fontSize) - 2).TextColor(c.Theme().Accent) })
}

type stickyTagRow struct {
	tag   *sticky.Tag
	depth int
}

func (a *App) stickyTags(c *ui.Context, width float32) {
	v := &a.sticky
	t := c.Theme()
	if v.folded == nil {
		v.folded = make(map[string]bool)
	}
	if v.tagRows == nil {
		v.tagRows = []stickyTagRow{{}}
		var flatten func([]*sticky.Tag, int)
		flatten = func(nodes []*sticky.Tag, depth int) {
			for _, node := range nodes {
				v.tagRows = append(v.tagRows, stickyTagRow{node, depth})
				if !v.folded[node.Path] {
					flatten(node.Children, depth+1)
				}
			}
		}
		flatten(v.tree, 0)
	}
	ui.Column(c).Width(width).Shrink(0).MinHeight(0).Padding(9, 6).Gap(5).
		BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Children(func() {
		font := float32(a.fontSize) - 1
		rowHeight := max(31, font+14)
		ui.Row(c).Height(32).Gap(4).AlignItems(ui.Center).Padding(0, 2, 0, 6).Children(func() {
			ui.Text(c, locales.AllTags()).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").
				FontSize(font).FontWeight(600).TextColor(t.TextMuted)
			a.smallIcon(c, iconPanelLeftClose, locales.HideTagTree(), func() { a.stickyTagsHidden = true })
		})
		v.tagList.Key = func(i int) any {
			if i == 0 {
				return ""
			}
			return v.tagRows[i].tag.Path
		}
		ui.List(c.Key("sticky-tags"), &v.tagList, len(v.tagRows), func(i int) {
			row := v.tagRows[i]
			label, path, count := locales.AllStickyNotes(), "", len(v.collection.Notes)
			if row.tag != nil {
				label, path, count = "#"+row.tag.Name, row.tag.Path, row.tag.Count
			}
			ui.Row(c).Height(rowHeight).Padding(0, 0, 0, float32(min(row.depth, 4))*9).Gap(2).
				AlignItems(ui.Center).Children(func() {
				if row.tag != nil && len(row.tag.Children) > 0 {
					folded := v.folded[path]
					icon, action := iconChevronDown, locales.CollapseTag(path)
					if folded {
						icon, action = iconChevron, locales.ExpandTag(path)
					}
					ui.ButtonBase(c).Size(17, 23).Radius(4).Shrink(0).Label(action).
						OnClick(func() { v.folded[path] = !folded; v.tagRows = nil }).
						Children(func() { ui.Icon(c, icon).Size(11, 11).TextColor(t.TextMuted) })
				} else if row.tag != nil {
					ui.Box(c).Width(17).Shrink(0)
				}
				b := ui.ButtonBase(c).Height(rowHeight-2).Padding(0, 5).Gap(3).Radius(5).Grow(1).MinWidth(0).
					Label(label).Tooltip(label).OnClick(func() { a.filterStickyTag(path) })
				color := t.Text
				if path == v.tag {
					b.Background(t.Accent.Alpha(.12))
					color = t.Accent
				} else if b.Hovered() {
					b.Background(t.SurfaceHover)
				}
				b.Children(func() {
					ui.Row(c).FillWidth().Gap(3).AlignItems(ui.Center).Children(func() {
						ui.Text(c, label).SingleLine().Ellipsis("…").FontSize(font).TextColor(color).Grow(1).MinWidth(0)
						ui.Text(c, strconv.Itoa(count)).FontSize(font - 2).TextColor(t.TextMuted).Shrink(0)
					})
				})
			})
		}).Grow(1).MinHeight(0)
	})
}

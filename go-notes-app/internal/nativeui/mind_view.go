package nativeui

import (
	"fmt"
	"unicode/utf16"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"

	"go-notes-app/internal/mindmap"
	"go-notes-app/locales"
)

func (a *App) mindContent(c *ui.Context) {
	v := &a.mind
	if v.pendingToggle && !a.ed.Composing() && (v.draft == nil || !v.draft.composing) {
		a.toggleMindSource()
	}
	if v.source {
		if v.showFormatError && v.revision == a.docRevision && v.err != nil {
			ui.Text(c, v.err.Error()).FontSize(12).TextColor(c.Theme().Danger).Padding(8, 12)
		}
		a.ed.View(c).Grow(1).MinHeight(0)
		return
	}
	tree, err := a.mindMap()
	if err != nil {
		a.showMindSource()
		v.showFormatError = true
		a.formatNotice(locales.ReturnedToMindSource(), err)
		a.ed.View(c).Grow(1).MinHeight(0)
		return
	}
	v.selected = min(v.selected, len(tree.Nodes)-1)
	theme := c.Theme()
	colors := [2]ui.Color{theme.Accent, theme.SurfacePressed}
	if v.layout == nil || v.layout.colors != colors {
		v.layout = layoutMind(tree, func(id int) bool { return v.isFolded(tree, id) }, theme, nil, nil)
		v.layout.colors = colors
	}
	if d := v.draft; d != nil {
		v.prepareDraftLayout(tree, d, theme, colors)
	}
	v.positionViewport()
	a.mindToolbar(c, tree)
	ui.Box(c).Key("mind-viewport").Grow(1).MinHeight(0).MinWidth(0).Clip().Children(func() {
		el := ui.Box(c).Key("mind-canvas").Absolute().Top(0).Left(0).Right(0).Bottom(0).
			Focusable().Label(locales.MindCanvas()).
			Draw(func(p *ui.Painter, r ui.Rect) { a.paintMind(p, r, theme) }).
			HandleInput(func(ev ui.InputEvent) bool {
				if a.busy || v.layout == nil || tree != v.tree {
					return false
				}
				return a.mindInput(tree, ev)
			}).
			ContextMenu(func(m *ui.Menu) { a.mindMenu(m, tree) })
		if v.focus && v.draft == nil {
			el.Focus()
			v.focus = false
		}
		if d := v.draft; d != nil {
			a.mindEditor(c, d)
		}
	})
	a.updateMindDraft()
	if v.pendingToggle && (v.draft == nil || !v.draft.composing) {
		a.toggleMindSource()
	}
}

func mindDraftFontSize(zoom float32) float32 {
	return max(13, 14*zoom)
}

func (v *mindViewState) prepareDraftLayout(tree *mindmap.Map, d *mindDraft, theme *ui.Theme, colors [2]ui.Color) {
	width := max(float32(140), v.layout.nodes[d.node].rect.W*v.zoom)
	if d.adding {
		width = max(140, 70*v.zoom)
	}
	width = min(width, max(140, v.width-38))
	if d.previewLayout == nil || d.measuredDraft != d.value || d.size.X != width/v.zoom {
		fontSize := mindDraftFontSize(v.zoom)
		text := ui.ShapeText(d.value, ui.Font{Size: fontSize, LineHeight: 1.45}, width-20)
		height := float32(min(4, max(1, len(text.Lines()))))*fontSize*1.45 + 14
		size := ui.Point{X: width / v.zoom, Y: height / v.zoom}
		if size != d.size {
			d.size, d.previewLayout = size, nil
			v.reveal = true
		}
		d.measuredDraft = d.value
	}
	if d.previewLayout == nil || d.previewLayout.colors != colors {
		d.previewLayout = layoutMind(d.preview, func(id int) bool {
			if d.adding {
				if id == d.previewID {
					return false
				}
				if id > d.previewID {
					id--
				}
			}
			return v.isFolded(tree, id)
		}, theme, d, v.layout)
		d.previewLayout.colors = colors
	}
}

func (a *App) mindToolbar(c *ui.Context, tree *mindmap.Map) {
	v := &a.mind
	ui.Row(c).Gap(5).Padding(4, 10).AlignItems(ui.Center).Children(func() {
		action := func(icon *ui.SVG, label, tip string, enabled bool, click func()) {
			t := c.Theme()
			button := ui.ButtonBase(c).Label(label).Tooltip(tip).KeepFocus().Size(28, 28).Shrink(0).Center().
				Radius(5).Disabled(!enabled || a.busy || v.draft != nil).OnClick(click)
			if button.Hovered() {
				button.Background(t.SurfaceHover)
			}
			button.Children(func() { ui.Icon(c, icon).Size(16, 16).TextColor(iconTint(t)) })
		}
		action(iconMindChild, locales.ChildTopic(), locales.AddChildTopicShortcut(), true, func() { a.startMindDraft(tree, v.selected, true, true) })
		action(iconMindSibling, locales.SiblingTopic(), locales.AddSiblingTopicShortcut(), v.selected != 0, func() { a.startMindDraft(tree, v.selected, true, false) })
		ui.Box(c).Grow(1)
		next, icon, tip := mindmap.Bilateral, iconMindTree, locales.ToBalancedLayout()
		if tree.Layout == mindmap.Bilateral {
			next, icon, tip = mindmap.Tree, iconMindBilateral, locales.ToTreeLayout()
		}
		action(icon, locales.ChangeLayout(), tip, true, func() {
			if err := a.commitMind(tree.SetLayout(next), tree.Nodes[0].Start, false); err != nil {
				a.notice(err.Error())
			} else {
				v.focus = true
			}
		})
		action(iconWindowMinimize, locales.ZoomOut(), locales.ZoomOut(), v.zoom > mindMinZoom, func() { v.zoomAt(v.width/2, v.height/2, 0.85) })
		ui.Text(c, fmt.Sprintf("%.0f%%", v.zoom*100)).MinWidth(40).FontSize(11).TextColor(c.Theme().TextMuted)
		action(iconMindPlus, locales.ZoomIn(), locales.ZoomIn(), v.zoom < mindMaxZoom, func() { v.zoomAt(v.width/2, v.height/2, 1.18) })
		action(iconMindFit, locales.FitWindow(), locales.FitWindow(), true, func() { v.fit = true })
		action(iconMindCenter, locales.Recenter(), locales.RecenterTopic(), true, a.centerMind)
	})
}

func (a *App) centerMind() {
	v := &a.mind
	v.selected, v.focus = 0, true
	r := v.layout.nodes[0].rect
	v.panX, v.panY = (v.width-r.W*v.zoom)/2, v.height/2
}

func (a *App) mindEditor(c *ui.Context, d *mindDraft) {
	r := a.mind.draftRect()
	t := c.Theme()
	align := ui.Start
	if d.previewLayout != nil && d.previewLayout.nodes[d.previewID].left {
		align = ui.End
	}
	ui.Column(c).Key("mind-draft").Absolute().Left(r.X).Top(r.Y).Width(r.W).
		Background(t.Surface).Radius(8).Border(2, t.Accent).Padding(2, 7).Gap(3).Children(func() {
		input := ui.TextAreaBase(c, &d.value).Label(locales.TopicName()).Placeholder(locales.EnterTopic()).FillWidth().
			FontSize(mindDraftFontSize(a.mind.zoom)).TextAlign(align).LineHeight(1.45).Padding(3).Lines(1, 4).
			Invalid(d.problem != "").OnTextKey(func(k ui.TextKey) bool {
			switch k.Key {
			case ui.KeyEnter, ui.KeyTab:
				if k.Mods != 0 {
					return false
				}
				d.value, d.action = k.Text(), draftSubmit
				d.advance = 0
				if k.Key == ui.KeyTab {
					d.advance = k.Key
				}
			case ui.KeyEscape:
				d.action = draftCancel
			default:
				return false
			}
			return true
		})
		d.composing = input.Composing()
		if input.Changed() {
			d.problem = ""
			c.Invalidate()
		}
		if d.focus {
			input.SetTextSelection(0, len(utf16.Encode([]rune(d.value)))).Focus()
			d.focus = false
		} else if input.FocusLeft() && d.action == draftIdle {
			d.action = draftBlur
		}
		if d.problem != "" {
			ui.Text(c, d.problem).FontSize(11).TextColor(t.Danger)
		}
	})
}

func (a *App) updateMindDraft() {
	d := a.mind.draft
	if d == nil || d.composing {
		return
	}
	action := d.action
	d.action = draftIdle
	switch action {
	case draftSubmit:
		if a.finishMindDraft(false, true) && d.advance == ui.KeyTab {
			if tree, err := a.mindMap(); err == nil {
				a.startMindDraft(tree, a.mind.selected, true, true)
			}
		}
	case draftCancel:
		a.mind.draft, a.mind.focus = nil, true
		a.invalidate()
	case draftBlur:
		a.finishMindDraft(true, false)
	}
}

func (a *App) mindInput(tree *mindmap.Map, ev ui.InputEvent) bool {
	v := &a.mind
	if ev.Kind == ui.InputCommand && v.draft == nil {
		switch ev.Text {
		case "undo", "redo":
			a.mindUndo(ev.Text == "redo")
			return true
		case "delete":
			a.deleteMind(tree)
			return true
		}
	}
	if ev.Kind == ui.InputKeyDown && v.draft == nil {
		if ev.Mods == ui.Cmd || ev.Mods == ui.Cmd|ui.Shift {
			switch ev.Key {
			case ui.KeyZ, ui.KeyY:
				a.mindUndo(ev.Key == ui.KeyY || ev.Mods&ui.Shift != 0)
				return true
			}
		}
		if ev.Mods != 0 {
			return false
		}
		id := v.selected
		switch ev.Key {
		case ui.KeyTab, ui.KeyEnter:
			if !ev.Repeat {
				a.startMindDraft(tree, id, true, ev.Key == ui.KeyTab)
			}
		case ui.KeyF2:
			if !ev.Repeat {
				a.startMindDraft(tree, id, false, false)
			}
		case ui.KeyDelete, ui.KeyBackspace:
			if !ev.Repeat {
				a.deleteMind(tree)
			}
		case ui.KeyLeft, ui.KeyRight:
			a.mindHorizontal(tree, id, ev.Key == ui.KeyLeft)
		case ui.KeyUp, ui.KeyDown:
			visible := v.layout.visible
			for i, item := range visible {
				if item == id {
					delta := 1
					if ev.Key == ui.KeyUp {
						delta = -1
					}
					a.selectMind(tree, visible[min(len(visible)-1, max(0, i+delta))], true)
					break
				}
			}
		case ui.KeySpace:
			if !ev.Repeat {
				a.toggleMindFold(tree, id)
			}
		case ui.KeyHome:
			a.centerMind()
		case ui.KeyEscape:
			v.press = nil
		default:
			return false
		}
		return true
	}
	return a.mindPointer(tree, ev)
}

func (a *App) mindHorizontal(tree *mindmap.Map, id int, left bool) {
	v := &a.mind
	node := tree.Nodes[id]
	if id == 0 {
		for i, child := range node.Children {
			onLeft := mindBranchLeft(tree, i)
			if onLeft == left {
				a.selectMind(tree, child, true)
				return
			}
		}
		return
	}
	if v.layout.nodes[id].left != left {
		a.selectMind(tree, node.Parent, true)
	} else if len(node.Children) > 0 {
		a.selectMind(tree, node.Children[0], true)
	}
}

func (a *App) deleteMind(tree *mindmap.Map) {
	if a.mind.selected > 0 {
		source, at := tree.Delete(a.mind.selected)
		if err := a.commitMind(source, at, false); err != nil {
			a.notice(err.Error())
		}
	}
}

func (a *App) mindMenu(m *ui.Menu, tree *mindmap.Map) {
	v := &a.mind
	if v.draft != nil || a.busy || v.layout == nil || tree != v.tree {
		return
	}
	id := v.selected
	if m.Item(locales.AddChildTopic()).Chosen() {
		a.startMindDraft(tree, id, true, true)
	}
	if m.Item(locales.AddSiblingTopic()).Disabled(id == 0).Chosen() {
		a.startMindDraft(tree, id, true, false)
	}
	if m.Item(locales.EditTopic()).Chosen() {
		a.startMindDraft(tree, id, false, false)
	}
	if m.Item(locales.DeleteBranch()).Disabled(id == 0).Chosen() {
		a.deleteMind(tree)
	}
	for _, item := range mindInlines(tree.Nodes[id].Title) {
		if item.Kind == parser.Link && m.Item(locales.OpenNamedLink(item.Dest)).Chosen() {
			a.openLink(item.Dest)
		}
	}
}

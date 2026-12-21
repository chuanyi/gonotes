package nativeui

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/locales"
)

func (a *App) notice(title string) {
	a.enqueueToast(ui.Toast{Title: title})
}

func (a *App) notifyError(title string, err error) {
	a.enqueueToast(ui.Toast{Title: title, Description: err.Error()})
}

// A context is valid only for its frame. Native dialogs and background jobs
// deliver their results on the UI thread, then the next frame shows them.
func (a *App) enqueueToast(toast ui.Toast) {
	if toast.ID == "" {
		toast.ID = toast.Title + "\n" + toast.Description
	}
	toast.Timeout = 3 * time.Second
	if toast.Action != "" {
		toast.Timeout = 4 * time.Second
	}
	for i := range a.pendingToasts {
		if a.pendingToasts[i].ID == toast.ID {
			a.pendingToasts[i] = toast
			a.invalidate()
			return
		}
	}
	const visibleToasts = 3
	if len(a.pendingToasts) == visibleToasts {
		copy(a.pendingToasts, a.pendingToasts[1:])
		a.pendingToasts = a.pendingToasts[:visibleToasts-1]
	}
	a.pendingToasts = append(a.pendingToasts, toast)
	a.invalidate()
}

func (a *App) dismissToast(id string) {
	a.pendingToasts = slices.DeleteFunc(a.pendingToasts, func(toast ui.Toast) bool { return toast.ID == id })
	if !slices.Contains(a.dismissedToasts, id) {
		a.dismissedToasts = append(a.dismissedToasts, id)
	}
}

func (a *App) dismissDocumentFeedback() {
	a.dismissToast("document-format")
	a.dismissToast("sticky-delete")
}

func (a *App) showToasts(c *ui.Context) {
	for _, id := range a.dismissedToasts {
		c.CloseToast(id)
	}
	a.dismissedToasts = a.dismissedToasts[:0]
	for _, toast := range a.pendingToasts {
		c.AddToast(toast)
	}
	clear(a.pendingToasts)
	a.pendingToasts = a.pendingToasts[:0]
	drawToastViewport(c)
}

func drawToastViewport(c *ui.Context) {
	theme := c.Theme()
	fill := theme.Surface.Mix(theme.Accent, 0.03)
	if theme.Dark {
		fill = theme.Surface.Mix(theme.Text, 0.14)
	}
	width, _ := c.Size()
	transition := ui.ElementTransition{
		Duration: 120 * time.Millisecond,
		Enter:    &ui.Motion{Y: 4},
		Exit:     &ui.Motion{},
	}
	ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(0, 20, 20, 20).AlignItems(ui.Center).Gap(8)
		for _, toast := range toasts {
			parts := ui.ToastBase(c, toast)
			parts.Root.Row().AlignItems(ui.Center).Gap(12).Padding(9, 14).Radius(9).
				MaxWidth(max(0, min(540, width-40))).Background(fill).Border(1, theme.Text.Alpha(0.12)).
				Shadow(0, 3, 14, 0, ui.RGBA(0, 0, 0, 0.14)).Transition(transition).
				Children(func() {
					ui.Column(c).Shrink(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, toast.Title).TextColor(theme.Text).Wrap()
						if toast.Description != "" {
							ui.Text(c, toast.Description).FontSize(12).TextColor(theme.TextMuted).Wrap()
						}
					})
					if toast.Action != "" {
						button := parts.ActionButton().Shrink(0).Padding(4, 8).Radius(5)
						if button.Hovered() {
							button.Background(theme.Accent.Alpha(0.12))
						}
						button.Children(func() {
							ui.Text(c, toast.Action).TextColor(theme.Accent.Mix(theme.Text, 0.25)).FontWeight(600)
						})
					}
				})
		}
	})
}

func (a *App) formatNotice(title string, err error) {
	detail, line := documentFormatDetail(err)
	toast := ui.Toast{ID: "document-format", Title: title, Description: detail}
	if line > 0 {
		id, revision := a.docID, a.docRevision
		toast.Action = locales.LocateSource()
		toast.OnAction = func() {
			if a.docID != id || a.docRevision != revision {
				return
			}
			offset := 0
			for n := 1; n < line; n++ {
				next := strings.IndexByte(a.source[offset:], '\n')
				if next < 0 {
					break
				}
				offset += next + 1
			}
			a.ed.Select(offset, offset)
			a.ed.Focus()
		}
	}
	a.enqueueToast(toast)
}

func documentFormatDetail(err error) (string, int) {
	detail := err.Error()
	var line int
	if !strings.HasPrefix(detail, "whiteboard") {
		var located interface{ LineNumber() int }
		if errors.As(err, &located) {
			line = located.LineNumber()
		}
		return detail, line
	}
	_, _ = fmt.Sscanf(detail, "whiteboard line %d", &line)
	_, reason, found := strings.Cut(detail, ": ")
	if !found {
		return detail, line
	}
	switch {
	case strings.HasPrefix(reason, "expected <!--"):
		reason = locales.WhiteboardFormatDeclaration(strings.TrimPrefix(reason, "expected "))
	case reason == "expected a nonempty # title":
		reason = locales.WhiteboardNeedsTitle()
	case reason == "expected at least one ## page @id heading":
		reason = locales.WhiteboardNeedsPage()
	case reason == "expected - key: value":
		reason = locales.WhiteboardPropertyFormat()
	case strings.HasPrefix(reason, "duplicate property "):
		reason = locales.WhiteboardDuplicateProperty(strings.TrimPrefix(reason, "duplicate property "))
	case reason == "parent cycle":
		reason = locales.WhiteboardParentCycle()
	case strings.HasPrefix(reason, "missing parent "):
		reason = locales.WhiteboardMissingParent(strings.TrimPrefix(reason, "missing parent "))
	default:
		return detail, line
	}
	if line > 0 {
		return locales.FormatErrorLine(line, reason), line
	}
	return reason, 0
}

func (a *App) saveFailure(title string, err error) {
	toast := ui.Toast{ID: "save:" + a.path, Title: title, Description: err.Error()}
	if errors.Is(err, errFileChanged) {
		id := a.docID
		toast.Description = locales.DiskConflict()
		toast.Action = locales.SaveAs()
		toast.OnAction = func() {
			if a.docID == id && a.dirty {
				a.saveAs()
			}
		}
	}
	a.enqueueToast(toast)
}

func (a *App) fileResult(title, path string) {
	a.enqueueToast(ui.Toast{
		ID: title + ":" + path, Title: title, Description: filepath.Base(path),
		Action:   locales.ShowInFolder(),
		OnAction: func() { mygo.Shell.ShowItemInFolder(path) },
	})
}

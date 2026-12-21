package nativeui

import (
	"fmt"
	"runtime"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"go-notes-app/locales"
)

const (
	tabGeneral = iota
	tabAppearance
	tabCapture
	tabAbout
)

var settingsIcons = []*ui.SVG{
	lucide(`<path d="M4 7h6m4 0h6M4 17h10m4 0h2 M10 4v6h4V4z M14 14v6h4v-6z"/>`),
	lucide(`<path d="M12 22a10 10 0 1 1 10-10c0 3-2 4-4 4h-3a2 2 0 0 0-2 3c1 2 0 3-1 3 M7 10h.5M11 6.5h.5M16 8h.5M6.5 14h.5"/>`),
	lucide(`<path d="M13 3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-8 M9 15l1-4L19 2l3 3-9 9z M17 4l3 3"/>`),
	lucide(`<circle cx="12" cy="12" r="10"/><path d="M12 11v6m0-10v.5"/>`),
}

func (a *App) settingsDialog(c *ui.Context) {
	if !a.settingsOpen {
		a.settingsPopup = false
		return
	}
	old := c.Theme()
	t := *old
	t.Surface, t.Border, t.TextMuted = ui.Hex("#f6f6f9"), ui.Hex("#e8e8ef"), ui.Hex("#6b6e7b")
	t.Accent, t.Selection = ui.Hex("#7050cc"), ui.Hex("#ede8fc")
	if t.Dark {
		t.Surface, t.Border, t.TextMuted = ui.Hex("#1e1f26"), ui.Hex("#393a43"), ui.Hex("#afb0c0")
		t.Accent, t.Selection = ui.Hex("#b69aff"), ui.Hex("#3c3256")
	}
	t.Focus = t.Accent
	c.SetTheme(&t)
	defer c.SetTheme(old)
	w, h := c.Size()
	width, height := min(864, w-24), min(594, h-24)
	narrow := width < 720
	dx, dy := (w-width)/2-8, (h-height)/2-8
	a.settingsDrag.X = min(dx, max(-dx, a.settingsDrag.X))
	a.settingsDrag.Y = min(dy, max(-dy, a.settingsDrag.Y))
	names := []string{locales.SettingsGeneral(), locales.SettingsAppearance(), locales.SettingsCapture(), locales.AboutGoNotes()}
	ui.DialogBase(c, &a.settingsOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(23, 25, 49, .26))
		panel.Size(width, height).Radius(19).Clip().Background(t.Background).Border(1, t.Border).
			Shadow(0, 18, 50, 0, ui.RGBA(16, 16, 38, .24)).
			Draggable(&a.settingsDrag, ui.DraggableOptions{Bounds: &ui.Rect{X: -dx, Y: -dy, W: 2 * dx, H: 2 * dy}, Rigid: true}).Children(func() {
			nav := func() {
				for i, name := range names {
					b := ui.ButtonBase(c).Key(i).Label(name).AccessSelected(a.settingsTab == i).Height(44).Radius(9).Row().Gap(11).AlignItems(ui.Center)
					if narrow {
						b.Grow(1).Basis(0).Column().MinWidth(0).Center().Gap(2).Tooltip(name)
					} else {
						b.FillWidth().Justify(ui.Start).Padding(0, 13)
					}
					col, ink := t.Text, t.TextMuted
					if a.settingsTab == i {
						b.Background(t.Selection)
						col, ink = t.Accent, t.Accent
					} else if b.Hovered() {
						b.Background(t.SurfaceHover)
					}
					b.OnClick(func() { a.settingsTab = i }).Children(func() {
						ui.Icon(c, settingsIcons[i]).Size(18, 18).TextColor(ink)
						size := float32(13.5)
						if narrow {
							size = 11.5
						}
						ui.Text(c, name).FontSize(size).TextColor(col).MinWidth(0).MaxLines(1)
					})
				}
			}
			if narrow {
				ui.Row(c).FillWidth().Padding(6).Background(t.Surface).Gap(3).Children(nav)
			}
			ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
				if !narrow {
					railWidth := float32(208)
					if len([]rune(names[tabAppearance])) > 15 {
						railWidth = 228
					}
					ui.Column(c).Width(railWidth).Shrink(0).Padding(25, 14).Background(t.Surface).BorderWidth(0, 1, 0, 0).BorderColor(t.Border).Gap(5).Children(func() {
						ui.Row(c).Gap(10).Padding(0, 10, 24, 10).AlignItems(ui.Center).Children(func() {
							ui.Image(c, appIcon).Size(29, 29)
							ui.Text(c, "GoNotes").FontSize(18).FontWeight(650)
							ui.Text(c, locales.Settings()).FontSize(13).TextColor(t.TextMuted)
						})
						nav()
					})
				}
				pad := min(float32(32), width/24)
				ui.Column(c).Grow(1).MinWidth(0).FillHeight().Children(func() {
					ui.Row(c).Height(72).Shrink(0).Padding(0, pad).AlignItems(ui.Center).Gap(12).Children(func() {
						ui.Text(c, names[a.settingsTab]).FontSize(20).FontWeight(650).MinWidth(0).MaxLines(1)
						ui.Spacer(c)
						if a.settingsTab != tabAbout && width > 550 {
							ui.Text(c, locales.ChangesApplyImmediately()).FontSize(12).TextColor(t.TextMuted)
						}
						a.smallIcon(c, iconClose, locales.CloseSettings(), func() { a.settingsOpen = false })
					})
					ui.Scroll(c).Key(fmt.Sprintf("settings-%d", a.settingsTab)).Fill().Children(func() {
						ui.Column(c).FillWidth().Padding(3, pad, 24, pad).Gap(17).Children(func() {
							switch a.settingsTab {
							case tabGeneral:
								a.generalSettings(c)
							case tabAppearance:
								a.visualSettings(c)
							case tabCapture:
								a.captureSettings(c)
							case tabAbout:
								a.aboutSettings(c)
							}
						})
					})
				})
			})
		})
	})
	if a.settingsOpen {
		a.settingsDetails(c)
	}
}

func settingsSection(c *ui.Context, title string, fn func()) {
	ui.Column(c).FillWidth().Gap(9).Children(func() {
		if title != "" {
			ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(c.Theme().TextMuted)
		}
		fn()
	})
}

func settingsGroup(c *ui.Context, title string, fn func()) {
	settingsSection(c, title, func() {
		ui.Column(c).FillWidth().Border(1, c.Theme().Border).Radius(12).Padding(0, 16).Children(fn)
	})
}

func settingsRow(c *ui.Context, label, detail string, control func()) {
	w, _ := c.Size()
	r := ui.Row(c).FillWidth().MinHeight(62).Padding(13, 0).Gap(12).AlignItems(ui.Center)
	if w < 465 {
		r.Column().AlignItems(ui.Stretch)
	}
	r.Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(14).FontWeight(500).Wrap()
			if detail != "" {
				ui.Text(c, detail).FontSize(12).TextColor(c.Theme().TextMuted).LineHeight(1.55).Wrap()
			}
		})
		ui.Row(c).Shrink(0).Gap(7).AlignItems(ui.Center).Children(control)
	})
}

func settingsLine(c *ui.Context) { ui.Box(c).FillWidth().Height(1).Background(c.Theme().Border) }

func settingsLink(c *ui.Context, label string, action func()) {
	b := ui.ButtonBase(c).Label(label).Padding(6, 5).Radius(6)
	if b.Hovered() {
		b.Background(c.Theme().SurfaceHover)
	}
	b.OnClick(action).Children(func() { ui.Text(c, label).FontSize(12.5).TextColor(c.Theme().Accent) })
}

func (a *App) generalSettings(c *ui.Context) {
	settingsGroup(c, locales.SettingsStartup(), func() {
		settingsRow(c, locales.InterfaceLanguage(), "", func() {
			tags := []string{"", "zh-Hans", "en"}
			options := []string{locales.FollowSystem(), i18n.Autonym("zh-Hans"), "English"}
			tag := ""
			if mygo.App.IsReady() {
				tag = mygo.App.ChosenLocale()
			}
			chosen := options[max(0, slices.Index(tags, tag))]
			if ui.Select(c, &chosen, options).Width(148).Label(locales.InterfaceLanguage()).Changed() {
				if i := slices.Index(options, chosen); i >= 0 && mygo.App.IsReady() {
					mygo.App.SetLocale(tags[i])
				}
			}
		})
		settingsLine(c)
		settingsRow(c, locales.RestoreOnLaunch(), locales.RestoreOnLaunchDetail(), func() {
			if ui.Switch(c, &a.restoreSession).Label(locales.RestoreOnLaunchToggle()).Changed() {
				if err := a.saveSession(); err != nil {
					a.restoreSession = !a.restoreSession
					a.notice(locales.StartupSaveFailed(err.Error()))
				}
			}
		})
	})
	if runtime.GOOS == "darwin" {
		a.markdownSettings(c)
		return
	}
	if runtime.GOOS == "windows" {
		settingsGroup(c, locales.SettingsSystem(), func() {
			a.infoRow(c, locales.SettingsDefault(), locales.SettingsDefaultHint(), locales.SettingsDefaultHow(), locales.SettingsDefaultSteps())
			settingsLine(c)
			a.infoRow(c, locales.SettingsTray(), locales.SettingsTrayHint(), locales.SettingsTrayHow(), locales.SettingsTraySteps())
		})
	}
}

func (a *App) infoRow(c *ui.Context, title, hint, label, body string) {
	settingsRow(c, title, hint, func() { settingsLink(c, label, func() { a.showSettingsInfo(title, body) }) })
}

func (a *App) showSettingsInfo(title, body string) {
	a.settingsPopupTitle, a.settingsPopupBody = title, body
	a.recordingShortcut = false
	a.settingsPopup = true
}

func (a *App) settingsDetails(c *ui.Context) {
	w, _ := c.Size()
	ui.Modal(c, &a.settingsPopup, func() {
		ui.Text(c, a.settingsPopupTitle).FontSize(17).FontWeight(600)
		ui.Text(c, a.settingsPopupBody).FillWidth().FontSize(13).LineHeight(1.7).TextColor(c.Theme().TextMuted).Wrap()
		if a.recordingShortcut {
			a.shortcutEditor(c)
			return
		}
		ui.Row(c).FillWidth().Children(func() {
			ui.Spacer(c)
			ui.Button(c, locales.Close()).AutoFocus().OnClick(func() { a.settingsPopup = false })
		})
	}).Width(min(405, w-30))
}

func (a *App) aboutSettings(c *ui.Context) {
	ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(7).Padding(8, 0).Children(func() {
		ui.Image(c, appIcon).Size(62, 62)
		ui.Text(c, "GoNotes").FontSize(23).FontWeight(650)
		if v := a.updates.Preferences().Version; v != "" {
			ui.Text(c, locales.Version(v)).TextColor(c.Theme().TextMuted)
		}
		ui.Text(c, locales.SettingsIntro()).FontSize(12).TextColor(c.Theme().TextMuted)
	})
	settingsGroup(c, "", func() {
		a.updateSettings(c)
		settingsLine(c)
		a.infoRow(c, locales.SettingsHelp(), "", locales.SettingsView(), locales.SettingsHelpText())
		settingsLine(c)
		a.infoRow(c, locales.SettingsLicenses(), "", locales.SettingsView(), "Copyright © 2025 Carl Chen (CarlOpenLab) · MIT\n\n"+locales.SettingsCreditsText("Muse 0.6.0"))
	})
	ui.Text(c, locales.SettingsThanks()).FontSize(12).TextColor(c.Theme().TextMuted).AlignSelf(ui.Center)
}

func (a *App) markdownSettings(c *ui.Context) {
	settingsGroup(c, "Markdown", func() {
		t := c.Theme()
		detail := a.markdownDefaultNote()
		if a.markdownDefaultMsg != "" {
			detail = a.markdownDefaultMsg
		}
		settingsRow(c, locales.DefaultMarkdownApp(), detail, func() {
			switch {
			case a.markdownDefaultBusy:
				ui.Text(c, locales.WaitingForSystem()).FontSize(12).TextColor(t.TextMuted)
			case a.markdownDefaultApp != "" && a.markdownDefaultRequest != nil:
				if ui.Button(c, locales.SetAsDefault()).Clicked() {
					a.setMarkdownAsDefault()
				}
			}
			if a.path == "" {
				// 没有文档就没有文件可揭示；有「设为默认」时不需要再解释
				// 什么，没有时才说清楚下一步。
				if a.markdownDefaultApp == "" || a.markdownDefaultRequest == nil {
					ui.Text(c, locales.SaveDocumentFirst()).FontSize(12).TextColor(t.TextMuted)
				}
				return
			}
			if ui.Button(c, locales.RevealInFinder()).Clicked() {
				a.revealCurrentMarkdown()
			}
		})
	})
}

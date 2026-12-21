package nativeui

import (
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/clipapp"

	"go-notes-app/internal/sticky"
	"go-notes-app/locales"
)

func (a *App) captureSettings(c *ui.Context) {
	v := &a.capture
	settingsGroup(c, locales.SettingsClipTitle(), func() {
		path := a.stickyPath()
		if path == "" {
			path = locales.NotSelected()
		}
		destinationRow(c, iconFile, locales.SettingsDestination(), locales.SettingsDestinationHint(), path, func() {
			if sticky.IsPath(a.path) && a.path != path {
				settingsLink(c, locales.UseCurrentSticky(), func() { a.setDefaultSticky(a.path) })
			}
			if v.prefs.Path != "" {
				settingsLink(c, locales.RestoreDefault(), func() { a.setDefaultSticky("") })
			}
			ui.Button(c, locales.SettingsChange()).Label(locales.SettingsChooseSticky()).Disabled(a.busy).OnClick(a.chooseStickyFile)
		})
		settingsError(c, v.pathError)
		if runtime.GOOS == "windows" {
			settingsLine(c)
			settingsRow(c, locales.SettingsHotkey(), "", func() {
				shortcut := defaultStickyShortcut
				if v.prefs.Shortcut != nil {
					shortcut = *v.prefs.Shortcut
				}
				label := shortcut
				if label == "" {
					label = locales.SettingsDisabled()
				}
				ui.Button(c, label).Label(locales.SettingsHotkey()).OnClick(func() {
					a.showSettingsInfo(locales.SettingsHotkey(), locales.SettingsRecord())
					a.recordingShortcut = true
					v.shortcutInput = shortcut
				})
			})
			settingsError(c, v.settingsError)
		}
	})
	if runtime.GOOS != "windows" {
		return
	}
	settingsGroup(c, locales.PageClipping(), func() {
		destinationRow(c, iconFolder, locales.SettingsFolder(), locales.SettingsFolderHint(), a.clippingPath, func() {
			if a.clippingCustom || a.clippingError != "" {
				settingsLink(c, locales.RestoreDefault(), func() {
					if !a.busy {
						a.refreshClippingSettings(clipapp.SetDesktopDirectory(""))
					}
				})
			}
			ui.Button(c, locales.SettingsChange()).Label(locales.ChooseFolder()).Disabled(a.busy).OnClick(a.chooseClippingDirectory)
		})
		settingsError(c, a.clippingError)
	})
	settingsGroup(c, locales.SettingsBrowser(), func() {
		if a.clippingStatus == nil {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Padding(13, 0).Gap(8).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(4).Children(func() {
					ui.Text(c, "GoNotes Web Clipper").FontSize(14).Wrap()
					green := ui.Hex("#238263")
					if c.Theme().Dark {
						green = ui.Hex("#7fdab3")
					}
					ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Box(c).Size(7, 7).Radius(4).Background(green)
						ui.Text(c, locales.SettingsRegistered()).TextColor(green).FontSize(12).Wrap()
					})
				})
				a.guideLink(c)
			})
			return
		}
		settingsRow(c, "GoNotes Web Clipper", a.clippingStatus.Error(), func() {
			ui.Column(c).AlignItems(ui.End).Gap(2).Children(func() {
				ui.Button(c, locales.RegisterProtocol()).OnClick(func() {
					err := clipapp.RegisterDesktopProtocol(true)
					a.refreshClippingSettings(err)
					if err == nil && a.clippingStatus == nil && a.clippingError == "" {
						a.notice(locales.ProtocolRegistered())
					}
				})
				a.guideLink(c)
			})
		})
	})
}

func (a *App) guideLink(c *ui.Context) {
	settingsLink(c, locales.SettingsGuide(), func() { a.showSettingsInfo("GoNotes Web Clipper", locales.SettingsGuideText()) })
}

func destinationRow(c *ui.Context, icon *ui.SVG, label, detail, path string, controls func()) {
	ui.Column(c).FillWidth().Padding(12, 0).Gap(5).Children(func() {
		ui.Text(c, label).FontSize(14).FontWeight(500)
		ui.Text(c, detail).TextColor(c.Theme().TextMuted).FontSize(12).Wrap()
		r := ui.Row(c).FillWidth().Gap(7).AlignItems(ui.Center)
		w, _ := c.Size()
		if w < 680 {
			r.Column().AlignItems(ui.Stretch)
		}
		r.Children(func() {
			if w >= 680 {
				ui.Icon(c, icon).Size(15, 15).TextColor(c.Theme().TextMuted).Shrink(0)
			}
			ui.Text(c, path).Grow(1).MinWidth(0).TextColor(c.Theme().TextMuted).FontSize(12).Wrap()
			ui.Row(c).AlignItems(ui.Center).Gap(5).Children(controls)
		})
	})
}

func settingsError(c *ui.Context, msg string) {
	if msg != "" {
		ui.Text(c, msg).TextColor(c.Theme().Danger).FillWidth().Wrap().Padding(0, 0, 8, 0)
	}
}

func (a *App) chooseStickyFile() {
	if a.busy {
		return
	}
	opts := mygo.OpenDialogOptions{Parent: a.win, Title: locales.SettingsChooseSticky(), Filters: []mygo.FileFilter{{Name: locales.Sticky(), Extensions: []string{"md"}}}}
	a.startBusy()
	go func() {
		paths, err := openDialog(opts)
		a.finish(func() {
			if err != nil {
				a.notice(err.Error())
			} else if len(paths) > 0 {
				a.setDefaultSticky(paths[0])
			}
		})
	}()
}

func (a *App) shortcutEditor(c *ui.Context) {
	v := &a.capture
	apply := func() {
		a.applyStickyShortcut()
		if v.settingsError == "" {
			a.settingsPopup = false
		}
	}
	ui.TextInput(c, &v.shortcutInput).FillWidth().AutoFocus().Label(locales.CaptureShortcut()).Placeholder(locales.LeaveBlankToDisable()).HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputKeyDown || ev.Mods&(ui.Ctrl|ui.Alt|ui.Super) == 0 {
			return false
		}
		if ev.Key >= ui.KeyA && ev.Key <= ui.KeyZ || ev.Key >= ui.Key0 && ev.Key <= ui.Key9 || ev.Key >= ui.KeyF1 && ev.Key <= ui.KeyF12 {
			v.shortcutInput = strings.ReplaceAll(ui.ShortcutText(ev.Mods, ev.Key), " ", "")
			return true
		}
		return false
	}).OnSubmit(apply)
	settingsError(c, v.settingsError)
	ui.Row(c).FillWidth().Gap(8).Children(func() {
		ui.Button(c, locales.Clear()).OnClick(func() { v.shortcutInput = "" })
		ui.Spacer(c)
		ui.Button(c, locales.Cancel()).OnClick(func() { a.settingsPopup = false })
		ui.Button(c, locales.Apply()).OnClick(apply)
	})
}

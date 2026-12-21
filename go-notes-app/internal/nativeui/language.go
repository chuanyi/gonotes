package nativeui

import "go-notes-app/locales"

func (a *App) refreshLanguage() {
	if a.win != nil && !a.win.IsDestroyed() {
		a.updateTitle()
		a.installMenu()
	}
	if win := a.capture.win; win != nil && !win.IsDestroyed() {
		win.SetTitle(locales.CaptureTitle())
	}
	if a.tray != nil {
		a.tray.SetToolTip(locales.TrayTip())
	}
}

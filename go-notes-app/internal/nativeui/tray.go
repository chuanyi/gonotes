package nativeui

import (
	"github.com/egoist/mygo"

	"go-notes-app/assets"
	"go-notes-app/locales"
)

func (a *App) setupTray() error {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		Icon: assets.IconPNG, ToolTip: locales.TrayTip(),
	})
	if err != nil {
		return err
	}
	a.tray = tray
	tray.OnClick(a.openWindow)
	tray.OnRightClick(func() {
		tray.SetMenu(a.trayMenu())
		defer tray.SetMenu(nil)
		tray.PopUpMenu()
	})
	return nil
}

func (a *App) trayMenu() *mygo.Menu {
	newItem := func(label string, action func()) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { action() }}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		newItem(locales.ShowMainWindow(), a.openWindow),
		newItem(locales.HideMainWindow(), func() { a.win.Hide() }),
		mygo.Separator(),
		newItem(locales.QuickNote(), a.openStickyCapture),
		newItem(locales.OpenGlobalSticky(), func() { a.openWindow(); a.openGlobalSticky() }),
		mygo.Separator(),
		newItem(locales.QuitGoNotes(), mygo.App.Quit),
	})
}

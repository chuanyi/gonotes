package nativeui

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"go-notes-app/locales"
)

func (a *App) openExternalLink(href string) {
	if err := mygo.Shell.OpenExternal(href); err != nil {
		a.notifyError(locales.OpenLinkFailed(), err)
	}
}

func (a *App) openLinkedFile(path string) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		a.notice(locales.LinkedFileNotFound(filepath.Base(path)))
		return
	}
	if err := mygo.Shell.OpenPath(path); err != nil {
		a.notifyError(locales.LinkedFileOpenFailed(), err)
	}
}

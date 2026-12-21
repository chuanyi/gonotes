package nativeui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/internal/services"
	"go-notes-app/locales"
)

// updateController is the slice of the updater the settings page uses.
// Keeping it behind an interface lets the page's tests record what it asks
// for without registering the updater plugin (which panics until mygo.Use
// has run) or touching the network.
type updateController interface {
	Preferences() services.UpdatePreferences
	SetAutomaticChecks(bool)
	SetAutomaticDownloads(bool)
	Check()
}

// liveUpdates is the controller once the updater plugin is registered: the
// page's preferences and actions go through the services bridge, which reads
// the plugin's state and asks it to check.
type liveUpdates struct{ svc services.App }

func (u liveUpdates) Preferences() services.UpdatePreferences { return u.svc.UpdatePreferences() }
func (u liveUpdates) SetAutomaticChecks(on bool)              { u.svc.SetAutomaticChecks(on) }
func (u liveUpdates) SetAutomaticDownloads(on bool)           { u.svc.SetAutomaticDownloads(on) }
func (u liveUpdates) Check()                                  { u.svc.CheckForUpdates() }

// unavailableUpdates stands in before the plugin is registered, and in
// headless tests. It reports the running version but offers no checks.
type unavailableUpdates struct{}

func (unavailableUpdates) Preferences() services.UpdatePreferences {
	return services.UpdatePreferences{
		Version:         mygo.App.Version(),
		Enabled:         false,
		AutomaticChecks: true,
	}
}

func (unavailableUpdates) SetAutomaticChecks(bool)    {}
func (unavailableUpdates) SetAutomaticDownloads(bool) {}
func (unavailableUpdates) Check()                     {}

// updateSettings is the settings page's 应用更新 tab: the running version,
// when it last checked, a button to check now, and the two automatic
// preferences. The switches read the preference into a local each frame, so
// the next frame shows whatever the updater stored.
func (a *App) updateSettings(c *ui.Context) {
	t := c.Theme()
	prefs := a.updates.Preferences()
	if !prefs.Enabled {
		settingsRow(c, locales.AppUpdates(), locales.UpdatesDisabled(), func() {})
		return
	}
	settingsRow(c, "GoNotes "+prefs.Version, locales.LastUpdateCheck(formatLastCheck(prefs.LastCheck)), func() {
		if ui.Button(c, locales.CheckForUpdates()).Clicked() {
			a.updates.Check()
		}
	})
	settingsLine(c)
	autoChecks := prefs.AutomaticChecks
	settingsRow(c, locales.AutomaticChecks(), locales.AutomaticChecksDetail(), func() {
		if ui.Switch(c, &autoChecks).Label(locales.AllowAutomaticChecks()).Changed() {
			a.updates.SetAutomaticChecks(autoChecks)
			a.invalidate()
		}
	})
	settingsLine(c)
	autoDownloads := prefs.AutomaticDownloads
	settingsRow(c, locales.AutomaticDownloads(), locales.AutomaticDownloadsDetail(), func() {
		if ui.Switch(c, &autoDownloads).Label(locales.AllowAutomaticDownloads()).Changed() {
			a.updates.SetAutomaticDownloads(autoDownloads)
			a.invalidate()
		}
	})
	ui.Text(c, locales.UpdatesProvenance()).FontSize(11.5).TextColor(t.TextMuted).Wrap().Padding(0, 4)
}

// formatLastCheck turns the stored RFC3339 timestamp into the local
// wall-clock time the settings page shows. An empty value means no check has
// finished yet; an unparsable one is shown as-is rather than hidden.
func formatLastCheck(s string) string {
	if s == "" {
		return locales.NeverChecked()
	}
	last, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return last.Local().Format("2006-01-02 15:04")
}

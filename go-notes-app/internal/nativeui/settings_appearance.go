package nativeui

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"go-notes-app/locales"
)

const systemTheme = 2

func (a *App) readSystemTheme() {
	if !a.followTheme || !mygo.App.IsReady() {
		return
	}
	a.themeMode = 0
	if mygo.Theme.IsDark() {
		a.themeMode = 1
	}
}

func (a *App) setThemeChoice(mode int) {
	a.followTheme = mode == systemTheme
	if a.followTheme {
		a.themePreference = ""
		a.syncAppearance()
		a.readSystemTheme()
	} else {
		a.themeMode = mode
		a.themePreference = []string{"light", "dark"}[mode]
	}
	a.invalidate()
}

func (a *App) chooseTheme(mode int) {
	a.setThemeChoice(mode)
	a.persistAppearance()
}

func (a *App) resetVisuals() {
	a.fontSize, a.lineHeight = 16, 1.75
	a.cardOpacityPref, a.cardBlurPref = defaultCardOpacity, defaultCardBlur
	a.setThemeChoice(systemTheme)
	a.applyCardBlur()
	if err := saveAppearance(a.appearancePrefs()); err != nil {
		a.notice(locales.AppearanceSaveFailed(err.Error()))
		return
	}
	a.notice(locales.SettingsResetDone())
}

func (a *App) visualSettings(c *ui.Context) {
	t := c.Theme()
	settingsSection(c, locales.Theme(), func() {
		ui.Row(c).FillWidth().Gap(14).Children(func() {
			for _, choice := range []struct {
				id    int
				label string
			}{{systemTheme, locales.FollowSystem()}, {0, locales.Light()}, {1, locales.Dark()}} {
				selected := a.followTheme && choice.id == systemTheme || !a.followTheme && choice.id == a.themeMode
				b := ui.ButtonBase(c).Label(choice.label).AccessSelected(selected).Grow(1).Basis(0).MinWidth(0).Column().AlignItems(ui.Center).Gap(8)
				b.OnClick(func() { a.chooseTheme(choice.id) }).Children(func() {
					color := t.Text
					scene := ui.Box(c).Height(84).FillWidth().Radius(11).Padding(4)
					if selected {
						scene.Border(2, t.Accent)
						color = t.Accent
					} else if b.Hovered() {
						scene.Border(1, t.TextMuted)
					}
					scene.Children(func() {
						ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) { drawThemePreview(p, r, choice.id, selected) })
					})
					ui.Text(c, choice.label).FontSize(13).TextColor(color)
				})
			}
		})
	})
	settingsGroup(c, locales.Editor(), func() {
		settingsRow(c, locales.SettingsSize(), "", func() {
			value := a.fontSize
			if settingsSlider(c, locales.FontSize(), &value, 12, 22, 1, fmt.Sprintf("%.0f px", value)) {
				a.fontSize = value
				a.persistAppearance()
			}
		})
		from, to := ui.Hex("#e2ebfc"), ui.Hex("#eee6fa")
		if t.Dark {
			from, to = ui.Hex("#2f3c4e"), ui.Hex("#413956")
		}
		opacity := float32(a.cardOpacity())
		if a.cardBlur() == "none" {
			opacity = 1
		}
		ui.Column(c).FillWidth().Radius(8).Gradient(from, to, 125).Children(func() {
			ui.Column(c).FillWidth().Radius(8).Background(t.Background.Alpha(opacity)).Padding(11, 15).Gap(3).Children(func() {
				ui.Text(c, locales.SettingsSampleTitle()).FontSize(float32(a.fontSize) * 1.1).FontWeight(650)
				ui.Text(c, locales.SettingsSample()).FontSize(float32(a.fontSize)).LineHeight(float32(a.lineHeight)).Wrap()
			})
		})
		ui.Box(c).Height(12)
		settingsLine(c)
		settingsRow(c, locales.FileNameHeading(), locales.SettingsTitleHint(), func() {
			if ui.Switch(c, &a.fileNameHeading).Label(locales.FileNameHeadingToggle()).Changed() {
				if err := a.saveSession(); err != nil {
					a.fileNameHeading = !a.fileNameHeading
					a.notice(locales.SaveFailed() + " " + err.Error())
				}
			}
		})
	})
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		arrow := iconChevron
		if a.settingsMore {
			arrow = iconChevronDown
		}
		ui.ButtonBase(c).Label(locales.SettingsMore()).Row().Gap(6).Padding(6, 0).AlignItems(ui.Center).OnClick(func() { a.settingsMore = !a.settingsMore; a.settingsReveal = a.settingsMore }).Children(func() {
			ui.Icon(c, arrow).Size(15, 15).TextColor(t.TextMuted)
			ui.Text(c, locales.SettingsMore()).TextColor(t.TextMuted)
		})
		ui.Spacer(c)
		settingsLink(c, locales.SettingsReset(), a.resetVisuals)
	})
	if !a.settingsMore {
		return
	}
	settingsGroup(c, "", func() {
		settingsRow(c, locales.LineHeight(), "", func() {
			value := a.lineHeight
			if settingsSlider(c, locales.LineHeight(), &value, 1.4, 2.2, .05, fmt.Sprintf("%.2f", value)) {
				a.lineHeight = value
				a.persistAppearance()
			}
		})
		settingsLine(c)
		settingsRow(c, locales.BackgroundMaterial(), "", func() {
			options := []string{locales.None(), locales.Subtle(), locales.Medium(), locales.Strong()}
			selected := options[cardBlurIndex(a.cardBlur())]
			if ui.Select(c, &selected, options).Label(locales.BackgroundMaterial()).Width(130).Changed() {
				for i, v := range options {
					if selected == v {
						a.setCardBlur(cardBlurChoices[i].id)
					}
				}
			}
		})
		settingsLine(c)
		detail := ""
		if a.cardBlur() == "none" {
			detail = locales.SettingsOpaque()
		}
		settingsRow(c, locales.CardOpacity(), detail, func() {
			if detail != "" {
				ui.Text(c, "100%")
				return
			}
			value := a.cardOpacity()
			if settingsSlider(c, locales.CardOpacity(), &value, minCardOpacity, 1, .01, fmt.Sprintf("%.0f%%", value*100)) {
				a.setCardOpacity(value)
			}
		})
	})
	if a.settingsReveal {
		a.settingsReveal = false
		ui.Box(c).Height(1).ScrollIntoView()
	}
}

func settingsSlider(c *ui.Context, label string, v *float64, lo, hi, step float64, text string) bool {
	ui.Text(c, text).TextColor(c.Theme().TextMuted).FontSize(13)
	return ui.Slider(c, v, lo, hi).Step(step).Width(146).Label(label).Changed()
}

// Each thumbnail is drawn at its actual size; system mode shows both palettes.
func drawThemePreview(p *ui.Painter, r ui.Rect, mode int, selected bool) {
	draw := func(dark bool) {
		bg, paper, rail, ink, line, highlight := "#d9d4f7", "#ffffff", "#f3f2fa", "#777582", "#dedde8", "#cec1f6"
		if dark {
			bg, paper, rail, ink, line, highlight = "#444766", "#22232b", "#2f303a", "#c8c8d1", "#50505d", "#69549c"
		}
		fill := func(x, y, w, h, rad float32, col string) {
			p.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: w, H: h}, ui.Hex(col), rad)
		}
		fill(0, 0, r.W, r.H, 8, bg)
		w := r.W * .82
		fill(.09*r.W, 13, w, r.H, 6, paper)
		fill(.09*r.W, 13, w*.31, r.H, 6, rail)
		for i := range 3 {
			col := line
			if i == 0 {
				col = highlight
			}
			fill(.13*r.W, 26+float32(i)*13, .17*r.W, 6, 2, col)
		}
		fill(.41*r.W, 27, .25*r.W, 5, 2, ink)
		fill(.41*r.W, 41, .38*r.W, 5, 2, line)
		fill(.41*r.W, 51, .34*r.W, 5, 2, line)
		fill(.41*r.W, 61, .25*r.W, 5, 2, line)
	}
	p.Clip(r, 8, func() {
		draw(mode == 1)
		if mode == systemTheme {
			var path ui.Path
			path.MoveTo(r.X+r.W*.6, r.Y)
			path.LineTo(r.X+r.W, r.Y)
			path.LineTo(r.X+r.W, r.Y+r.H)
			path.LineTo(r.X+r.W*.4, r.Y+r.H)
			path.Close()
			p.ClipPath(&path, func() { draw(true) })
		}
		if selected {
			x, y := r.X+r.W-16, r.Y+15
			p.Fill(ui.Rect{X: x - 9, Y: y - 9, W: 18, H: 18}, ui.Hex("#7452d4"), 9)
			p.StrokePolyline([][2]float32{{x - 4, y}, {x - 1, y + 3}, {x + 5, y - 3}}, 2, ui.Hex("#ffffff"))
		}
	})
}

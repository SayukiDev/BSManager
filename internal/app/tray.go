package app

import (
	"BSManager/log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (a *App) startTray(icon []byte) {
	if len(icon) == 0 {
		log.Warn("tray icon is empty, tray disabled")
		return
	}
	menu := application.NewMenu()
	menu.Add("BSManager を開く").OnClick(func(*application.Context) {
		a.showWindow()
	})
	menu.AddSeparator()
	menu.Add("終了").OnClick(func(*application.Context) {
		a.app.Quit()
	})

	tray := a.app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip(appName)
	tray.SetMenu(menu)
	tray.OnDoubleClick(a.showWindow)
}

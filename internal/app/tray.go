package app

import (
	"BSManager/log"
	"runtime"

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
	tray.SetLabel(appName)
	tray.SetTooltip(appName)
	tray.SetMenu(menu)
	tray.OnDoubleClick(a.showWindow)
	if runtime.GOOS == "linux" {
		// StatusNotifierItem にはダブルクリックの通知がないため、クリックで開く
		tray.OnClick(a.showWindow)
	}
}

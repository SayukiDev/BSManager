package main

import (
	"BSManager/internal/app"
	"BSManager/internal/service"
	"BSManager/log"
	"BSManager/pkg/steamvr"
	"BSManager/settings"
	"embed"
	"os"
	"path/filepath"
	"slices"

	"go.uber.org/zap"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if steamvr.Helper(os.Args[1:]) {
		return
	}
	if slices.Contains(os.Args[1:], service.SteamVRLaunchArg) {
		if err := app.StartBackground(); err != nil {
			os.Exit(1)
		}
		return
	}
	dir, err := settings.DefaultDir()
	if err != nil {
		log.ErrorE("config dir unavailable", zap.Error(err))
	}
	if err := log.SetCrashLog(filepath.Join(dir, log.CrashLogFileName)); err != nil {
		log.Warn("set crash log failed", zap.Error(err))
	}

	if err := log.SetLogFile(filepath.Join(dir, log.LogFileName)); err != nil {
		log.Error("open log file failed", zap.Error(err))
	}
	sets := settings.NewSettings()
	settingsPath := filepath.Join(dir, settings.FileName)
	if err := sets.Load(settingsPath); err != nil {
		log.Error("load settings failed", zap.String("path", settingsPath), zap.Error(err))
	}
	c := sets.GetContent()
	log.SetLogLevel(c.LogLevel)
	svc := service.NewService(sets)
	if err := app.Run(svc, assets, trayIcon); err != nil {
		log.Error("wails run error", zap.Error(err))
	}
}

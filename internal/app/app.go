package app

import (
	"BSManager/internal/service"
	"BSManager/log"
	"context"
	"io/fs"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"go.uber.org/zap"
)

const (
	appName          = "BSManager"
	appDescription   = "SteamVR の起動状態に合わせて Lighthouse ベースステーションの電源を管理するツール"
	singleInstanceID = "b7c9e5d2-4f61-4a8e-9c3b-2d7f0e1a6b58"
	windowName       = "main"
	windowWidth      = 1200
	windowHeight     = 860
	windowMinWidth   = 800
	windowMinHeight  = 500
	shutdownTimeout  = 3 * time.Second
)

type App struct {
	app      *application.App
	svc      *service.Service
	windowMu sync.Mutex
}

func Run(svc *service.Service, assets fs.FS, trayIcon []byte) error {
	a := &App{svc: svc}
	a.app = application.New(application.Options{
		Name:        appName,
		Description: appDescription,
		Services: []application.Service{
			application.NewService(a),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		OnShutdown: a.shutdown,
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: singleInstanceID,
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if isBackground(data.Args) {
					return
				}
				a.showWindow()
			},
		},
	})

	svc.SetOnStatusChanging(func(on bool) {
		a.emit(EventPowerChanging, on)
	})
	svc.SetOnStatusChanged(func(on bool) {
		a.emit(EventPowerChanged, on)
	})
	svc.SetOnScanUpdate(func() {
		a.emit(EventScanUpdate)
	})
	svc.SetOnScanStopped(func(err error) {
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		a.emit(EventScanStopped, msg)
	})

	a.startTray(trayIcon)
	if !isBackground(os.Args[1:]) {
		a.showWindow()
	}
	return a.app.Run()
}

func (a *App) ServiceStartup(context.Context, application.ServiceOptions) error {
	if !a.svc.Sets.Setuped {
		return nil
	}
	go func() {
		if err := a.svc.Start(); err != nil {
			log.Error("start error", zap.Error(err))
			a.emit(EventError, "start: "+err.Error())
		}
	}()
	return nil
}

func (a *App) shutdown() {
	log.Info("shutdown")
	a.svc.Shutdown(shutdownTimeout)
	log.Close()
}

func (a *App) showWindow() {
	a.windowMu.Lock()
	defer a.windowMu.Unlock()
	if w, ok := a.app.Window.GetByName(windowName); ok {
		if w.IsMinimised() {
			w.UnMinimise()
		}
		w.Show().Focus()
		return
	}
	w := a.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      windowName,
		Title:     appName,
		Width:     windowWidth,
		Height:    windowHeight,
		MinWidth:  windowMinWidth,
		MinHeight: windowMinHeight,
		Frameless: true,
		URL:       "/",
	})
	w.RegisterHook(events.Common.WindowClosing, func(*application.WindowEvent) {
		releaseWebview(w)
	})
	w.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		log.Info("window closed, running in background")
	})
}

func (a *App) emit(name string, data ...any) {
	a.app.Event.Emit(name, data...)
}

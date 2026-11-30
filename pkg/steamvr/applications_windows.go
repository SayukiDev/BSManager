//go:build windows

package steamvr

import (
	"fmt"
	"runtime"

	"github.com/ebitengine/purego"
)

const (
	appUtility             int32 = 4
	applicationsFnTable          = "FnTable:IVRApplications_007"
	fnAddManifest                = 0
	fnIsInstalled                = 2
	fnSetAutoLaunch              = 17
	fnGetAutoLaunch              = 18
	applicationsFnTableLen       = fnGetAutoLaunch + 1
)

type applications struct {
	addManifest   func(path string, temporary bool) int32
	isInstalled   func(key string) bool
	setAutoLaunch func(key string, enable bool) int32
	getAutoLaunch func(key string) bool
}

func withApplications(fn func(a *applications) error) error {
	mu.Lock()
	defer mu.Unlock()
	if err := load(); err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var code int32
	vrInitInternal(&code, appUtility)
	if code != 0 {
		return fmt.Errorf("steamvr: init error %d", code)
	}
	defer vrShutdownInternal()

	table := vrGetGenericInterface(applicationsFnTable, &code)
	if code != 0 || table == nil {
		return fmt.Errorf("steamvr: applications interface error %d", code)
	}
	fns := (*[applicationsFnTableLen]uintptr)(table)

	var a applications
	purego.RegisterFunc(&a.addManifest, fns[fnAddManifest])
	purego.RegisterFunc(&a.isInstalled, fns[fnIsInstalled])
	purego.RegisterFunc(&a.setAutoLaunch, fns[fnSetAutoLaunch])
	purego.RegisterFunc(&a.getAutoLaunch, fns[fnGetAutoLaunch])
	return fn(&a)
}

func autoLaunch(appKey string) (bool, error) {
	enabled := false
	err := withApplications(func(a *applications) error {
		enabled = a.isInstalled(appKey) && a.getAutoLaunch(appKey)
		return nil
	})
	return enabled, err
}

func setAutoLaunch(manifestPath, appKey string, enable bool) error {
	return withApplications(func(a *applications) error {
		if !a.isInstalled(appKey) {
			if !enable {
				return nil
			}
			if code := a.addManifest(manifestPath, false); code != 0 {
				return fmt.Errorf("steamvr: add manifest error %d", code)
			}
		}
		if code := a.setAutoLaunch(appKey, enable); code != 0 {
			return fmt.Errorf("steamvr: set auto launch error %d", code)
		}
		return nil
	})
}

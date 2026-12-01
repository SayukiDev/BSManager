//go:build windows || linux

package steamvr

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/SayukiDev/openvr-go/openvr"
)

var (
	mu     sync.Mutex
	loaded bool
)

func session(appType openvr.EVRApplicationType, fn func() error) error {
	mu.Lock()
	defer mu.Unlock()
	if err := load(); err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := openvr.Init(appType); err != nil {
		if errors.Is(err, openvr.VRInitErrorInitNoServerForBackgroundApp) {
			return ErrNotRunning
		}
		return fmt.Errorf("steamvr: init: %w", err)
	}
	defer openvr.Shutdown()
	return fn()
}

func query() (Devices, error) {
	var d Devices
	err := session(openvr.VRApplicationBackground, func() error {
		sys := openvr.VRSystem()
		if sys == nil {
			return errors.New("steamvr: system interface is not available")
		}
		for i := openvr.TrackedDeviceIndex(0); i < openvr.MaxTrackedDeviceCount; i++ {
			if !sys.IsTrackedDeviceConnected(i) {
				continue
			}
			switch sys.GetTrackedDeviceClass(i) {
			case openvr.TrackedDeviceClassHMD:
				if sys.GetTrackedDeviceActivityLevel(i) == openvr.DeviceActivityLevelStandby {
					d.StandbyHMDs++
				} else {
					d.HMDs++
				}
			case openvr.TrackedDeviceClassController:
				d.Controllers++
			case openvr.TrackedDeviceClassGenericTracker:
				d.Trackers++
			case openvr.TrackedDeviceClassTrackingReference:
				d.References++
			}
		}
		return nil
	})
	if err != nil {
		return Devices{}, err
	}
	return d, nil
}

func load() error {
	if loaded {
		return nil
	}
	path, err := libraryPath()
	if err != nil {
		return err
	}
	if err := openvr.SetLibraryPath(path); err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if err := openvr.Load(); err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	loaded = true
	return nil
}

func libraryPath() (string, error) {
	base, err := vrPathDir()
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	raw, err := os.ReadFile(filepath.Join(base, "openvr", "openvrpaths.vrpath"))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	var paths struct {
		Runtime []string `json:"runtime"`
	}
	if err := json.Unmarshal(raw, &paths); err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	for _, r := range paths.Runtime {
		p := filepath.Join(r, "bin", libraryDir, libraryName)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", ErrUnavailable
}

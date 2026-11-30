//go:build windows

package steamvr

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	appBackground   int32 = 3
	initNoServer    int32 = 121
	systemFnTable         = "FnTable:IVRSystem_022"
	maxDevices            = 64
	fnActivityLevel       = 15
	fnDeviceClass         = 19
	fnIsConnected         = 20
	fnTableEntries        = fnIsConnected + 1
	classHMD        int32 = 1
	classControl    int32 = 2
	classTracker    int32 = 3
	classReference  int32 = 4
	levelStandby    int32 = 3
)

var (
	mu                    sync.Mutex
	loaded                bool
	vrInitInternal        func(code *int32, appType int32) uintptr
	vrShutdownInternal    func()
	vrGetGenericInterface func(version string, code *int32) unsafe.Pointer
)

func query() (Devices, error) {
	mu.Lock()
	defer mu.Unlock()
	if err := load(); err != nil {
		return Devices{}, err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var code int32
	vrInitInternal(&code, appBackground)
	if code == initNoServer {
		return Devices{}, ErrNotRunning
	}
	if code != 0 {
		return Devices{}, fmt.Errorf("steamvr: init error %d", code)
	}
	defer vrShutdownInternal()

	table := vrGetGenericInterface(systemFnTable, &code)
	if code != 0 || table == nil {
		return Devices{}, fmt.Errorf("steamvr: system interface error %d", code)
	}
	fns := (*[fnTableEntries]uintptr)(table)

	var d Devices
	for i := uintptr(0); i < maxDevices; i++ {
		connected, _, _ := purego.SyscallN(fns[fnIsConnected], i)
		if byte(connected) == 0 {
			continue
		}
		class, _, _ := purego.SyscallN(fns[fnDeviceClass], i)
		switch int32(class) {
		case classHMD:
			level, _, _ := purego.SyscallN(fns[fnActivityLevel], i)
			if int32(level) == levelStandby {
				d.StandbyHMDs++
			} else {
				d.HMDs++
			}
		case classControl:
			d.Controllers++
		case classTracker:
			d.Trackers++
		case classReference:
			d.References++
		}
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
	h, err := syscall.LoadLibrary(path)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	procs := make(map[string]uintptr, 3)
	for _, name := range []string{"VR_InitInternal", "VR_ShutdownInternal", "VR_GetGenericInterface"} {
		p, err := syscall.GetProcAddress(h, name)
		if err != nil {
			_ = syscall.FreeLibrary(h)
			return fmt.Errorf("%w: %s: %v", ErrUnavailable, name, err)
		}
		procs[name] = p
	}
	purego.RegisterFunc(&vrInitInternal, procs["VR_InitInternal"])
	purego.RegisterFunc(&vrShutdownInternal, procs["VR_ShutdownInternal"])
	purego.RegisterFunc(&vrGetGenericInterface, procs["VR_GetGenericInterface"])
	loaded = true
	return nil
}

func libraryPath() (string, error) {
	base, err := os.UserCacheDir()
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
		p := filepath.Join(r, "bin", "win64", "openvr_api.dll")
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", ErrUnavailable
}

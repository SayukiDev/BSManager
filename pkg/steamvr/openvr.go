//go:build windows || linux

package steamvr

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/SayukiDev/openvr-go/openvr"
)

const trackingSystemLighthouse = "lighthouse"

const (
	// 接続中にイベントを読んで、SteamVR の終了と vrserver の異常終了に気づく間隔。
	pumpInterval = time.Second
	// Shutdown の直後に同じプロセスからつなぎ直すと、vrserver が古い接続の
	// 強制切断に新しい接続を巻き込む。つなぎ直す前にこれだけ空ける。
	settleDelay = 2 * time.Second
	// SteamVR が終了を知らせてから、終了しきるまでつなぎに行かない時間。
	quitCooldown = 10 * time.Second
)

// 接続と切断を繰り返すと、切断のたびに vrserver 側で破棄処理が走り、
// vrserver ごと落ちることがある。SteamVR が動いているあいだは
// VRApplicationBackground の接続を 1 本だけ張ったままにして、その上で状態を読む。
//
// OpenVR はスレッドセーフではないので、呼び出しはすべて worker の goroutine
// (OS スレッドに固定) で行う。
type worker struct {
	reqs chan request

	// 以下は worker の goroutine だけが触る。
	loaded       bool
	connected    bool
	lastShutdown time.Time
	notBefore    time.Time // これより前は Init を試さない
	holdErr      error     // notBefore までのあいだ返すエラー
	failures     int       // ErrNotRunning 以外で Init に失敗し続けた回数
}

type request struct {
	fn   func(w *worker) error
	done chan error
}

var (
	once sync.Once
	wk   *worker
)

// do は fn を worker の goroutine で実行する。
func do(fn func(w *worker) error) error {
	once.Do(func() {
		wk = &worker{reqs: make(chan request)}
		go wk.run()
	})
	r := request{fn: fn, done: make(chan error, 1)}
	wk.reqs <- r
	return <-r.done
}

func (w *worker) run() {
	runtime.LockOSThread()
	t := time.NewTicker(pumpInterval)
	defer t.Stop()
	for {
		select {
		case r := <-w.reqs:
			r.done <- r.fn(w)
		case <-t.C:
			w.pump()
		}
	}
}

// connect は VRApplicationBackground の接続がなければ張る。
func (w *worker) connect() error {
	if w.connected {
		return nil
	}
	if time.Now().Before(w.notBefore) {
		return w.holdErr
	}
	if err := w.init(openvr.VRApplicationBackground); err != nil {
		if errors.Is(err, ErrNotRunning) {
			w.failures = 0
			return err
		}
		// 壊れかけの SteamVR に何度もつなぎに行かない。
		w.failures++
		wait := 10 * time.Second
		if w.failures > 1 {
			wait = 30 * time.Second
		}
		w.hold(wait, err)
		return err
	}
	w.failures = 0
	w.connected = true
	return nil
}

func (w *worker) init(appType openvr.EVRApplicationType) error {
	if err := w.load(); err != nil {
		return err
	}
	if d := settleDelay - time.Since(w.lastShutdown); d > 0 {
		time.Sleep(d)
	}
	if err := openvr.Init(appType); err != nil {
		if errors.Is(err, openvr.VRInitErrorInitNoServerForBackgroundApp) {
			return ErrNotRunning
		}
		return fmt.Errorf("steamvr: init: %w", err)
	}
	return nil
}

func (w *worker) shutdown() {
	openvr.Shutdown()
	w.connected = false
	w.lastShutdown = time.Now()
}

func (w *worker) hold(d time.Duration, err error) {
	w.notBefore = time.Now().Add(d)
	w.holdErr = err
}

// pump はイベントを読み捨てながら、SteamVR の終了を見張る。
// VREvent_Quit を受けたら数秒以内に切断しないと、SteamVR にプロセスごと終了させられる。
func (w *worker) pump() {
	if !w.connected {
		return
	}
	sys := openvr.VRSystem()
	if sys == nil {
		w.shutdown()
		return
	}
	var ev openvr.VREvent
	for sys.PollNextEvent(&ev) {
		if ev.EventType == uint32(openvr.VREventQuit) {
			w.shutdown()
			w.hold(quitCooldown, ErrNotRunning)
			return
		}
	}
	if !alive(sys) {
		// vrserver がイベントなしで消えた (クラッシュなど)。
		w.shutdown()
		w.hold(quitCooldown, ErrNotRunning)
	}
}

// alive は vrserver との IPC がまだ通じているかを返す。
func alive(sys *openvr.IVRSystem) bool {
	var perr openvr.ETrackedPropertyError
	sys.GetBoolTrackedDeviceProperty(openvr.TrackedDeviceIndexHmd, openvr.PropWillDriftInYawBool, &perr)
	if perr == openvr.TrackedPropIPCReadFailure {
		return false
	}
	if s := openvr.VRSettings(); s != nil {
		var serr openvr.EVRSettingsError
		s.GetBool("steamvr", "enableHomeApp", &serr)
		if serr == openvr.VRSettingsErrorIPCFailed {
			return false
		}
	}
	return true
}

// exclusive は張ったままの接続をいったん切り、appType の短いセッションで fn を実行する。
func (w *worker) exclusive(appType openvr.EVRApplicationType, fn func() error) error {
	if w.connected {
		w.shutdown()
	}
	if err := w.init(appType); err != nil {
		return err
	}
	defer w.shutdown()
	return fn()
}

func session(appType openvr.EVRApplicationType, fn func() error) error {
	return do(func(w *worker) error {
		return w.exclusive(appType, fn)
	})
}

func query() (Devices, error) {
	var d Devices
	err := do(func(w *worker) error {
		if err := w.connect(); err != nil {
			return err
		}
		w.pump()
		if !w.connected {
			return ErrNotRunning
		}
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
				if isLighthouse(sys, i) {
					d.Controllers++
				}
			case openvr.TrackedDeviceClassGenericTracker:
				if isLighthouse(sys, i) {
					d.Trackers++
				}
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

// isLighthouse はデバイスが Lighthouse でトラッキングされているかを返す。
// Quest コントローラーや SlimeVR など他方式のデバイスを除外するために使う。
func isLighthouse(sys *openvr.IVRSystem, i openvr.TrackedDeviceIndex) bool {
	var perr openvr.ETrackedPropertyError
	name := sys.GetStringTrackedDeviceProperty(i, openvr.PropTrackingSystemNameString, &perr)
	return strings.EqualFold(name, trackingSystemLighthouse)
}

func (w *worker) load() error {
	if w.loaded {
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
	w.loaded = true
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

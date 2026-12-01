package basestation

import (
	"sync"
	"time"

	"tinygo.org/x/bluetooth"
)

type DeviceInfo struct {
	Name string
	Addr string
	RSSI int16
}

const stopAttempts = 5

var (
	stopRetryDelay = 50 * time.Millisecond
	stopWait       = time.Second
)

var (
	scanMu        sync.Mutex
	stopMu        sync.Mutex
	scanDone      chan struct{}
	scanTimer     *time.Timer
	found         = map[string]DeviceInfo{}
	sought        = map[string]chan struct{}{}
	onScanUpdate  = func() {}
	onScanStopped = func(error) {}
)

func SetOnScanUpdate(f func()) {
	if f == nil {
		f = func() {}
	}
	scanMu.Lock()
	onScanUpdate = f
	scanMu.Unlock()
}

func SetOnScanStopped(f func(error)) {
	if f == nil {
		f = func(error) {}
	}
	scanMu.Lock()
	onScanStopped = f
	scanMu.Unlock()
}

func Scanning(timeout time.Duration) error {
	scanMu.Lock()
	defer scanMu.Unlock()
	if scanDone == nil {
		if err := enable(); err != nil {
			return err
		}
		found = make(map[string]DeviceInfo, 4)
		scanDone = make(chan struct{})
		go scanLoop(scanDone)
	}
	if scanTimer != nil {
		scanTimer.Stop()
		scanTimer = nil
	}
	if timeout > 0 {
		done := scanDone
		scanTimer = time.AfterFunc(timeout, func() { _ = stopScan(done) })
	}
	return nil
}

func StopScanning() error {
	scanMu.Lock()
	done := scanDone
	scanMu.Unlock()
	if done == nil {
		return nil
	}
	return stopScan(done)
}

func IsScanning() bool {
	scanMu.Lock()
	defer scanMu.Unlock()
	return scanDone != nil
}

func GetBaseStation() []DeviceInfo {
	scanMu.Lock()
	defer scanMu.Unlock()
	list := make([]DeviceInfo, 0, len(found))
	for _, d := range found {
		list = append(list, d)
	}
	return list
}

func scanLoop(done chan struct{}) {
	notify := make(chan struct{}, 1)
	go func() {
		for {
			select {
			case <-done:
				return
			case <-notify:
			}
			scanMu.Lock()
			f := onScanUpdate
			scanMu.Unlock()
			_ = protect(func() error {
				f()
				return nil
			})
		}
	}()

	err := protect(func() error {
		return adapter.Scan(func(_ *bluetooth.Adapter, r bluetooth.ScanResult) {
			onScanResult(r, notify)
		})
	})

	scanMu.Lock()
	if scanDone == done {
		scanDone = nil
		if scanTimer != nil {
			scanTimer.Stop()
			scanTimer = nil
		}
	}
	f := onScanStopped
	scanMu.Unlock()
	close(done)
	_ = protect(func() error {
		f(err)
		return nil
	})
}

func onScanResult(r bluetooth.ScanResult, notify chan<- struct{}) {
	defer func() { _ = recover() }()
	if r.AdvertisementPayload == nil {
		return
	}
	sighted(normalize(r.Address.String()))
	name := r.LocalName()
	if !isBaseStationName(name) {
		return
	}
	addr := r.Address.String()
	scanMu.Lock()
	found[addr] = DeviceInfo{Name: name, Addr: addr, RSSI: r.RSSI}
	scanMu.Unlock()
	select {
	case notify <- struct{}{}:
	default:
	}
}

// seek は addr のアドバタイズを受信したときに閉じられるチャネルを返す。
// 使い終わったら cancel を呼ぶこと。
func seek(addr string) (seen <-chan struct{}, cancel func()) {
	ch := make(chan struct{})
	scanMu.Lock()
	sought[addr] = ch
	scanMu.Unlock()
	return ch, func() {
		scanMu.Lock()
		if sought[addr] == ch {
			delete(sought, addr)
		}
		scanMu.Unlock()
	}
}

func sighted(addr string) {
	scanMu.Lock()
	ch, ok := sought[addr]
	if ok {
		delete(sought, addr)
	}
	scanMu.Unlock()
	if ok {
		close(ch)
	}
}

func stopScan(done chan struct{}) error {
	stopMu.Lock()
	defer stopMu.Unlock()
	for range stopAttempts {
		select {
		case <-done:
			return nil
		default:
		}
		wait := stopWait
		if err := protect(adapter.StopScan); err != nil {
			wait = stopRetryDelay
		}
		select {
		case <-done:
			return nil
		case <-time.After(wait):
		}
	}
	select {
	case <-done:
		return nil
	default:
		return ErrScanStopTimeout
	}
}

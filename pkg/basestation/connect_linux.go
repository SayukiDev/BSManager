package basestation

import (
	"errors"
	"time"

	"github.com/godbus/dbus/v5"
	"tinygo.org/x/bluetooth"
)

var (
	ErrNotFound = errors.New("basestation: device not found")

	discoverTimeout = 15 * time.Second
)

// BlueZ は探索で見つけたデバイスにしか接続できず、未ペアリングのデバイスは
// 探索を止めてしばらくすると一覧から消える。その場合は見つかるまで探索してから繋ぎ直す。
func connect(addr string, target bluetooth.Address) (bluetooth.Device, error) {
	dev, err := adapter.Connect(target, bluetooth.ConnectionParams{})
	if err == nil || !isUnknownDevice(err) {
		return dev, err
	}
	if err := discover(addr); err != nil {
		return bluetooth.Device{}, err
	}
	return adapter.Connect(target, bluetooth.ConnectionParams{})
}

func isUnknownDevice(err error) bool {
	var derr dbus.Error
	if !errors.As(err, &derr) {
		return false
	}
	return derr.Name == "org.freedesktop.DBus.Error.UnknownObject" ||
		derr.Name == "org.freedesktop.DBus.Error.UnknownMethod"
}

func discover(addr string) error {
	seen, cancel := seek(addr)
	defer cancel()

	// 画面から開始された探索が動いていればそれに相乗りし、止めない
	scanMu.Lock()
	var own chan struct{}
	if scanDone == nil {
		own = make(chan struct{})
		scanDone = own
		go scanLoop(own)
	}
	scanMu.Unlock()
	if own != nil {
		defer func() { _ = stopScan(own) }()
	}

	t := time.NewTimer(discoverTimeout)
	defer t.Stop()
	select {
	case <-seen:
		return nil
	case <-own: // 探索が失敗して終了した (own が nil なら選ばれない)
		return ErrNotFound
	case <-t.C:
		return ErrNotFound
	}
}

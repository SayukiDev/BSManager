package basestation

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"tinygo.org/x/bluetooth"
)

var (
	serviceUUID  = bluetooth.NewUUID([16]byte{0x00, 0x00, 0x15, 0x23, 0x12, 0x12, 0xef, 0xde, 0x15, 0x23, 0x78, 0x5f, 0xea, 0xbc, 0xd1, 0x24})
	powerUUID    = bluetooth.NewUUID([16]byte{0x00, 0x00, 0x15, 0x25, 0x12, 0x12, 0xef, 0xde, 0x15, 0x23, 0x78, 0x5f, 0xea, 0xbc, 0xd1, 0x24})
	identifyUUID = bluetooth.NewUUID([16]byte{0x00, 0x00, 0x84, 0x21, 0x12, 0x12, 0xef, 0xde, 0x15, 0x23, 0x78, 0x5f, 0xea, 0xbc, 0xd1, 0x24})
)

const (
	namePrefix = "lhb-"

	powerSleep   byte = 0x00
	powerBooting byte = 0x01
	powerStandby byte = 0x02
	powerOn      byte = 0x0b
	identifyOn   byte = 0x01
)

var (
	ErrNoDevice               = errors.New("basestation: no device specified")
	ErrServiceNotFound        = errors.New("basestation: service not found")
	ErrCharacteristicNotFound = errors.New("basestation: characteristic not found")
	ErrDisconnected           = errors.New("basestation: device disconnected")
	ErrEmptyValue             = errors.New("basestation: empty power value")
	ErrBusy                   = errors.New("basestation: another operation is still running")
	ErrTimeout                = errors.New("basestation: operation timed out")
	ErrScanStopTimeout        = errors.New("basestation: scan did not stop in time")
)

var (
	opTimeout   = 60 * time.Second
	idleTimeout = 5 * time.Minute
	settleDelay = 300 * time.Millisecond
)

var (
	adapter  = bluetooth.DefaultAdapter
	enableMu sync.Mutex
	enabled  bool
)

func enable() error {
	enableMu.Lock()
	defer enableMu.Unlock()
	if enabled {
		return nil
	}
	if err := protect(adapter.Enable); err != nil {
		return err
	}
	adapter.SetConnectHandler(onConnectChanged)
	enabled = true
	return nil
}

func protect(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("basestation: panic: %v", r)
		}
	}()
	return fn()
}

func normalize(addr string) string {
	return strings.ToUpper(strings.TrimSpace(addr))
}

func isBaseStationName(name string) bool {
	return strings.HasPrefix(strings.ToLower(name), namePrefix)
}

func powerLabel(v byte) string {
	switch v {
	case powerOn:
		return "ON"
	case powerStandby:
		return "STANDBY"
	case powerSleep:
		return "SLEEP"
	default:
		return "Booting"
	}
}

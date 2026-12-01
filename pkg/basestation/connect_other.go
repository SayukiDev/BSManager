//go:build !linux

package basestation

import "tinygo.org/x/bluetooth"

func connect(_ string, target bluetooth.Address) (bluetooth.Device, error) {
	return adapter.Connect(target, bluetooth.ConnectionParams{})
}

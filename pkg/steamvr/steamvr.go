package steamvr

import "errors"

var (
	ErrNotRunning  = errors.New("steamvr: not running")
	ErrUnavailable = errors.New("steamvr: openvr runtime is not available")
)

type Devices struct {
	HMDs        int
	StandbyHMDs int
	Controllers int
	Trackers    int
	References  int
}

func IsRunning() bool {
	_, err := Query()
	return err == nil
}

func Query() (Devices, error) {
	return query()
}

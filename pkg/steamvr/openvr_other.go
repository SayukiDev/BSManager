//go:build !windows && !linux

package steamvr

func query() (Devices, error) {
	return Devices{}, ErrUnavailable
}

func autoLaunch(string) (bool, error) {
	return false, ErrUnavailable
}

func setAutoLaunch(string, string, bool) error {
	return ErrUnavailable
}

func Helper([]string) bool {
	return false
}

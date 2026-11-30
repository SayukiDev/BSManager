//go:build !windows

package steamvr

func query() (Devices, error) {
	return Devices{}, ErrUnavailable
}

//go:build !windows && !linux

package service

func setLaunchBinary(*vrApplication, string, string) error {
	return nil
}

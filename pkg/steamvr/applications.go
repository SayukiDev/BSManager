//go:build windows || linux

package steamvr

import (
	"errors"
	"fmt"

	"github.com/SayukiDev/openvr-go/openvr"
)

func withApplications(fn func(a *openvr.IVRApplications) error) error {
	return session(openvr.VRApplicationUtility, func() error {
		a := openvr.VRApplications()
		if a == nil {
			return errors.New("steamvr: applications interface is not available")
		}
		return fn(a)
	})
}

func autoLaunchDirect(appKey string) (bool, error) {
	enabled := false
	err := withApplications(func(a *openvr.IVRApplications) error {
		enabled = a.IsApplicationInstalled(appKey) && a.GetApplicationAutoLaunch(appKey)
		return nil
	})
	return enabled, err
}

func setAutoLaunchDirect(manifestPath, appKey string, enable bool) error {
	return withApplications(func(a *openvr.IVRApplications) error {
		if !a.IsApplicationInstalled(appKey) {
			if !enable {
				return nil
			}
			if err := a.AddApplicationManifest(manifestPath, false).Err(); err != nil {
				return fmt.Errorf("steamvr: add manifest: %w", err)
			}
		}
		if err := a.SetApplicationAutoLaunch(appKey, enable).Err(); err != nil {
			return fmt.Errorf("steamvr: set auto launch: %w", err)
		}
		return nil
	})
}

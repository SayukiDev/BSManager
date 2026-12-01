package steamvr

func autoLaunch(appKey string) (bool, error) {
	return autoLaunchDirect(appKey)
}

func setAutoLaunch(manifestPath, appKey string, enable bool) error {
	return setAutoLaunchDirect(manifestPath, appKey, enable)
}

func Helper([]string) bool {
	return false
}

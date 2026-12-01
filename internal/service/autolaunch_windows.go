package service

func setLaunchBinary(app *vrApplication, _, exe string) error {
	app.BinaryPathWindows = exe
	return nil
}

package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

const BackgroundArg = "--background"

func StartBackground() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, BackgroundArg)
	cmd.Dir = filepath.Dir(exe)
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func isBackground(args []string) bool {
	return slices.Contains(args, BackgroundArg)
}

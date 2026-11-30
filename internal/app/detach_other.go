//go:build !windows

package app

import "os/exec"

func detach(*exec.Cmd) {}

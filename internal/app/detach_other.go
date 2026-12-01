//go:build !windows && !linux

package app

import "os/exec"

func detach(*exec.Cmd) {}

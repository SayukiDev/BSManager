package app

import (
	"os/exec"
	"syscall"
)

// SteamVR のプロセスグループ・セッションから切り離す。
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

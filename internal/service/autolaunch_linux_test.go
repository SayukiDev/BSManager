package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLauncherResetsSteamVREnvironment(t *testing.T) {
	dir := t.TempDir()
	// 空白と引用符を含むパスでも起動できること
	exe := filepath.Join(dir, "it's a dir", "printenv")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("#!/bin/sh\necho \"args=$*\"\nenv\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var app vrApplication
	if err := setLaunchBinary(&app, dir, exe); err != nil {
		t.Fatal(err)
	}
	if app.BinaryPathLinux == "" || app.BinaryPathWindows != "" {
		t.Fatalf("unexpected binary paths: %+v", app)
	}

	run := func(env ...string) string {
		cmd := exec.Command(app.BinaryPathLinux, SteamVRLaunchArg)
		cmd.Env = append([]string{"PATH=/usr/bin:/bin"}, env...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("launcher: %v\n%s", err, out)
		}
		return string(out)
	}

	out := run("LD_LIBRARY_PATH=/steamvr/bin/linux64", "LD_PRELOAD=overlay.so")
	if !strings.Contains(out, "args="+SteamVRLaunchArg) {
		t.Errorf("arguments were not passed through:\n%s", out)
	}
	if strings.Contains(out, "LD_LIBRARY_PATH=") || strings.Contains(out, "LD_PRELOAD=") {
		t.Errorf("SteamVR environment leaked:\n%s", out)
	}

	out = run("LD_LIBRARY_PATH=/steamvr/bin/linux64", "SYSTEM_LD_LIBRARY_PATH=/opt/lib", "SYSTEM_PATH=/usr/bin:/bin:/opt/bin")
	if !strings.Contains(out, "\nLD_LIBRARY_PATH=/opt/lib\n") || !strings.Contains(out, "\nPATH=/usr/bin:/bin:/opt/bin\n") {
		t.Errorf("system environment was not restored:\n%s", out)
	}
}

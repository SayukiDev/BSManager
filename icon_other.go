//go:build !windows

package main

import _ "embed"

//go:embed build/linux/icon.png
var trayIcon []byte

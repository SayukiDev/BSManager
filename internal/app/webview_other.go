//go:build !linux

package app

import "github.com/wailsapp/wails/v3/pkg/application"

func releaseWebview(application.Window) {}

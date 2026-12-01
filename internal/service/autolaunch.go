package service

import (
	"BSManager/log"
	"BSManager/pkg/steamvr"
	"BSManager/settings"
	"encoding/json"
	"os"
	"path/filepath"

	"go.uber.org/zap"
)

const (
	SteamVRLaunchArg    = "--steamvr-launch"
	steamVRAppKey       = "dev.sayuki.bsmanager"
	steamVRManifestName = "steamvr.vrmanifest"
)

type vrManifest struct {
	Source       string          `json:"source"`
	Applications []vrApplication `json:"applications"`
}

type vrApplication struct {
	AppKey             string                       `json:"app_key"`
	LaunchType         string                       `json:"launch_type"`
	BinaryPathWindows  string                       `json:"binary_path_windows,omitempty"`
	BinaryPathLinux    string                       `json:"binary_path_linux,omitempty"`
	Arguments          string                       `json:"arguments"`
	IsDashboardOverlay bool                         `json:"is_dashboard_overlay"`
	Strings            map[string]map[string]string `json:"strings"`
}

func (s *Service) GetSteamVRAutoLaunch() (bool, error) {
	return steamvr.AutoLaunch(steamVRAppKey)
}

func (s *Service) SetSteamVRAutoLaunch(enable bool) error {
	path := ""
	if enable {
		var err error
		if path, err = writeSteamVRManifest(); err != nil {
			log.Error("write steamvr manifest error", zap.Error(err))
			return err
		}
	}
	if err := steamvr.SetAutoLaunch(path, steamVRAppKey, enable); err != nil {
		log.Error("set steamvr auto launch error", zap.Bool("enable", enable), zap.Error(err))
		return err
	}
	log.Info("steamvr auto launch changed", zap.Bool("enable", enable))
	return nil
}

func writeSteamVRManifest() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir, err := settings.DefaultDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	app := vrApplication{
		AppKey:             steamVRAppKey,
		LaunchType:         "binary",
		Arguments:          SteamVRLaunchArg,
		IsDashboardOverlay: true,
		Strings: map[string]map[string]string{
			"en_us": {
				"name":        "BSManager",
				"description": "Lighthouse base station power manager",
			},
		},
	}
	if err := setLaunchBinary(&app, dir, exe); err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(vrManifest{
		Source:       "builtin",
		Applications: []vrApplication{app},
	}, "", "  ")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, steamVRManifestName)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

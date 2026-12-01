package service

import (
	"os"
	"path/filepath"
	"strings"
)

const steamVRLauncherName = "steamvr-launch.sh"

// SteamVR は自身の同梱ライブラリ (pango, icu, Qt など) を LD_LIBRARY_PATH の先頭に
// 追加した環境でアプリを起動する。そのまま起動すると GTK / WebKitGTK がそれらを
// 掴んでしまうため、環境を戻してから本体を起動するラッパーを経由させる。
const steamVRLauncherScript = `#!/bin/sh
if [ -n "${SYSTEM_LD_LIBRARY_PATH:-}" ]; then
	LD_LIBRARY_PATH=$SYSTEM_LD_LIBRARY_PATH
	export LD_LIBRARY_PATH
else
	unset LD_LIBRARY_PATH
fi
if [ -n "${SYSTEM_PATH:-}" ]; then
	PATH=$SYSTEM_PATH
	export PATH
fi
unset LD_PRELOAD
exec %EXE% "$@"
`

func setLaunchBinary(app *vrApplication, dir, exe string) error {
	path := filepath.Join(dir, steamVRLauncherName)
	script := strings.Replace(steamVRLauncherScript, "%EXE%", shellQuote(exe), 1)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		return err
	}
	// 既存ファイルを上書きした場合は WriteFile のモード指定が効かない
	if err := os.Chmod(path, 0o755); err != nil {
		return err
	}
	app.BinaryPathLinux = path
	return nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

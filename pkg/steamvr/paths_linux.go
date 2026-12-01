package steamvr

import "os"

const (
	libraryDir  = "linux64"
	libraryName = "libopenvr_api.so"
)

// vrPathDir は openvr/openvrpaths.vrpath の親ディレクトリ ($XDG_CONFIG_HOME) を返す。
func vrPathDir() (string, error) {
	return os.UserConfigDir()
}

package steamvr

import "os"

const (
	libraryDir  = "win64"
	libraryName = "openvr_api.dll"
)

// vrPathDir は openvr/openvrpaths.vrpath の親ディレクトリ (%LOCALAPPDATA%) を返す。
func vrPathDir() (string, error) {
	return os.UserCacheDir()
}

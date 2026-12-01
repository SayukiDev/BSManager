package steamvr

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Linux の VRApplicationUtility セッションは vrserver とクラッシュハンドラを
// プロセス内に読み込み、以降の VRApplicationBackground での初期化結果まで変えてしまう。
// 本体プロセスを汚さないよう、自動起動設定の読み書きは自分自身を
// helperArg 付きで起動した短命の子プロセスで行う。

const (
	helperArg     = "--steamvr-helper"
	helperGet     = "get"
	helperSet     = "set"
	helperTimeout = 20 * time.Second
	helperOK      = "ok"
	helperErr     = "err"
	helperFD      = 3 // 結果の受け渡し用。stdout はネイティブ側のログが混ざる
)

func autoLaunch(appKey string) (bool, error) {
	out, err := runHelper(helperGet, appKey)
	if err != nil {
		return false, err
	}
	return strconv.ParseBool(out)
}

func setAutoLaunch(manifestPath, appKey string, enable bool) error {
	_, err := runHelper(helperSet, appKey, strconv.FormatBool(enable), manifestPath)
	return err
}

func runHelper(args ...string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	r, w, err := os.Pipe()
	if err != nil {
		return "", err
	}
	defer r.Close()

	ctx, cancel := context.WithTimeout(context.Background(), helperTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, append([]string{helperArg}, args...)...)
	cmd.ExtraFiles = []*os.File{w}
	cmd.WaitDelay = time.Second
	err = cmd.Start()
	w.Close()
	if err != nil {
		return "", fmt.Errorf("steamvr: helper: %w", err)
	}
	raw, _ := io.ReadAll(r)
	werr := cmd.Wait()

	status, msg, _ := strings.Cut(strings.TrimSpace(string(raw)), " ")
	switch status {
	case helperOK:
		return msg, nil
	case helperErr:
		return "", errors.New(msg)
	}
	if werr != nil {
		return "", fmt.Errorf("steamvr: helper: %w", werr)
	}
	return "", errors.New("steamvr: helper returned no result")
}

// Helper は args が子プロセスとしての起動を示すときに処理を行って true を返す。
// main の先頭で呼び、true のときは何もせず終了すること。
func Helper(args []string) bool {
	if len(args) == 0 || args[0] != helperArg {
		return false
	}
	out, err := helperRun(args[1:])
	res := helperOK + " " + out
	if err != nil {
		res = helperErr + " " + err.Error()
	}
	f := os.NewFile(helperFD, "result")
	if f == nil {
		return true
	}
	_, _ = f.WriteString(res)
	_ = f.Close()
	return true
}

func helperRun(args []string) (string, error) {
	switch {
	case len(args) == 2 && args[0] == helperGet:
		v, err := autoLaunchDirect(args[1])
		return strconv.FormatBool(v), err
	case len(args) == 4 && args[0] == helperSet:
		enable, err := strconv.ParseBool(args[2])
		if err != nil {
			return "", err
		}
		return "", setAutoLaunchDirect(args[3], args[1], enable)
	}
	return "", errors.New("steamvr: invalid helper arguments")
}

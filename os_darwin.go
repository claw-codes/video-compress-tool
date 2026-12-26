//go:build darwin

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// locateFfmpeg：Mac 上 ffmpeg 放在 .app 里的 Resources 文件夹。
func locateFfmpeg() (string, error) {
	exe, err := os.Executable()
	if err == nil {
		exe, _ = filepath.EvalSymlinks(exe)
		for _, p := range []string{
			filepath.Join(filepath.Dir(exe), "..", "Resources", "ffmpeg"),
			filepath.Join(filepath.Dir(exe), "ffmpeg"),
		} {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return filepath.Clean(p), nil
			}
		}
	}
	if p := os.Getenv("VIDEO_TOOL_FFMPEG"); p != "" { // 开发时用
		return p, nil
	}
	return "", errors.New("missing")
}

func ffmpegProblem(err error) string {
	if strings.Contains(err.Error(), "bad CPU type") {
		return "这台 Mac 还缺一个系统组件（Rosetta）。请打开「终端」，输入 softwareupdate --install-rosetta 并回车，装好后重新打开这个工具。"
	}
	if err.Error() == "missing" {
		return "工具不完整，缺少压缩组件。请重新解压一次，把整个「视频压缩工具」拖到「应用程序」或桌面再打开。"
	}
	return "压缩组件启动不了：" + err.Error()
}

func quiet(cmd *exec.Cmd)      {}
func background(cmd *exec.Cmd) {}

// lowerPriority 让压缩给别的程序让路，电脑不至于卡得没法用。
func lowerPriority(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = syscall.Setpriority(syscall.PRIO_PROCESS, cmd.Process.Pid, 10)
	}
}

// keepAwake 压缩期间不让电脑睡眠。返回的函数用来恢复。
func keepAwake() func() {
	cmd := exec.Command("/usr/bin/caffeinate", "-i", "-w", strconv.Itoa(os.Getpid()))
	if err := cmd.Start(); err != nil {
		return func() {}
	}
	return func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}

func reveal(path string) {
	_ = exec.Command("/usr/bin/open", "-R", path).Start()
}

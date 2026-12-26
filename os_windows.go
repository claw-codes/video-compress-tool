//go:build windows

package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
)

// Windows 版把 ffmpeg 直接装在这个 exe 里，第一次打开时释放到本机，之后直接用。
// 这样发给别人只有一个文件，不会出现「没解压就打开、找不到组件」的问题。
//
//go:embed bin/ffmpeg.exe
var ffmpegBin []byte

func locateFfmpeg() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "VideoCompressTool")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("ffmpeg-%d.exe", len(ffmpegBin)))
	if st, err := os.Stat(path); err == nil && st.Size() == int64(len(ffmpegBin)) {
		return path, nil
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, ffmpegBin, 0755); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		if st, e := os.Stat(path); e == nil && st.Size() == int64(len(ffmpegBin)) {
			return path, nil
		}
		return "", err
	}
	return path, nil
}

func ffmpegProblem(err error) string {
	return "压缩组件没能准备好（可能被杀毒软件拦住了，或者 C 盘满了）。请关掉工具再打开一次；还不行就把这句话发给技术同事：" + err.Error()
}

const (
	createNoWindow           = 0x08000000
	belowNormalPriorityClass = 0x00004000
)

// quiet：不要弹出黑色的命令行窗口。
func quiet(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

// background：不弹窗口，并且让压缩给别的程序让路，电脑不至于卡得没法用。
func background(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow | belowNormalPriorityClass}
}

func lowerPriority(cmd *exec.Cmd) {}

// keepAwake 压缩期间不让电脑睡眠。返回的函数用来恢复。
func keepAwake() func() {
	const esContinuous, esSystemRequired = 0x80000000, 0x00000001
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("SetThreadExecutionState")
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		// 这个设置跟着线程走，所以占住一个线程直到压完
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		proc.Call(uintptr(esContinuous | esSystemRequired))
		<-done
		proc.Call(uintptr(esContinuous))
		close(finished)
	}()
	return func() {
		close(done)
		<-finished
	}
}

func reveal(path string) {
	cmd := exec.Command("explorer.exe")
	// explorer 对引号很挑，参数要原样拼
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	_ = cmd.Start()
}

var _ = errors.New

# 视频压缩小工具

面向课程制作人员的 Windows / macOS 桌面工具。拖入视频或整个课程目录，在同一个画面里对比原片和压缩效果，确认小字看得清，再批量导出。视频在本机处理，无需上传。

[使用图解](docs/guide.png) · [使用说明](docs/使用说明.txt) · [更多截图](docs/screenshots/)

![拖动分隔线，对比课件小字在原片和压缩预览中的清晰度](docs/screenshots/compare.jpg)

## 怎么选画质

| 档位 | 适合的内容 | 画面短边上限 | 视频码率上限 |
| --- | --- | ---: | ---: |
| 高 | 课件、字幕、屏幕录制，拿不准时优先选这档 | 1080 px | 3000 kb/s |
| 中 | 主要在手机上观看的课程 | 720 px | 2000 kb/s |
| 低 | 以讲解为主、画面细节较少的视频 | 720 px | 1200 kb/s |

- 双击预览放大细节，拖动分隔线检查文字。信号图标是播放流畅度估计，不是实时测速。
- 拖入文件时，默认输出到同级的「压缩后」。拖入文件夹时，默认生成「原文件夹名-压缩后」，保留子目录结构。原片不改动。
- 转码文件使用 MP4（H.264，音频为 AAC），索引前置。已经够小的视频可以原样复制，保留原格式。

## 从源码构建

需要 Go 1.26 或更高版本、Wails v2.17.3 及目标平台的编译环境。Windows 运行界面依赖 WebView2，macOS 构建需要 Xcode 命令行工具。安装 CLI 后请将 Go 的可执行文件目录加入 PATH：

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.3
wails doctor
```

前端源码就是 [frontend/dist/index.html](frontend/dist/index.html)，由 Go 直接嵌入，无需 npm。**FFmpeg 不在 Git 中**，请准备带有 libx264 和 AAC 编码器的独立可执行文件。

### 在 Windows 上构建

将 Windows x64 静态版 FFmpeg 放在 `bin/ffmpeg.exe`（首次克隆需自行建目录）。在项目根目录用 PowerShell 7 运行：

```powershell
pwsh -File ./scripts/build-windows.ps1
```

输出到 `release/Windows/`。FFmpeg 会嵌入程序，首次运行时写入用户缓存。不要使用依赖外部 DLL 的共享构建。

### 在 macOS 上构建

```bash
FFMPEG=/path/to/ffmpeg bash scripts/build-macos.sh
# 如已准备 bin/ffmpeg.exe，也可在 Mac 上交叉构建 Windows x64 版
bash scripts/build-windows.sh
```

Mac 产物位于 `release/Mac/`。应用本体为通用架构，内置 FFmpeg 的架构需自行确认。脚本使用临时签名，未做公证。

## 项目结构

- `main.go`、`app.go`：桌面窗口、文件扫描、预览和批量任务。
- `ffmpeg.go`：视频探测、编码参数、输出命名与进度解析。
- `os_windows.go`、`os_darwin.go`：系统集成、FFmpeg 定位与压缩期间防休眠。
- `build/`：应用图标和平台配置。编译输出 `build/bin/` 不纳入版本控制。
- `docs/`：使用说明、长图和桌面版截图。

仅维护桌面版。仓库包含内部课程截图，按内部项目管理；分发安装包前请确认素材授权及所用 FFmpeg 构建的许可要求。

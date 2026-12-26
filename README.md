<div align="center">

<img src="build/appicon.png" width="96" height="96" alt="">

# 视频压缩小工具

**先对比画质，再把整套课程压小。**

Windows · macOS &nbsp;｜&nbsp; 本地处理，无需上传 &nbsp;｜&nbsp; 批量压缩，保留原片

**[下载 Windows x64 版 · 52 MB](https://github.com/claw-codes/video-compress-tool/releases/download/v1.0.0/VideoCompress-1.0.0-Windows-x64.zip)** &nbsp;｜&nbsp; **[下载 macOS 版 · 41 MB](https://github.com/claw-codes/video-compress-tool/releases/download/v1.0.0/VideoCompress-1.0.0-macOS.zip)**

<sub>v1.0.0 · ZIP 解压即用 · Apple 芯片需 Rosetta</sub>

[安装说明](#安装说明) &nbsp; · &nbsp; [选择画质](#选择画质) &nbsp; · &nbsp; [使用图解](docs/guide.png) &nbsp; · &nbsp; [常见问题](#常见问题) &nbsp; · &nbsp; [从源码构建](#从源码构建)

</div>

![课程录屏的左右对比预览：左侧是原片，右侧是高画质预览，底部可切换档位并查看预计大小](docs/screenshots/compare.jpg)

<p align="center"><sub>把分隔线拖过同一行小字，对比压缩前后的笔画。图中这批视频选择「高」后，预计从 249 MB 缩至 98.8 MB。</sub></p>

## 安装说明

两个压缩包都包含程序、使用说明和 FFmpeg，无需另外安装编码器。请下载上方对应系统的 ZIP，GitHub 的「Source code」是源码。

- **Windows x64**：将 ZIP 完整解压，双击 `视频压缩小工具.exe`。界面依赖 WebView2 运行时。
- **macOS**：解压后将整个 `视频压缩小工具.app` 拖入「应用程序」。主程序支持 Intel 和 Apple 芯片，内置 FFmpeg 为 Intel 版，Apple 芯片需 Rosetta。当前版本采用临时签名，未通过 Apple 公证。

[查看 v1.0.0 发布说明](https://github.com/claw-codes/video-compress-tool/releases/tag/v1.0.0) · [下载 SHA-256 校验清单](https://github.com/claw-codes/video-compress-tool/releases/download/v1.0.0/SHA256SUMS.txt)

## 选择画质

假设手里有一段 **10 分钟、500 MB** 的录屏，平台限制每个文件 **200 MB**。建议先试「中」：预计约 152 MB。双击预览放大表格或字幕，确认能看清再开始。

| 档位 | 适合的画面 | 画面短边上限 | 这段录屏预计压到 |
| :--- | :--- | ---: | ---: |
| **高** | 软件操作、代码、密集的表格和小字 | 1080 px | 224 MB |
| **中** | 手机观看的课程、普通幻灯片 | 720 px | 152 MB |
| **低** | 以口述为主、很少出现小字的讲解 | 720 px | 95 MB |

以上是应用按时长和码率计算的估值。实际大小随画面变化，不能指定精确的目标大小。上传前请检查导出文件。

## 压缩一整套课程

1. **把课程文件夹拖进窗口。** 工具会查找各级子文件夹中的视频，跳过讲义、图片和之前生成的压缩目录。也可以只拖入一个或多个视频。
2. **挑一段小字多的视频做对比。** 点左下角的视频列表切换文件。左边看原片，右边看压缩预览，拖动分隔线来回比较。点放大镜或双击画面可[放大到 2.4 倍](docs/screenshots/zoom.png)。
3. **点「开始」，完成后点「打开文件夹」。** 同一批视频使用同一档画质。想换保存位置，开始前点右下角的文件夹图标。

**章节不用重新整理。** 例如，把整个 `摄影课` 文件夹拖进来，默认会在旁边生成 `摄影课-压缩后`：

```text
摄影课/                         摄影课-压缩后/
├── 01 入门/                    ├── 01 入门/
│   └── 光圈.mov                │   └── 光圈.mp4
├── 02 实拍/                    └── 02 实拍/
│   └── 夜景.mp4                    └── 夜景.mp4
└── 讲义.pdf
```

只拖入视频文件时，结果默认保存在原视频旁边的 `压缩后` 文件夹。原片留在原位。

[查看完整使用图解](docs/guide.png) · [压缩进度界面](docs/screenshots/progress.jpg) · [使用说明](docs/使用说明.txt)

## 常见问题

<details>
<summary><strong>选了 3 个视频，为什么按钮只显示「开始 · 2 个」？</strong></summary>

按钮只统计需要重新编码的视频。如果按当前档位预计节省不到 15%，工具会把该视频标为「已经够小」。混合批次中，这些视频会原样复制到输出目录，保留原格式。如果全部都够小，「开始」会变灰，无需重复压缩。

</details>

<details>
<summary><strong>预览为什么只有几秒，还没有声音？</strong></summary>

工具会截取最多 6 秒的片段，按所选档位实际编码，让你先比较画质。预览静音，正式转码会保留第一条音轨。预览无法代表全片；整批处理前，建议先压一条有代表性的视频，检查细节和声音。

</details>

<details>
<summary><strong>压完能直接上传吗？支持哪些格式？</strong></summary>

可导入 MP4、MOV、MKV、AVI、WebM、M4V 等[常见视频格式](ffmpeg.go)。转码生成 MP4，使用 H.264 视频、AAC 音频，并把索引移到文件开头，方便在线播放。原样复制的视频不会转换格式。

转码只保留第一路视频和第一条音轨，不保留独立字幕轨、章节或其他音轨。需要多语言音轨或可切换字幕时，请保留原片。

</details>

<details>
<summary><strong>素材会上传吗？画面上的信号图标是在测速吗？</strong></summary>

视频预览和压缩都在本机完成，不上传素材。信号图标根据视频码率和预设的网络条件估算播放流畅度，不会测量观众的真实网速。

</details>

<details>
<summary><strong>为什么文件夹里有些文件没有出现在列表中？</strong></summary>

每个拖入的根目录最多收集 2,000 个视频。扫描会跳过非视频文件、名称以点开头的文件和目录，以及名为「压缩后」或以「-压缩后」结尾的子目录。大型素材库建议按章节分批拖入。

</details>

## 从源码构建

Go 1.26+ · Wails v2.17.3 · FFmpeg · 原生 HTML / CSS / JavaScript

准备目标平台的编译环境。Windows 运行依赖 WebView2，macOS 构建需要 Xcode 命令行工具。将 Go 的可执行文件目录加入 `PATH`，然后运行：

```sh
git clone https://github.com/claw-codes/video-compress-tool.git
cd video-compress-tool
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.3
wails doctor
```

[前端源码](frontend/dist/index.html) 由 Go 直接嵌入，无需 npm。FFmpeg 不随仓库分发，请准备带有 libx264 和 AAC 编码器的静态构建。

<details>
<summary><strong>Windows x64 · PowerShell 7</strong></summary>

在项目根目录新建 `bin` 文件夹，放入 Windows x64 静态版 `bin/ffmpeg.exe`，不要使用依赖外部 DLL 的共享构建。

```powershell
pwsh -File ./scripts/build-windows.ps1
```

产物位于 `release/Windows/`。FFmpeg 嵌入可执行文件，首次运行时释放到用户缓存。

</details>

<details>
<summary><strong>macOS · Intel / Apple 芯片</strong></summary>

将以下路径替换为本机 FFmpeg 的实际路径：

```bash
FFMPEG=/path/to/ffmpeg bash scripts/build-macos.sh
```

产物位于 `release/Mac/`。应用本体为通用架构，内置 FFmpeg 的架构需另行确认。脚本使用临时签名，未做公证。

如已准备 Windows 静态版 `bin/ffmpeg.exe`，也可以在 Mac 上交叉构建 Windows x64 版：

```bash
bash scripts/build-windows.sh
```

</details>

<details>
<summary><strong>项目结构与编码参数</strong></summary>

| 文件 | 职责 |
| --- | --- |
| [main.go](main.go) · [app.go](app.go) | 桌面窗口、预览片段、批量任务与进度 |
| [ffmpeg.go](ffmpeg.go) | 格式探测、文件夹扫描、转码参数和输出路径 |
| [os_windows.go](os_windows.go) · [os_darwin.go](os_darwin.go) | FFmpeg 定位、系统集成与压缩期间防休眠 |
| [frontend/dist/index.html](frontend/dist/index.html) | 对比预览、档位选择、体积估算与交互 |
| [scripts/](scripts/) · [build/](build/) | 打包脚本、图标和平台配置 |

三档视频码率上限依次为 3000、2000、1200 kb/s，CRF 依次为 22、23、26。音频使用 AAC 128 kb/s。改动档位时，请同步检查前端的大小估算和后端编码参数。

</details>

---

[反馈问题](https://github.com/claw-codes/video-compress-tool/issues) · 请附上操作系统、视频格式、所选档位和报错内容，无需上传原始课程视频。

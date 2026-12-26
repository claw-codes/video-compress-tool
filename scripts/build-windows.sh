#!/bin/bash
# 从 macOS 交叉编译 Windows x64 版。
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="$PATH:$HOME/go/bin"
[[ -f bin/ffmpeg.exe ]] || { echo '缺少 Windows 静态版 bin/ffmpeg.exe' >&2; exit 1; }
wails build -platform windows/amd64 -webview2 embed -skipbindings
mkdir -p release/Windows
cp build/bin/VideoCompress.exe "release/Windows/视频压缩小工具.exe"
cd release/Windows
zip -q -j - "视频压缩小工具.exe" > "视频压缩小工具-Windows.zip"
du -sh "视频压缩小工具.exe" "视频压缩小工具-Windows.zip"

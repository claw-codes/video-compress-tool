#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="$PATH:$HOME/go/bin"
FFMPEG="${FFMPEG:-/usr/local/bin/ffmpeg}"
[[ -x "$FFMPEG" ]] || { echo '请用 FFMPEG 指定可执行的静态版 ffmpeg 路径' >&2; exit 1; }
wails build -platform darwin/universal -clean -skipbindings
APP="build/bin/视频压缩小工具.app"
cp "$FFMPEG" "$APP/Contents/Resources/ffmpeg"
chmod 755 "$APP/Contents/Resources/ffmpeg"
codesign --force --deep -s - "$APP"
mkdir -p release/Mac
ditto -c -k --keepParent "$APP" "release/Mac/视频压缩小工具-Mac.zip"
du -sh "$APP" "release/Mac/视频压缩小工具-Mac.zip"

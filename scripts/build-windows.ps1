#requires -Version 7.0
$ErrorActionPreference = 'Stop'
Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    if (-not (Test-Path -LiteralPath 'bin/ffmpeg.exe' -PathType Leaf)) {
        throw '请先将带 libx264 的 Windows x64 静态版 FFmpeg 放到 bin/ffmpeg.exe。'
    }
    wails build -platform windows/amd64 -webview2 embed -skipbindings
    if ($LASTEXITCODE -ne 0) { throw "Wails 构建失败：$LASTEXITCODE" }
    $out = New-Item -ItemType Directory -Force -Path 'release/Windows'
    $exe = Join-Path $out.FullName '视频压缩小工具.exe'
    $zip = Join-Path $out.FullName '视频压缩小工具-Windows.zip'
    Copy-Item -LiteralPath 'build/bin/VideoCompress.exe' -Destination $exe -Force
    Compress-Archive -LiteralPath $exe -DestinationPath $zip -Force
    Get-Item -LiteralPath $exe, $zip
} finally {
    Pop-Location
}

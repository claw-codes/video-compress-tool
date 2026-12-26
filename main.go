package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// 不开窗口、直接压一个文件，给打包后自测用：--selftest 视频 档位 输出文件夹 结果文件
	if len(os.Args) > 1 && os.Args[1] == "--selftest" {
		os.Exit(selfTest(os.Args[2:]))
	}

	app := NewApp(os.Args[1:])
	err := wails.Run(&options.App{
		Title:            "视频压缩小工具",
		Width:            1240,
		Height:           800,
		MinWidth:         880,
		MinHeight:        600,
		BackgroundColour: &options.RGBA{R: 13, G: 11, B: 9, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets, Handler: app.clipHandler()},
		OnStartup:        app.startup,
		OnBeforeClose:    app.beforeClose,
		OnShutdown:       app.shutdown,
		DragAndDrop:      &options.DragAndDrop{EnableFileDrop: true, DisableWebViewDrop: true},
		Bind:             []interface{}{app},
		// Mac：画面铺到窗口顶上，只留红黄绿三个按钮；Windows：标题栏跟着变深色
		Mac: &mac.Options{TitleBar: mac.TitleBarHiddenInset(), Appearance: mac.NSAppearanceNameDarkAqua},
		Windows: &windows.Options{
			Theme: windows.Dark,
			CustomTheme: &windows.ThemeSettings{
				DarkModeTitleBar: windows.RGB(13, 11, 9), DarkModeTitleBarInactive: windows.RGB(13, 11, 9),
				DarkModeTitleText: windows.RGB(190, 180, 165), DarkModeTitleTextInactive: windows.RGB(120, 112, 100),
				DarkModeBorder: windows.RGB(40, 34, 26), DarkModeBorderInactive: windows.RGB(30, 26, 20),
			},
		},
	})
	if err != nil {
		os.Exit(1)
	}
}

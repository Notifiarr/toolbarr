package main

import (
	"embed"
	"flag"

	"github.com/Notifiarr/toolbarr/pkg/app"
	"github.com/Notifiarr/toolbarr/pkg/config"
	logs "github.com/Notifiarr/toolbarr/pkg/logs"
	"github.com/Notifiarr/toolbarr/pkg/mnd"
	"github.com/Notifiarr/toolbarr/pkg/starrs"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

//nolint:mnd
func main() {
	// Create an instance of the app structure
	log := logs.New()
	defer log.CapturePanic()

	var configFile string

	flag.StringVar(&configFile, "c", "", "Config file path. Determined automatically if not provided.")
	flag.Parse()

	appMenu := menu.NewMenu()
	fileMenu := appMenu.AddSubmenu("File")
	appMenu.Append(menu.EditMenu())

	var loaded *config.Config
	logLevel := logger.DEBUG
	if conf, err := config.Get(&config.Input{
		File: configFile,
		Name: mnd.Name,
		Dir:  "com.notifiarr." + mnd.Name,
	}); err == nil {
		loaded = conf
		logLevel = logs.WailsLevel(conf.Settings().Level)
	}

	app := app.New(log, &app.Config{
		Logger:     log,
		ConfigFile: configFile,
		AppMenu:    appMenu,
		Starrs:     &starrs.Starrs{},
	}, loaded)

	if mnd.IsWindows {
		fileMenu.AddText("Exit", keys.OptionOrAlt("f4"), func(_ *menu.CallbackData) { app.Quit() })
	} else {
		fileMenu.AddText("Quit", keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) { app.Quit() })
	}

	// Create application with options
	err := wails.Run(&options.App{
		Title:              mnd.Title,
		Width:              1200,
		Height:             720,
		MinWidth:           480,
		MinHeight:          600,
		MaxWidth:           1500,
		Fullscreen:         false,
		AssetServer:        &assetserver.Options{Assets: assets},
		OnStartup:          app.Startup,
		Menu:               appMenu,
		Bind:               []any{app, app.Starrs},
		Logger:             log.Wails,
		LogLevel:           logLevel,
		LogLevelProduction: logLevel,
	})
	if err != nil {
		panic("Error: " + err.Error())
	}
}

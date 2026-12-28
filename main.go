package main

import (
	"log"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// themeJSON gives Passyog its macOS-like blue accent on top of the default skin.
const themeJSON = `{
	"extends": "borealis",
	"tokens": { "primary": "#007aff", "ring": "{primary}", "radius": "12px" },
	"dark": { "primary": "#0a84ff" }
}`

func lookOption() window.Option {
	theme, err := skins.ParseTheme("passyog", []byte(themeJSON))
	if err != nil {
		log.Printf("passyog theme: %v", err)
		return window.Skin(skins.Borealis)
	}
	return window.Theme(theme)
}

func main() {
	// wails3 shot draws the first frame off screen and exits; it must not read
	// or write the user's saved state.
	shot := os.Getenv("WAILS_SHOT") != ""
	settingsPath, windowPath := configPaths()

	var settings *fluidui.Property[Settings]
	if shot {
		settings = fluidui.NewProperty(defaultSettings())
	} else {
		settings = fluidui.NewProperty(loadSettings(settingsPath))
	}
	view := newPasswordView(settings)
	settings.Watch(func(Settings) { view.generate() })
	if !shot && settingsPath != "" {
		fluidui.Keep(settings, func(saved Settings) error {
			return saveSettings(settingsPath, saved)
		})
	}
	view.generate()

	app := application.New(application.Options{
		Name: "Passyog",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})

	savedState, restored := loadWindowState(windowPath)
	if shot {
		restored = false
	}
	options := application.FluidUIWindowOptions{
		Name:      "main",
		Title:     "Passyog",
		Width:     defaultWindowWidth,
		Height:    defaultWindowHeight,
		MinWidth:  minWindowWidth,
		MinHeight: minWindowHeight,
		Mac:       application.MacWindow{TitleBar: application.MacTitleBarHiddenInset},
		Content: window.Content(view.content, lookOption(), window.WithView(func(v *window.View) {
			view.ui = v.UI
			v.UI.OnKey = view.onKey
		})),
	}
	if restored {
		options.Width, options.Height = clampWindowSize(savedState.Width, savedState.Height)
		options.InitialPosition = application.WindowXY
		options.X, options.Y = savedState.X, savedState.Y
		if savedState.Maximised {
			options.StartState = application.WindowStateMaximised
		}
	}

	if shot {
		app.Window.NewFluidUIWindow(options)
	} else {
		win := app.Window.NewFluidUIWindow(options)
		tracker := newWindowTracker(app, win, windowPath, savedState, restored, options.Width, options.Height)
		tracker.start()
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

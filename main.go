package main

import (
	"log"
	"os"
	"path/filepath"

	"farmacia-go/internal/storage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	dbPath, err := databasePath()
	if err != nil {
		log.Fatal(err)
	}

	store, err := storage.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}

	products, err := store.Products()
	if err != nil {
		store.Close()
		log.Fatal(err)
	}
	lots, err := store.Lots()
	if err != nil {
		store.Close()
		log.Fatal(err)
	}
	prices, err := store.Prices()
	if err != nil {
		store.Close()
		log.Fatal(err)
	}
	model := newProductsModel(store, products, lots, prices)
	shell := newAppShell()

	app := application.New(application.Options{
		Name: "Farmacia",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() {
			store.Close()
		},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Farmacia", Width: 1400, Height: 820,
		Content: window.Content(func() fluidui.Element {
			return appContent(model, shell)
		}, window.Theme(appTheme()), window.WithView(func(v *window.View) {
			if err := shell.bind(v.UI); err != nil {
				log.Printf("sidebar: %v", err)
			}
		})),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// databasePath returns FARMACIA_DB when set, otherwise the usual config path.
func databasePath() (string, error) {
	if path := os.Getenv("FARMACIA_DB"); path != "" {
		if dir := filepath.Dir(path); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return "", err
			}
		}
		return path, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dataDir := filepath.Join(dir, "farmacia-go")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dataDir, "farmacia.db"), nil
}

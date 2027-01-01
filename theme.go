package main

import (
	_ "embed"
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// farmaciaThemeJSON is the app's light and dark theme, based on Borealis.
//
//go:embed themes/farmacia.theme.json
var farmaciaThemeJSON []byte

// appTheme parses the embedded theme and stops with a clear error if it is invalid.
func appTheme() skins.Family {
	family, err := skins.ParseTheme("farmacia", farmaciaThemeJSON)
	if err != nil {
		panic(fmt.Errorf("farmacia theme: %w", err))
	}
	return family
}

// Command gothamdex is the desktop wrapper for the GothamDEX web app.
//
// It embeds a build of the web app and runs it in a native window, so users
// can trade without relying on a website or IPFS gateway.
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// assets holds the web app build copied into frontend/dist at release time.
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	err := wails.Run(&options.App{
		Title:       "GothamDEX",
		Width:       1280,
		Height:      800,
		AssetServer: &assetserver.Options{Assets: assets},
	})
	if err != nil {
		log.Fatal(err)
	}
}

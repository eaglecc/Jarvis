package main

import (
	"embed"
	"log"

	"jarvis/internal/bootstrap"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func main() {
	if err := bootstrap.Run(assets, appIcon); err != nil {
		log.Fatal(err)
	}
}

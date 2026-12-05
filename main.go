package main

import (
	"embed"
	"log"

	"jarvis/internal/bootstrap"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := bootstrap.Run(assets); err != nil {
		log.Fatal(err)
	}
}

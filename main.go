package main

import (
	"log"

	"music-tag/internal/app"
)

func main() {
	app.TuneRuntime()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"log"

	"github.com/dlemo-kun/dlemo-desktop/internal/app"
	"github.com/dlemo-kun/dlemo-desktop/internal/config"
)

func main() {
	opts := config.Load()
	if err := app.Run(opts); err != nil {
		log.Fatalf("application error: %v", err)
	}
}

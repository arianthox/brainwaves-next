package main

import (
	"log"

	"github.com/arianthox/brainwaves-next/pkg/platform"
	"github.com/arianthox/brainwaves-next/services/signal-processor/internal"
)

func main() {
	cfg := platform.Load("signal-processor", "8082")
	app, err := internal.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

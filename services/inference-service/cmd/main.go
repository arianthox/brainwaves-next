package main

import (
	"log"

	"github.com/arianthox/brainwaves-next/pkg/platform"
	"github.com/arianthox/brainwaves-next/services/inference-service/internal"
)

func main() {
	cfg := platform.Load("inference-service", "8083")
	app, err := internal.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

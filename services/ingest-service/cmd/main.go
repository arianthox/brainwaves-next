package main

import (
	"log"
	"net/http"

	"github.com/arianthox/brainwaves-next/pkg/platform"
	"github.com/arianthox/brainwaves-next/services/ingest-service/internal"
)

func main() {
	cfg := platform.Load("ingest-service", "8081")
	app, err := internal.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	mux := http.NewServeMux()
	app.RegisterRoutes(mux)
	handler := platform.Correlation(platform.AccessLog(cfg.ServiceName, platform.JWTGuard(cfg.JWTStaticToken, mux)))

	log.Printf("starting service=%s port=%s", cfg.ServiceName, cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
}

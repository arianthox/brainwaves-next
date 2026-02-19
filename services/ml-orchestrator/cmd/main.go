package main

import (
	"log"
	"net/http"

	"github.com/arianthox/brainwaves-next/pkg/platform"
	"github.com/arianthox/brainwaves-next/services/ml-orchestrator/internal"
)

func main() {
	cfg := platform.Load("ml-orchestrator", "8084")
	app := internal.NewApp(cfg)
	mux := http.NewServeMux()
	app.RegisterRoutes(mux)
	handler := platform.Correlation(platform.AccessLog(cfg.ServiceName, platform.JWTGuard(cfg.JWTStaticToken, mux)))
	log.Printf("starting service=%s port=%s", cfg.ServiceName, cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
}

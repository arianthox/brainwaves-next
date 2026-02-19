package main

import (
	"log"
	"net/http"

	"github.com/arianthox/brainwaves-next/pkg/platform"
	"github.com/arianthox/brainwaves-next/services/api-gateway/internal"
)

func main() {
	cfg := platform.Load("api-gateway", "8080")
	app := internal.NewApp(cfg)
	mux := http.NewServeMux()
	app.RegisterRoutes(mux)

	handler := platform.Correlation(platform.AccessLog(cfg.ServiceName, platform.JWTGuard(cfg.JWTStaticToken, mux)))
	log.Printf("starting service=%s port=%s", cfg.ServiceName, cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
}

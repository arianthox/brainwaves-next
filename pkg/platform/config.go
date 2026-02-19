package platform

import "os"

type Config struct {
	ServiceName     string
	Port            string
	IngestURL       string
	NATSURL         string
	PostgresDSN     string
	JWTStaticToken  string
	ModelRegistry   string
	ObjectStorePath string
}

func Load(serviceName, defaultPort string) Config {
	return Config{
		ServiceName:     serviceName,
		Port:            getEnv("PORT", defaultPort),
		IngestURL:       getEnv("INGEST_URL", "http://localhost:8081"),
		NATSURL:         getEnv("NATS_URL", "nats://localhost:4222"),
		PostgresDSN:     getEnv("POSTGRES_DSN", "postgres://brainwaves:brainwaves@localhost:5432/brainwaves?sslmode=disable"),
		JWTStaticToken:  getEnv("JWT_STATIC_TOKEN", "brainwaves-local-token"),
		ModelRegistry:   getEnv("MODEL_REGISTRY_URL", "http://localhost:9002"),
		ObjectStorePath: getEnv("OBJECT_STORE_PATH", "./data/object-store"),
	}
}

func getEnv(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

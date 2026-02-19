SHELL := /bin/bash

.PHONY: deps test lint up down run-gateway run-ingest run-processor run-inference run-ml contracts-check

deps:
	go mod tidy

test:
	go test ./...

lint:
	go test ./...

contracts-check:
	go test ./contracts/...

run-gateway:
	go run ./services/api-gateway/cmd

run-ingest:
	go run ./services/ingest-service/cmd

run-processor:
	go run ./services/signal-processor/cmd

run-inference:
	go run ./services/inference-service/cmd

run-ml:
	go run ./services/ml-orchestrator/cmd

up:
	docker compose -f infra/compose/docker-compose.yml up --build

down:
	docker compose -f infra/compose/docker-compose.yml down -v

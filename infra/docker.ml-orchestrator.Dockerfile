FROM golang:1.22-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o /out/ml-orchestrator ./services/ml-orchestrator/cmd

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/ml-orchestrator /usr/local/bin/ml-orchestrator
EXPOSE 8084
ENTRYPOINT ["/usr/local/bin/ml-orchestrator"]

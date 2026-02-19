FROM golang:1.22-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o /out/inference-service ./services/inference-service/cmd

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/inference-service /usr/local/bin/inference-service
ENTRYPOINT ["/usr/local/bin/inference-service"]

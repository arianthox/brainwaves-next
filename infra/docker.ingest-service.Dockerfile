FROM golang:1.22-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o /out/ingest-service ./services/ingest-service/cmd

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/ingest-service /usr/local/bin/ingest-service
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/ingest-service"]

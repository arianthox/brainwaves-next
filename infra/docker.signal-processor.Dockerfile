FROM golang:1.22-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o /out/signal-processor ./services/signal-processor/cmd

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/signal-processor /usr/local/bin/signal-processor
ENTRYPOINT ["/usr/local/bin/signal-processor"]

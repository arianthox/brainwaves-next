FROM golang:1.22-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o /out/api-gateway ./services/api-gateway/cmd

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/api-gateway /usr/local/bin/api-gateway
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/api-gateway"]

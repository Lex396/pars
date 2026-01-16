FROM golang:1.24.0 AS builder

WORKDIR /app
COPY gateway/go.mod gateway/go.sum ./gateway/
COPY shared/go.mod shared/go.sum ./shared/

WORKDIR /app/gateway
RUN go mod download

WORKDIR /app
COPY gateway ./gateway
COPY shared ./shared
COPY gateway/web ./web

WORKDIR /app/gateway/cmd/server
RUN go build -o /app/bin/server

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /app/bin/server /app/server
COPY --from=builder /app/web /app/web

RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

EXPOSE 8080

CMD ["/app/server"]

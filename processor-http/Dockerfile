FROM golang:1.24.0 AS builder
WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY processor-http/go.mod processor-http/go.sum ./processor-http/
RUN cd processor-http && go mod download

COPY shared/ ./shared/
COPY processor-http/ ./processor-http/

RUN cd processor-http && go build -o /app/bin/server ./cmd/server

FROM debian:bookworm-slim
WORKDIR /app
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=builder /app/bin/server /app/bin/server
CMD ["/app/bin/server"]

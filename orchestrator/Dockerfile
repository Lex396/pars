FROM golang:1.24.0 AS builder
WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY orchestrator/go.mod orchestrator/go.sum ./orchestrator/
RUN cd orchestrator && go mod download

COPY shared/ ./shared/
COPY orchestrator/ ./orchestrator/

RUN cd orchestrator && go build -o /app/bin/orchestrator ./cmd/orchestrator

FROM debian:bookworm-slim
WORKDIR /app
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=builder /app/bin/orchestrator /app/orchestrator
CMD ["/app/orchestrator"]

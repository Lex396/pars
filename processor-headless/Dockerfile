FROM golang:1.24.0 AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./shared/
COPY processor-headless/go.mod processor-headless/go.sum ./processor-headless/
RUN cd processor-headless && go mod download

COPY shared/ ./shared/
COPY processor-headless/ ./processor-headless/

RUN cd processor-headless && go build -o /app/bin/server ./cmd/server

FROM debian:bookworm-slim
WORKDIR /app

RUN apt-get update && apt-get install -y \
    chromium \
    chromium-common \
    chromium-driver \
    fonts-liberation \
    libasound2 \
    libatk-bridge2.0-0 \
    libatk1.0-0 \
    libatspi2.0-0 \
    libcups2 \
    libdbus-1-3 \
    libdrm2 \
    libgbm1 \
    libgtk-3-0 \
    libnspr4 \
    libnss3 \
    libu2f-udev \
    xdg-utils \
    ca-certificates \
 && rm -rf /var/lib/apt/lists/*

RUN ln -s /usr/bin/chromium /usr/bin/google-chrome

COPY --from=builder /app/bin/server /app/bin/server

CMD ["/app/bin/server"]

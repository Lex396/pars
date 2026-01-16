package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"parser/shared/logger"

	"parser/processor-headless/internal/browser"
	"parser/processor-headless/internal/consumer"
)

func main() {
	_ = godotenv.Load()

	logger.Init("processor-headless")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		logger.Info("processor-headless: shutdown signal received")
		cancel()
		time.Sleep(500 * time.Millisecond)
	}()

	mqURL := os.Getenv("RABBITMQ_URL")
	if mqURL == "" {
		mqURL = "amqp://rabbituser:rpass@rabbitmq:5672/"
		logger.Warn("processor-headless: RABBITMQ_URL not set, using default " + mqURL)
	}

	userDataDir, err := ensureDir(filepath.Join("data", "user-data"))
	if err != nil {
		logger.ErrorMsg("processor-headless: failed to create user-data dir", err)
		os.Exit(1)
	}

	client := browser.NewHeadlessClient(userDataDir)
	defer client.Close()

	c := consumer.NewHeadlessConsumer(mqURL, client)

	if err := c.Run(ctx); err != nil {
		log.Fatal(err)
	}
}

func ensureDir(path string) (string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(absPath, os.ModePerm); err != nil {
		return "", err
	}
	return absPath, nil
}

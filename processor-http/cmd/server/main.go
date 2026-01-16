package main

import (
	"context"
	"os"
	"os/signal"
	"parser/processor-http/internal/settings"
	"parser/shared/storage"
	"syscall"

	"github.com/joho/godotenv"

	"parser/processor-http/internal/consumer"
	"parser/processor-http/internal/processor"
	"parser/shared/logger"
)

func main() {
	// загружаем .env
	_ = godotenv.Load()

	// логгер
	logger.Init("processor-http")
	log := logger.Log

	//  контекст для shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	//  URL rabbitMQ
	mqURL := os.Getenv("RABBITMQ_URL")
	if mqURL == "" {
		mqURL = "amqp://rabbituser:rpass@rabbitmq:5672/"
		log.Warn().Msg("RABBITMQ_URL не установлен, испольщуется по умолчанию " + mqURL)
	}

	//  ДБ
	db := &storage.DBStorage{}
	if err := db.InitDB(); err != nil {
		log.Fatal().Err(err).Msg("ошибка init DB")
	}
	defer func() {
		if err := storage.CloseDB(); err != nil {
			log.Error().Err(err).Msg("ошибка to close DB")
		}
	}()

	//  сервис обработки htt задач
	cfg := settings.NewSettingsProvider(db)
	p := processor.NewProcessor(db, cfg)
	svc := processor.NewService(p)

	//  консьюмер очереди
	c := consumer.NewHTTPConsumer(mqURL, svc)

	go func() {
		if err := c.Run(ctx); err != nil {
			log.Error().Err(err).Msg("HTTP consumer остановлен с ошибкой")
			cancel()
		}
	}()

	log.Info().Msg("processor-http запущен")

	<-stop
	log.Info().Msg("Shutting down processor-http...")
	cancel()
}

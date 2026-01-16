package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"parser/orchestrator/internal/api"
	"parser/orchestrator/internal/api/websocket"
	"parser/orchestrator/internal/app"
	internalStorage "parser/orchestrator/internal/storage"
	"parser/orchestrator/internal/transport/rabbitmq"
	"parser/shared/logger"
	sharedStorage "parser/shared/storage"
)

func main() {
	_ = godotenv.Load()

	logger.Init("orchestrator")
	log := logger.Log

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	db, err := sharedStorage.OpenDB()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init DB")
	}
	defer sharedStorage.CloseDB()

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "redis:6379"
		log.Warn().Msg("REDIS_ADDR not set, using default " + redisAddr)
	}

	redisDB := 0
	if v := os.Getenv("REDIS_DB"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			redisDB = n
		}
	}

	redisPass := os.Getenv("REDIS_PASSWORD")

	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPass,
		DB:       redisDB,
	})

	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatal().Err(err).Msg("failed to connect to Redis")
	}
	defer func() { _ = redisClient.Close() }()

	mqURL := os.Getenv("RABBITMQ_URL")
	if mqURL == "" {
		mqURL = "amqp://rabbituser:rpass@rabbitmq:5672/"
		log.Warn().Msg("RABBITMQ_URL not set, using default " + mqURL)
	}

	producer, err := rabbitmq.NewProducer(mqURL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init RabbitMQ producer")
	}
	defer producer.Close()

	cache := internalStorage.NewRedisJobCache(redisClient)

	wsHub := websocket.NewHub()
	go wsHub.Run()

	service := app.NewService(db, cache, producer, wsHub)

	resultsConsumer := rabbitmq.NewResultsConsumer(mqURL)
	go func() {
		if err := resultsConsumer.Run(ctx, service.HandleProcessorCallback); err != nil {
			log.Error().Err(err).Msg("results consumer stopped with error")
			cancel()
		}
	}()

	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = "8089"
		log.Warn().Msg("HTTP_PORT not set, using default " + port)
	}

	server := api.NewServer(port, service, wsHub)

	go func() {
		log.Info().Msg("Orchestrator HTTP server started on port " + port)
		if err := server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("HTTP server failed")
		}
	}()

	<-stop
	log.Info().Msg("Shutting down orchestrator...")
	_ = server.Shutdown(ctx)
}

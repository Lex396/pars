package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"parser/gateway/internal/handler"
	"parser/gateway/internal/middleware"
	"parser/shared/logger"
)

func main() {
	logger.Init("gateway")
	logger.Info("Logger init for gateway service")

	orchestratorURL := os.Getenv("ORCHESTRATOR_URL")
	if orchestratorURL == "" {
		orchestratorURL = "http://orchestrator:8089"
		logger.Warn("ORCHESTRATOR_URL not set, using default: " + orchestratorURL)
	} else {
		logger.Info("Loaded ORCHESTRATOR_URL: " + orchestratorURL)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
		logger.Warn("PORT not set, using default: " + port)
	} else {
		logger.Info("Loaded PORT: " + port)
	}

	h := handler.NewHandler(orchestratorURL)

	r := mux.NewRouter()
	r.Use(middleware.AccessLog)
	h.RegisterRoutes(r)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("Gateway server starting on port " + port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.ErrorMsg("FAILED to start gateway server", err)
		}
	}()

	<-stop
	logger.Info("Shutting down gateway...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)

	logger.Info("Gateway stopped")
}

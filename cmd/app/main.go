package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/RomanGolovinn/SubscriptionService/internal/config"
	"github.com/RomanGolovinn/SubscriptionService/internal/database"
	"github.com/RomanGolovinn/SubscriptionService/internal/handler"
	"github.com/RomanGolovinn/SubscriptionService/internal/logger"
	"github.com/RomanGolovinn/SubscriptionService/internal/repository/postgres"
	"github.com/RomanGolovinn/SubscriptionService/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// @title Subscription Service API
// @version 1.0
// @description Сервис для управления подписками пользователей и подсчета их стоимости.
// @host localhost:8080
// @BasePath /
func main() {
	cfg := config.MustLoad()

	log := logger.SetupLogger(cfg.Env)

	log.Info("starting subscription service", slog.String("env", cfg.Env))

	ctx := context.Background()
	storage, err := database.NewPostgresConnection(ctx, cfg.DB.DSN, log)
	if err != nil {
		log.Error("failed to initialize database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer storage.Pool.Close()

	repo := postgres.NewSubscriptionRepository(storage.Pool)
	svc := service.NewSubscriptionService(repo)
	h := handler.NewSubscriptionHandler(log, svc)

	router := chi.NewRouter()

	router.Use(middleware.RequestID) // Добавляет уникальный ID каждому запросу
	router.Use(middleware.Logger)    // Автоматически логирует все входящие HTTP-запросы
	router.Use(middleware.Recoverer) // Защищает сервер от падения при критических ошибках

	h.RegisterRoutes(router)

	srv := &http.Server{
		Addr:         cfg.HTTPServer.Address, // Берем порт из конфига (например, "localhost:8080")
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	go func() {
		log.Info("starting http server", slog.String("address", cfg.HTTPServer.Address))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("failed to start server", slog.String("error", err.Error()))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Info("shutting down server gracefully...")

	ctxShutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctxShutdown); err != nil {
		log.Error("failed to gracefully shutdown server", slog.String("error", err.Error()))
	}

	log.Info("service successfully stopped")
}

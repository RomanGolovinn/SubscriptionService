package main

import (
	"log/slog"

	"github.com/RomanGolovinn/SubscriptionService/internal/config"
	"github.com/RomanGolovinn/SubscriptionService/internal/logger"
)

func main() {
	cfg := config.MustLoad()

	log := logger.SetupLogger(cfg.Env)

	log.Info("starting subscription service", slog.String("env", cfg.Env))

	// TODO: 3. Подключение к PostgreSQL и запуск миграций (goose)

	// TODO: 4. Запуск HTTP-сервера (chi)

	log.Info("service successfully stopped")
}

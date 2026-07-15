package handler

import (
	"log/slog"

	_ "github.com/RomanGolovinn/SubscriptionService/docs"
	"github.com/RomanGolovinn/SubscriptionService/internal/service"
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"
)

// SubscriptionHandler управляет обработкой HTTP-запросов.
type SubscriptionHandler struct {
	log     *slog.Logger
	service service.SubscriptionService
}

// NewSubscriptionHandler создает новый экземпляр обработчика, принимая сервис бизнес-логики.
func NewSubscriptionHandler(log *slog.Logger, service service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		log:     log,
		service: service,
	}
}

// RegisterRoutes связывает HTTP-методы и пути с конкретными функциями.
func (h *SubscriptionHandler) RegisterRoutes(r chi.Router) {
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	// Группируем все маршруты под общим префиксом /subscriptions
	r.Route("/subscriptions", func(r chi.Router) {
		r.Post("/", h.Create)          // Создание подписки
		r.Get("/{id}", h.GetByID)      // Получение подписки по ID
		r.Put("/{id}", h.Update)       // Полное обновление подписки
		r.Delete("/{id}", h.Delete)    // Удаление подписки
		r.Get("/", h.List)             // Получение списка всех подписок
		r.Get("/cost", h.GetTotalCost) // Расчет стоимости за период (с фильтрами)
	})
}

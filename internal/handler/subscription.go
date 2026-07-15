package handler

import (
	"encoding/json"
	"net/http"

	"github.com/RomanGolovinn/SubscriptionService/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Response struct {
	Error string `json:"error,omitempty"`
}

// @Summary Создать подписку
// @Description Добавляет новую подписку в базу данных.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param input body domain.SubscriptionCreateDTO true "Данные подписки"
// @Success 201 {object} domain.Subscription
// @Failure 400 {object} Response
// @Router /subscriptions [post]
// Create принимает JSON, передает его в сервис и возвращает созданную подписку.
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var dto domain.SubscriptionCreateDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.log.Error("failed to decode request body: " + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: "invalid json body"})
		return
	}

	sub, err := h.service.Create(r.Context(), dto)
	if err != nil {
		h.log.Error("failed to create subscription: " + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

// @Summary Получить подписку по ID
// @Description Возвращает полную информацию о подписке по её UUID.
// @Tags subscriptions
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /subscriptions/{id} [get]
// GetByID достает ID из URL, запрашивает данные у сервиса и возвращает их.
func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: "invalid uuid parameter"})
		return
	}

	sub, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.log.Error("subscription not found: " + err.Error())
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(Response{Error: "subscription not found"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(sub)
}

// @Summary Обновить подписку
// @Description Полностью перезаписывает данные подписки по её ID.
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Param input body domain.SubscriptionCreateDTO true "Новые данные"
// @Success 200 "Успешное обновление"
// @Failure 400 {object} Response
// @Router /subscriptions/{id} [put]
// Update принимает ID из URL и новый JSON, передавая их в сервис для обновления.
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: "invalid uuid parameter"})
		return
	}

	var dto domain.SubscriptionCreateDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.log.Error("failed to decode request body: " + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: "invalid json body"})
		return
	}

	if err := h.service.Update(r.Context(), id, dto); err != nil {
		h.log.Error("failed to update subscription: " + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
}

// @Summary Удалить подписку
// @Description Удаляет подписку из базы данных.
// @Tags subscriptions
// @Produce json
// @Param id path string true "ID подписки (UUID)"
// @Success 200 "Успешное удаление"
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /subscriptions/{id} [delete]
// Delete достает ID из URL и командует сервису удалить запись.
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: "invalid uuid parameter"})
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.log.Error("failed to delete subscription: " + err.Error())
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(Response{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
}

// @Summary Список всех подписок
// @Description Возвращает массив всех существующих подписок.
// @Tags subscriptions
// @Produce json
// @Success 200 {array} domain.Subscription
// @Failure 500 {object} Response
// @Router /subscriptions [get]
// List запрашивает у сервиса все подписки и отдает их массивом.
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	subs, err := h.service.List(r.Context())
	if err != nil {
		h.log.Error("failed to list subscriptions: " + err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(Response{Error: "internal server error"})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(subs)
}

// @Summary Подсчет стоимости
// @Description Считает суммарную стоимость подписок за указанный период с возможностью фильтрации.
// @Tags subscriptions
// @Produce json
// @Param start_date query string true "Дата начала (формат MM-YYYY)"
// @Param end_date query string true "Дата окончания (формат MM-YYYY)"
// @Param user_id query string false "Фильтр по ID пользователя (UUID)"
// @Param service_name query string false "Фильтр по названию сервиса"
// @Success 200 "Возвращает объект с total_cost"
// @Failure 400 {object} Response
// @Router /subscriptions/cost [get]
// GetTotalCost достает фильтры из URL-параметров (?start_date=...) и возвращает итоговую сумму.
func (h *SubscriptionHandler) GetTotalCost(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")

	if startDateStr == "" || endDateStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: "start_date and end_date are required"})
		return
	}

	cost, err := h.service.CalculateCost(r.Context(), userIDStr, serviceName, startDateStr, endDateStr)
	if err != nil {
		h.log.Error("failed to calculate cost: " + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total_cost": cost,
	})
}

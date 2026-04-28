package handlers

import (
	"encoding/json"
	"errors"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
	"goeffective/internal/dto"
	"goeffective/internal/request"
	"goeffective/internal/response"
	"goeffective/internal/services"
	"net/http"
	"strconv"
	"time"
)

type SubscriptionHandler struct {
	service *services.SubscriptionService
	logger  *zap.Logger
}

func NewSubscriptionHandler(service *services.SubscriptionService, logger *zap.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{
		service: service,
		logger:  logger,
	}
}

func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	entities, err := h.service.List(r.Context())
	if err != nil {
		h.logger.Error("failed to list subscriptions", zap.Error(err))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entities)
}

func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	subscriptionRequest := request.CreateSubscriptionRequest{}
	if err := json.NewDecoder(r.Body).Decode(&subscriptionRequest); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := subscriptionRequest.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	entity, err := h.service.Create(r.Context(), dto.CreateSubscriptionDTO{
		ServiceName: subscriptionRequest.ServiceName,
		Price:       subscriptionRequest.Price,
		UserId:      subscriptionRequest.UserId,
		StartDate:   subscriptionRequest.GetDate(),
	})
	if err != nil {
		h.logger.Error("failed to create subscription", zap.Error(err))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := response.CreateSubscriptionResponse{
		Id:          entity.Id,
		ServiceName: entity.ServiceName,
		Price:       entity.Price,
		UserId:      entity.UserId.String(),
		StartDate:   entity.StartDate.Format("01-2006"),
		CreatedAt:   entity.CreatedAt.Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *SubscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, "invalid subscription id", http.StatusBadRequest)
		return
	}

	entity, err := h.service.GetById(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrSubscriptionNotFound) {
			http.Error(w, "subscription not found", http.StatusNotFound)
			return
		}
		h.logger.Error("failed to get subscription", zap.Error(err))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entity)
}

func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, "invalid subscription id", http.StatusBadRequest)
		return
	}

	subscriptionRequest := request.UpdateSubscriptionRequest{}
	if err := json.NewDecoder(r.Body).Decode(&subscriptionRequest); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := subscriptionRequest.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	entity, err := h.service.Update(r.Context(), dto.UpdateSubscriptionDTO{
		ID:          id,
		ServiceName: subscriptionRequest.ServiceName,
		Price:       subscriptionRequest.Price,
		StartDate:   subscriptionRequest.GetDate(),
	})
	if err != nil {
		if errors.Is(err, services.ErrSubscriptionNotFound) {
			http.Error(w, "subscription not found", http.StatusNotFound)
			return
		}
		h.logger.Error("failed to update subscription", zap.Error(err))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entity)
}

func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, "invalid subscription id", http.StatusBadRequest)
		return
	}

	err = h.service.Delete(r.Context(), dto.DeleteSubscriptionDTO{
		ID: id,
	})
	if err != nil {
		if errors.Is(err, services.ErrSubscriptionNotFound) {
			http.Error(w, "subscription not found", http.StatusNotFound)
			return
		}
		h.logger.Error("failed to delete subscription", zap.Error(err))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *SubscriptionHandler) Filter(w http.ResponseWriter, r *http.Request) {
	filter := request.FilterSubscriptionRequest{
		UserId:      r.URL.Query().Get("user_id"),
		ServiceName: r.URL.Query().Get("service_name"),
		From:        r.URL.Query().Get("from"),
		To:          r.URL.Query().Get("to"),
	}

	totalCost, err := h.service.GetTotalCost(
		r.Context(),
		dto.FilterSubscriptionDTO{
			ServiceName: filter.ServiceName,
			UserId:      filter.UserId,
			From:        filter.GetFromValue(),
			To:          filter.GetToValue(),
		},
	)
	if err != nil {
		h.logger.Error("filter query failed", zap.Error(err))
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"total_cost": totalCost})
}

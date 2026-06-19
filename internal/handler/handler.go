package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sub_aggregator/internal/model"
)

type SubscriptionService interface {
	CreateSubscription(sub *model.Subscription) error
	GetSubscription(id string) (*model.Subscription, error)
	DeleteSubscription(id string) error
	UpdateSubscription(sub *model.Subscription) error
	ListSubscriptions() ([]model.Subscription, error)
	GetTotalCost(userID, serviceName, fromDate, toDate string) (int, error)
}

type Handler struct {
	service SubscriptionService
}

func NewHandler(service SubscriptionService) *Handler {
	return &Handler{service: service}
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}

func (h *Handler) Router(w http.ResponseWriter, r *http.Request) {
	log.Printf("[INFO] Handler: %s %s", r.Method, r.URL.Path)

	if r.URL.Path == "/subscriptions/total-cost" {
		if r.Method == http.MethodGet {
			h.GetTotalCost(w, r)
			return
		}
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if r.URL.Path == "/subscriptions" || r.URL.Path == "/subscriptions/" {
		switch r.Method {
		case http.MethodPost:
			h.Create(w, r)
		case http.MethodGet:
			h.List(w, r)
		default:
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	if strings.HasPrefix(r.URL.Path, "/subscriptions/") {
		id := strings.TrimPrefix(r.URL.Path, "/subscriptions/")
		if id == "" {
			respondWithError(w, http.StatusBadRequest, "Missing ID")
			return
		}

		switch r.Method {
		case http.MethodGet:
			h.GetByID(w, r, id)
		case http.MethodPut:
			h.Update(w, r, id)
		case http.MethodDelete:
			h.Delete(w, r, id)
		default:
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	respondWithError(w, http.StatusNotFound, "Not found")
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var sub model.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if err := h.service.CreateSubscription(&sub); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondWithJSON(w, http.StatusCreated, sub)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request, id string) {
	sub, err := h.service.GetSubscription(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB error")
		return
	}
	if sub == nil {
		respondWithError(w, http.StatusNotFound, "Not found")
		return
	}
	respondWithJSON(w, http.StatusOK, sub)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	subs, err := h.service.ListSubscriptions()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB error")
		return
	}
	if subs == nil {
		subs = []model.Subscription{}
	}
	respondWithJSON(w, http.StatusOK, subs)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request, id string) {
	var sub model.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	sub.ID = id
	if err := h.service.UpdateSubscription(&sub); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, sub)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.service.DeleteSubscription(id); err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetTotalCost(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	total, err := h.service.GetTotalCost(q.Get("user_id"), q.Get("service_name"), q.Get("from_date"), q.Get("to_date"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, model.TotalCostResponse{TotalCost: total})
}

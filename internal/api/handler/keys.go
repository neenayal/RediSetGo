package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/neenayal/RediSetGo/internal/service"
)

type KeysHandler struct {
	service service.RedisService
}

func NewKeysHandler(service service.RedisService) *KeysHandler {
	return &KeysHandler{service: service}
}

type SetRequest struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

func (h *KeysHandler) SetKey(w http.ResponseWriter, r *http.Request) {
	var req SetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Key == "" {
		http.Error(w, "key is required", http.StatusBadRequest)
		return
	}

	err := h.service.SetKey(r.Context(), req.Key, req.Value, 0)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "key set successfully"})
}

func (h *KeysHandler) GetKey(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if key == "" {
		http.Error(w, "key is required", http.StatusBadRequest)
		return
	}

	val, err := h.service.GetKey(r.Context(), key)
	if err != nil {
		http.Error(w, "key not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"key":   key,
		"value": val,
	})
}

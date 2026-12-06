package handler

import (
	"encoding/json"
	"net/http"

	"cat-note-serve/internal/middleware"
	"cat-note-serve/internal/model"
	"cat-note-serve/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, false, "invalid JSON format", nil)
		return
	}

	res, err := h.authService.Register(req)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, false, err.Error(), nil)
		return
	}

	respondJSON(w, http.StatusCreated, true, "registration successful", res)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, false, "invalid JSON format", nil)
		return
	}

	res, err := h.authService.Login(req)
	if err != nil {
		respondJSON(w, http.StatusUnauthorized, false, err.Error(), nil)
		return
	}

	respondJSON(w, http.StatusOK, true, "login successful", res)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		respondJSON(w, http.StatusUnauthorized, false, "unauthorized", nil)
		return
	}

	user, err := h.authService.GetProfile(userID)
	if err != nil {
		respondJSON(w, http.StatusNotFound, false, err.Error(), nil)
		return
	}

	respondJSON(w, http.StatusOK, true, "cashier profile retrieved", user)
}

func respondJSON(w http.ResponseWriter, status int, success bool, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": success,
		"message": message,
		"data":    data,
	})
}

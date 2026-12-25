package http

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/nastisot/document-cache-service/internal/application/auth"
)

type AuthService interface {
	Register(ctx context.Context, input auth.RegisterInput) error
}

type AuthHandler struct {
	service AuthService
	logger  *slog.Logger
}

func NewAuthHandler(service AuthService, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		service: service,
		logger:  logger,
	}
}

type registerRequest struct {
	Token    string `json:"token"`
	Login    string `json:"login"`
	Password string `json:"pswd"`
}

type registerResponse struct {
	Login string `json:"login"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest

	if err := decodeJSON(w, r, &req); err != nil {
		handleError(w, r, h.logger, err)
		return
	}

	input := auth.RegisterInput{
		AdminToken: req.Token,
		Login:      req.Login,
		Password:   req.Password,
	}

	if err := h.service.Register(r.Context(), input); err != nil {
		handleError(w, r, h.logger, err)
		return
	}

	writeResponse(w, registerResponse{
		Login: req.Login,
	})
}

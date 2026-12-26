package http

import (
	"context"
	"log/slog"
	"mime"
	"net/http"

	"github.com/nastisot/document-cache-service/internal/application/auth"
)

type AuthService interface {
	Register(ctx context.Context, input auth.RegisterInput) error
	Login(ctx context.Context, input auth.LoginInput) (string, error)
	Logout(ctx context.Context, token string) error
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

type loginResponse struct {
	Token string `json:"token"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(
		r.Header.Get("Content-Type"),
	)

	if err != nil || mediaType != "application/x-www-form-urlencoded" {
		writeError(w, http.StatusBadRequest, "expected application/x-www-form-urlencoded")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodySize)

	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, "invalid form body")
		return
	}

	input := auth.LoginInput{
		Login:    r.PostForm.Get("login"),
		Password: r.PostForm.Get("pswd"),
	}

	token, err := h.service.Login(r.Context(), input)
	if err != nil {
		handleError(w, r, h.logger, err)
		return
	}

	writeResponse(w, loginResponse{
		Token: token,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")

	if err := h.service.Logout(r.Context(), token); err != nil {
		handleError(w, r, h.logger, err)
		return
	}

	writeResponse(w, map[string]bool{
		token: true,
	})
}

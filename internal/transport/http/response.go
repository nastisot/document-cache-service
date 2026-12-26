package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/nastisot/document-cache-service/internal/domain"
)

type apiResponse struct {
	Error    *apiError `json:"error,omitempty"`
	Response any       `json:"response,omitempty"`
	Data     any       `json:"data,omitempty"`
}

type apiError struct {
	Code int    `json:"code"`
	Text string `json:"text"`
}

func writeJSON(w http.ResponseWriter, status int, body apiResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(body)
}

func writeResponse(w http.ResponseWriter, response any) {
	writeJSON(w, http.StatusOK, apiResponse{
		Response: response,
	})
}

func writeData(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, apiResponse{
		Data: data,
	})
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, apiResponse{
		Error: &apiError{
			Code: status,
			Text: message,
		},
	})
}

func handleError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())

	case errors.Is(err, domain.ErrUserAlreadyExists):
		writeError(w, http.StatusBadRequest, "user already exists")

	case errors.Is(err, domain.ErrUnauthorized), errors.Is(err, domain.ErrSessionNotFound):
		writeError(w, http.StatusUnauthorized, "unauthorized")

	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "access denied")

	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusBadRequest, "user not found")

	case errors.Is(err, domain.ErrFileTooLarge):
		writeError(w, http.StatusBadRequest, "file too large")

	case errors.Is(err, domain.ErrJSONTooLarge):
		writeError(w, http.StatusBadRequest, "JSON data too large")

	case errors.Is(err, domain.ErrDocumentNotFound):
		writeError(w, http.StatusBadRequest, "document not found")

	default:
		logger.ErrorContext(
			r.Context(),
			"request failed",
			"method", r.Method,
			"error_type", errorType(err),
		)

		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func errorType(err error) string {
	return fmt.Sprintf("%T", err)
}

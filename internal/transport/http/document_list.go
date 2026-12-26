package http

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/nastisot/document-cache-service/internal/application/document"
	"github.com/nastisot/document-cache-service/internal/domain"
)

const documentTimeLayout = "2006-01-02 15:04:05"

type documentSummaryResponse struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	MIME    string   `json:"mime"`
	File    bool     `json:"file"`
	Public  bool     `json:"public"`
	Created string   `json:"created"`
	Grant   []string `json:"grant"`
}

type documentListResponse struct {
	Docs []documentSummaryResponse `json:"docs"`
}

func parseListInput(r *http.Request, userID int64) (document.ListInput, error) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return document.ListInput{}, fmt.Errorf("%w: invalid query parameters", domain.ErrInvalidInput)
	}

	for _, key := range []string{"token", "login", "key", "value", "limit"} {
		if len(query[key]) > 1 {
			return document.ListInput{}, fmt.Errorf("%w: duplicate query parameter", domain.ErrInvalidInput)
		}
	}

	if query.Has("key") != query.Has("value") {
		return document.ListInput{}, fmt.Errorf("%w: both key and value are required", domain.ErrInvalidInput)
	}

	if query.Has("key") && (query.Get("key") == "" || query.Get("value") == "") {
		return document.ListInput{}, fmt.Errorf("%w: empty filter parameter", domain.ErrInvalidInput)
	}

	input := document.ListInput{
		ViewerID:   userID,
		OwnerLogin: query.Get("login"),
		Key:        query.Get("key"),
		Value:      query.Get("value"),
	}

	if query.Has("limit") {
		limit, err := strconv.Atoi(query.Get("limit"))
		if err != nil || limit <= 0 {
			return document.ListInput{}, fmt.Errorf("%w: invalid list limit", domain.ErrInvalidInput)
		}

		input.Limit = limit
	}

	return input, nil
}

func (h *DocumentHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		handleError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	input, err := parseListInput(r, userID)
	if err != nil {
		handleError(w, r, h.logger, err)
		return
	}

	documents, err := h.service.List(r.Context(), input)
	if err != nil {
		handleError(w, r, h.logger, err)
		return
	}

	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		return
	}

	response := documentListResponse{
		Docs: make([]documentSummaryResponse, 0, len(documents)),
	}

	for _, doc := range documents {
		grants := doc.Grants
		if grants == nil {
			grants = []string{}
		}

		response.Docs = append(
			response.Docs,
			documentSummaryResponse{
				ID:     doc.ID,
				Name:   doc.Name,
				MIME:   doc.MIMEType,
				File:   doc.HasFile,
				Public: doc.IsPublic,
				Created: doc.CreatedAt.UTC().Format(
					documentTimeLayout,
				),
				Grant: grants,
			},
		)
	}

	writeData(w, response)
}

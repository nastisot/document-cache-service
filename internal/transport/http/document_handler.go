package http

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/nastisot/document-cache-service/internal/application/document"
	"github.com/nastisot/document-cache-service/internal/domain"
)

type DocumentService interface {
	Upload(ctx context.Context, input document.UploadInput) (domain.Document, error)
	List(ctx context.Context, input document.ListInput) ([]document.DocumentSummary, error)
	Get(ctx context.Context, input document.GetInput) (document.GetResult, error)
	Delete(ctx context.Context, input document.DeleteInput) error
}

type DocumentHandler struct {
	service       DocumentService
	authenticator Authenticator
	logger        *slog.Logger
	maxFileSize   int64
	maxJSONSize   int64
}

func NewDocumentHandler(service DocumentService, authenticator Authenticator, logger *slog.Logger, maxFileSize int64, maxJSONSize int64) *DocumentHandler {
	return &DocumentHandler{
		service:       service,
		authenticator: authenticator,
		logger:        logger,
		maxFileSize:   maxFileSize,
		maxJSONSize:   maxJSONSize,
	}
}

type uploadMeta struct {
	Name     string   `json:"name"`
	File     bool     `json:"file"`
	Public   bool     `json:"public"`
	Token    string   `json:"token"`
	MIMEType string   `json:"mime"`
	Grant    []string `json:"grant"`
}

type uploadResponse struct {
	JSON json.RawMessage `json:"json,omitempty"`
	File string          `json:"file,omitempty"`
}

func (h *DocumentHandler) Upload(w http.ResponseWriter, r *http.Request) {
	parts, err := parseUpload(w, r, h.maxFileSize, h.maxJSONSize)
	if err != nil {
		handleError(w, r, h.logger, err)
		return
	}
	defer parts.cleanup()

	userID, err := h.authenticator.Authenticate(r.Context(), parts.meta.Token)
	if err != nil {
		handleError(w, r, h.logger, err)
		return
	}

	var fileReader io.Reader

	if parts.file != nil {
		fileReader = parts.file
	}

	input := document.UploadInput{
		OwnerID:     userID,
		Name:        parts.meta.Name,
		MIMEType:    parts.meta.MIMEType,
		IsPublic:    parts.meta.Public,
		HasFile:     parts.meta.File,
		JSONData:    parts.jsonData,
		File:        fileReader,
		GrantLogins: parts.meta.Grant,
	}

	doc, err := h.service.Upload(r.Context(), input)
	if err != nil {
		handleError(w, r, h.logger, err)
		return
	}

	response := uploadResponse{
		JSON: json.RawMessage(doc.JSONData),
	}

	if doc.HasFile() {
		response.File = doc.Name
	}

	writeData(w, response)
}

package http

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/nastisot/document-cache-service/internal/application/document"
	"github.com/nastisot/document-cache-service/internal/domain"
)

func (h *DocumentHandler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		handleError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	result, err := h.service.Get(
		r.Context(),
		document.GetInput{
			ViewerID:     userID,
			DocumentID:   r.PathValue("id"),
			MetadataOnly: r.Method == http.MethodHead,
		},
	)
	if err != nil {
		handleError(w, r, h.logger, err)
		return
	}

	if result.File != nil {
		defer result.File.Close()
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	if result.HasFile {
		h.writeFile(w, r, result)
		return
	}

	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		return
	}

	writeData(w, json.RawMessage(result.JSONData))
}

func (h *DocumentHandler) writeFile(w http.ResponseWriter, r *http.Request, result document.GetResult) {
	if r.Method != http.MethodHead && result.File == nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", result.MIMEType)
	w.Header().Set("Content-Length", strconv.FormatInt(result.FileSize, 10))

	disposition := mime.FormatMediaType(
		"attachment",
		map[string]string{
			"filename": result.Name,
		},
	)

	if disposition == "" {
		disposition = "attachment"
	}

	w.Header().Set("Content-Disposition", disposition)
	w.WriteHeader(http.StatusOK)

	if r.Method == http.MethodHead {
		return
	}

	written, err := io.Copy(w, result.File)
	if err != nil {
		h.logger.WarnContext(
			r.Context(),
			"file transfer interrupted",
			"bytes_written", written,
			"expected_bytes", result.FileSize,
		)
		return
	}

	if written != result.FileSize {
		h.logger.WarnContext(
			r.Context(),
			"unexpected file content length",
			"bytes_written", written,
			"expected_bytes", result.FileSize,
		)
	}
}

package http

import (
	"net/http"

	"github.com/nastisot/document-cache-service/internal/application/document"
	"github.com/nastisot/document-cache-service/internal/domain"
)

func (h *DocumentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r.Context())
	if !ok {
		handleError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	id := r.PathValue("id")

	err := h.service.Delete(r.Context(),
		document.DeleteInput{
			OwnerID:    userID,
			DocumentID: id,
		},
	)
	if err != nil {
		handleError(w, r, h.logger, err)
		return
	}

	writeResponse(w, map[string]bool{
		id: true,
	})
}

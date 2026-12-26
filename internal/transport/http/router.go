package http

import "net/http"

func NewRouter(authHandler *AuthHandler, documentHandler *DocumentHandler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)

	mux.HandleFunc("POST /api/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth", authHandler.Login)
	mux.HandleFunc("DELETE /api/auth/{token}", authHandler.Logout)

	if documentHandler != nil {
		mux.HandleFunc("POST /api/docs", documentHandler.Upload)
	}

	return mux
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

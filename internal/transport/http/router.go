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
		protected := AuthMiddleware(documentHandler.authenticator, documentHandler.logger)
		mux.Handle("GET /api/docs", HeadMiddleware(protected(http.HandlerFunc(documentHandler.List))))
		mux.Handle("GET /api/docs/{id}", HeadMiddleware(protected(http.HandlerFunc(documentHandler.Get))))
		mux.Handle("DELETE /api/docs/{id}", protected(http.HandlerFunc(documentHandler.Delete)))
	}

	return mux
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

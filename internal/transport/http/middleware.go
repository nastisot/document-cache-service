package http

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
)

type Authenticator interface {
	Authenticate(ctx context.Context, token string) (int64, error)
}

type contextKey uint8

const userIDKey contextKey = iota

func AuthMiddleware(authenticator Authenticator, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			query, err := url.ParseQuery(r.URL.RawQuery)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid query parameters")
				return
			}

			if len(query["token"]) > 1 {
				writeError(w, http.StatusBadRequest, "duplicate token parameter")
				return
			}

			token := query.Get("token")

			userID, err := authenticator.Authenticate(r.Context(), token)
			if err != nil {
				handleError(w, r, logger, err)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)

			next.ServeHTTP(w, r.WithContext(ctx))
		},
		)
	}
}

func userIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDKey).(int64)
	return userID, ok
}

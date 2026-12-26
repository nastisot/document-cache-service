package http

import "net/http"

type headResponseWriter struct {
	http.ResponseWriter
}

func (w headResponseWriter) Write(p []byte) (int, error) {
	return len(p), nil
}

func HeadMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w = headResponseWriter{
				ResponseWriter: w,
			}
		}

		next.ServeHTTP(w, r)
	})
}

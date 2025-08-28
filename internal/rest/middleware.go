package rest

import (
	"context"
	"net/http"

	"github.com/virgoaugustine/go-url-shortener/internal/helpers"
)

type Middleware func(http.Handler) http.Handler

func WithRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = helpers.GenerateUUID(10)
		}
		ctx = context.WithValue(ctx, "requestID", requestID)
		w.Header().Set("X-Request-ID", requestID)

		next.ServeHTTP(w, r.WithContext(ctx))

	})
}

func Chain(h http.Handler, m ...Middleware) http.Handler {
	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}
	return h
}

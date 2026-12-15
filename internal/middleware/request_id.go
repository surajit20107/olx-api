package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

const (
	requestID = "X-Request-ID"
)

func RequestId(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(requestID)
		if id == "" {
			id = uuid.NewString()
		}

		w.Header().Add(requestID, id)
		ctx := context.WithValue(r.Context(), requestID, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

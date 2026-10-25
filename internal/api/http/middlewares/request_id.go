package middlewares

import (
	"log/slog"
	"net/http"
	"regexp"

	"support_bot/internal/pkg/httplib"
	"support_bot/internal/pkg/logger"

	"github.com/google/uuid"
)

const (
	RequestIDHeader = "X-Request-ID"
)

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

func (mw *MW) RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if !validRequestID.MatchString(id) {
			id = uuid.New().String()
		}

		ctx := httplib.WithRequestID(r.Context(), id)

		ctx = logger.AppendCtx(ctx, slog.String("request_id", id))

		w.Header().Set(RequestIDHeader, id)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

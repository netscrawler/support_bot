package httplib

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

// HTTPError is an error that knows how to render itself as a RespondJSON HTTP
// response: {code,message,error,request_id,fields?}.
type HTTPError struct {
	Code      int          `json:"code"`
	Message   string       `json:"message"`
	Kind      string       `json:"error"`
	RequestID string       `json:"request_id"`
	Fields    []FieldError `json:"fields,omitempty"`
	Revision  int64        `json:"revision,omitempty"`
	ETag      string       `json:"etag,omitempty"`
}

// FieldError describes a single invalid request field.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
}

// NewHTTPError builds an error; kind is a stable snake_case code.
func NewHTTPError(code int, kind, message string) *HTTPError {
	return &HTTPError{Code: code, Kind: kind, Message: message}
}

// ValidationFailed returns the standard 422 error for field validation.
func ValidationFailed(message string, fields ...FieldError) *HTTPError {
	e := NewHTTPError(
		http.StatusUnprocessableEntity,
		"validation_failed",
		message,
	)

	e.Fields = fields

	return e
}

func (e *HTTPError) Error() string {
	return e.Message
}

// WriteCtx sets the response status to e.Code and writes e as a JSON body with
// the request ID from r's context. It encodes a copy: Err* values are shared.
func (e *HTTPError) WriteCtx(w http.ResponseWriter, r *http.Request) {
	out := *e

	out.RequestID = RequestIDFrom(r.Context())

	w.Header().Set("Content-Type", "application/json")

	if out.ETag != "" {
		w.Header().Set("ETag", out.ETag)
	}

	w.WriteHeader(out.Code)

	if err := json.NewEncoder(w).Encode(&out); err != nil {
		slog.Error("write HTTP error", slog.Any("error", err))
	}
}

type requestIDKey struct{}

// WithRequestID returns ctx carrying the request ID.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestIDFrom returns the request ID stored in ctx, or "".
func RequestIDFrom(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		return id
	}

	return ""
}

var (
	ErrBadRequest = NewHTTPError(
		http.StatusBadRequest,
		"bad_request",
		"the request could not be understood or was missing required parameters",
	)
	ErrUnauthorized = NewHTTPError(
		http.StatusUnauthorized,
		"unauthorized",
		"authentication is required and has failed or has not been provided",
	)
	ErrForbidden = NewHTTPError(
		http.StatusForbidden,
		"forbidden",
		"you do not have permission to access this resource",
	)
	ErrNotFound = NewHTTPError(
		http.StatusNotFound,
		"not_found",
		"the requested resource could not be found",
	)
	ErrConflict = NewHTTPError(
		http.StatusConflict,
		"conflict",
		"the request conflicts with the current state of the resource",
	)
	ErrGone = NewHTTPError(
		http.StatusGone,
		"link_expired",
		"the link has expired",
	)
	ErrInternal = NewHTTPError(
		http.StatusInternalServerError,
		"internal",
		"an unexpected error occurred while processing the request",
	)
)

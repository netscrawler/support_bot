package auth

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"support_bot/internal/audit"
	"support_bot/internal/pkg/httplib"
)

// ErrCSRF — ответ на проваленную проверку Origin или CSRF-токена.
var ErrCSRF = httplib.NewHTTPError(
	http.StatusForbidden, "csrf_failed", "CSRF check failed",
)

// originOK: отсутствующий Origin допустим, присутствующий должен совпасть с публичным.
func originOK(r *http.Request, publicOrigin string) bool {
	o := r.Header.Get("Origin")

	return o == "" || o == strings.TrimSuffix(publicOrigin, "/")
}

// CheckOrigin отклоняет запросы с чужим Origin (для login, где токена ещё нет).
func CheckOrigin(publicOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !originOK(r, publicOrigin) {
				ErrCSRF.WriteCtx(w, r)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// CheckCSRF проверяет, что X-CSRF-Token совпадает с токеном сессии, Origin пуст или публичный.
func CheckCSRF(r *http.Request, p Principal, publicOrigin string) bool {
	if p.Method == audit.MethodToken {
		return true // токен в заголовке не отправляется браузером сам — CSRF неприменим
	}

	h := r.Header.Get("X-Csrf-Token")

	return h != "" && originOK(r, publicOrigin) &&
		subtle.ConstantTimeCompare([]byte(h), []byte(p.CSRFToken)) == 1
}

// CSRF проверяет X-CSRF-Token и Origin у небезопасных методов; ставится после Authenticate.
func CSRF(publicOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)

				return
			}

			p, ok := PrincipalFrom(r.Context())
			if !ok {
				httplib.ErrUnauthorized.WriteCtx(w, r)

				return
			}

			if !CheckCSRF(r, p, publicOrigin) {
				ErrCSRF.WriteCtx(w, r)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

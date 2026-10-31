package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/netip"

	openapi "support_bot/docs/lk"
	"support_bot/internal/api/http/handlers"
	"support_bot/internal/api/http/middlewares"
	"support_bot/internal/auth"
	"support_bot/internal/lk"
	"support_bot/internal/pkg/httplib"
)

type Server struct {
	srv    *http.Server
	router *httplib.Router

	cfg *Config
	log *slog.Logger
}

// LKDeps — зависимости маршрутов личного кабинета.
type LKDeps struct {
	Auth     *handlers.AuthHandler
	Sessions *auth.Sessions
	Limiter  *auth.RateLimiter
	Trusted  []netip.Prefix
}

func New(
	cfg *Config,
	lkCfg *lk.Config,
	reportHandler *handlers.Handler,
	lkDeps LKDeps,
	log *slog.Logger,
) *Server {
	router := httplib.NewRouter()
	mw := middlewares.NewMiddleware(log, cfg.MaxBodyBytes)

	// Group() снимает копию текущей цепочки middleware, поэтому Use() должен
	// быть вызван до регистрации групп/роутов — иначе они получат пустую цепочку.
	router.Use(
		mw.RequestID,
		mw.RecoverMiddleware,
		mw.Metrics,
		mw.Trace,
		mw.Gzip,
		mw.LogRequest,
	)

	router.Get(
		"/api/v1/openapi.yaml",
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/yaml")

			if _, err := w.Write(openapi.Spec); err != nil {
				log.Warn("write openapi spec", slog.Any("error", err))
			}
		},
	)

	router.Group("/api/v1/public", func(r *httplib.Router) {
		r.Get("/report/{report_id}", reportHandler.GetGeneratedReportByID)
	})

	// Маршруты auth/lk регистрируются здесь только при lk.enabled; catch-all
	// всегда, чтобы 404 прошёл через цепочку группы (JSON, request id, no-store).
	notFound := func(w http.ResponseWriter, r *http.Request) {
		httplib.ErrNotFound.WriteCtx(w, r)
	}

	for _, prefix := range []string{"/api/v1/auth", "/api/v1/lk"} {
		router.Group(prefix, func(r *httplib.Router) {
			r.Use(mw.NoStore)
			r.HandleFunc("", "/", notFound)
		})
	}

	if lkCfg.Enabled {
		router.Group("/api/v1/auth", func(r *httplib.Router) {
			r.Use(mw.NoStore)

			r.Group("", func(r *httplib.Router) {
				// Лимитер стоит до разбора тела.
				r.Use(
					auth.Middleware(lkDeps.Limiter, lkDeps.Trusted),
					auth.CheckOrigin(lkCfg.PublicOrigin),
				)
				r.Post("/login", lkDeps.Auth.Login)
			})

			// Logout сам разбирает cookie: просроченная сессия не даёт 401.
			r.Post("/logout", lkDeps.Auth.Logout)

			r.Group("", func(r *httplib.Router) {
				r.Use(
					lkDeps.Sessions.Authenticate(lkDeps.Trusted, log),
					auth.RequireSession,
					auth.CSRF(lkCfg.PublicOrigin),
				)
				r.Get("/me", lkDeps.Auth.Me)
				r.Get("/sessions", lkDeps.Auth.ListSessions)
				r.Delete("/sessions/{session_id}", lkDeps.Auth.DeleteSession)
				r.Get("/tokens", lkDeps.Auth.ListTokens)
				r.Post("/tokens", lkDeps.Auth.CreateToken)
				r.Delete("/tokens/{token_id}", lkDeps.Auth.RevokeToken)
			})
		})
	}

	return &Server{
		srv: &http.Server{
			Addr:                cfg.Addr(),
			Handler:             router.Mux(),
			ReadTimeout:         cfg.ReadTimeout,
			ReadHeaderTimeout:   cfg.ReadHeaderTimeout,
			WriteTimeout:        cfg.WriteTimeout,
			IdleTimeout:         cfg.IdleTimeout,
			MaxHeaderBytes:      cfg.MaxHeaderBytes,
			MaxHeaderValueCount: cfg.MaxHeaderValueCount,
		},
		cfg:    cfg,
		router: router,
		log:    log,
	}
}

func (s *Server) Addr() string {
	return s.srv.Addr
}

// Router returns the underlying router so callers can register routes
// after construction, once all handler dependencies are built.
func (s *Server) Router() *httplib.Router {
	return s.router
}

func (s *Server) Run() error {
	if err := s.srv.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (s *Server) Start() {
	go func() {
		if err := s.Run(); err != nil {
			s.log.Error("http server stopped", slog.Any("error", err))
		}
	}()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}

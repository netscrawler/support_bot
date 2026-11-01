package authmw

import (
	"net/http"

	"support_bot/internal/auth"
	"support_bot/internal/pkg/httplib"
)

type PermRoute struct {
	Method  string
	Pattern string
	Perm    auth.Perm
}

type PermRouter struct {
	router *httplib.Router
	routes *[]PermRoute
}

func NewPermRouter(r *httplib.Router) *PermRouter {
	return &PermRouter{router: r, routes: &[]PermRoute{}}
}

func (r *PermRouter) Routes() []PermRoute {
	return append([]PermRoute(nil), (*r.routes)...)
}

func (r *PermRouter) Use(mw ...httplib.Middleware) { r.router.Use(mw...) }

func (r *PermRouter) Group(prefix string, fn func(*PermRouter)) {
	r.router.Group(prefix, func(child *httplib.Router) {
		fn(&PermRouter{router: child, routes: r.routes})
	})
}

func (r *PermRouter) Handle(
	method httplib.HTTPMethod,
	pattern string,
	perm auth.Perm,
	h http.Handler,
) {
	*r.routes = append(
		*r.routes,
		PermRoute{
			Method:  string(method),
			Pattern: r.router.Prefix() + pattern,
			Perm:    perm,
		},
	)
	r.router.Handle(method, pattern, httplib.Chain(h, RequirePerm(perm)))
}

func (r *PermRouter) HandleFunc(
	method httplib.HTTPMethod,
	pattern string,
	perm auth.Perm,
	h http.HandlerFunc,
) {
	r.Handle(method, pattern, perm, h)
}

func (r *PermRouter) Get(pattern string, perm auth.Perm, h http.HandlerFunc) {
	r.HandleFunc(httplib.GET, pattern, perm, h)
}

func (r *PermRouter) Post(pattern string, perm auth.Perm, h http.HandlerFunc) {
	r.HandleFunc(httplib.POST, pattern, perm, h)
}

func (r *PermRouter) Put(pattern string, perm auth.Perm, h http.HandlerFunc) {
	r.HandleFunc(httplib.PUT, pattern, perm, h)
}

func (r *PermRouter) Delete(
	pattern string,
	perm auth.Perm,
	h http.HandlerFunc,
) {
	r.HandleFunc(httplib.DELETE, pattern, perm, h)
}

package auth

import (
	"net/http"

	"support_bot/internal/pkg/httplib"
)

// PermRoute — запись реестра: метод, полный шаблон и право из матрицы.
type PermRoute struct {
	Method  string
	Pattern string
	Perm    Perm
}

// PermRouter — обёртка над httplib.Router: право — обязательный аргумент
// регистрации маршрута, поэтому маршрут ЛК без права не собирается.
// Право проверяет RequirePerm — самый внутренний middleware, он стоит
// после Authenticate и CSRF, добавленных группой через Use.
type PermRouter struct {
	router *httplib.Router
	routes *[]PermRoute // реестр общий для обёртки и её групп
}

// NewPermRouter оборачивает роутер (обычно группу httplib) реестром маршрутов.
func NewPermRouter(r *httplib.Router) *PermRouter {
	return &PermRouter{router: r, routes: &[]PermRoute{}}
}

// Routes returns a copy of the registry: routes registered on this router
// and its groups, each with the permission guarding it.
func (r *PermRouter) Routes() []PermRoute {
	return append([]PermRoute(nil), *r.routes...)
}

// Use делегирует middleware нижележащему роутеру.
func (r *PermRouter) Use(mw ...httplib.Middleware) {
	r.router.Use(mw...)
}

// Group создаёт группу с унаследованными префиксом, middleware
// и общим реестром маршрутов.
func (r *PermRouter) Group(prefix string, fn func(r *PermRouter)) {
	r.router.Group(prefix, func(child *httplib.Router) {
		fn(&PermRouter{router: child, routes: r.routes})
	})
}

// Handle регистрирует маршрут с обязательным правом: RequirePerm(perm)
// оборачивает обработчик изнутри цепочки middleware группы.
func (r *PermRouter) Handle(
	method httplib.HTTPMethod,
	pattern string,
	perm Perm,
	h http.Handler,
) {
	*r.routes = append(*r.routes, PermRoute{
		Method:  string(method),
		Pattern: r.router.Prefix() + pattern,
		Perm:    perm,
	})

	r.router.Handle(method, pattern, httplib.Chain(h, RequirePerm(perm)))
}

// HandleFunc — то же для http.HandlerFunc.
func (r *PermRouter) HandleFunc(
	method httplib.HTTPMethod,
	pattern string,
	perm Perm,
	h http.HandlerFunc,
) {
	r.Handle(method, pattern, perm, h)
}

func (r *PermRouter) Get(pattern string, perm Perm, h http.HandlerFunc) {
	r.HandleFunc(httplib.GET, pattern, perm, h)
}

func (r *PermRouter) Post(pattern string, perm Perm, h http.HandlerFunc) {
	r.HandleFunc(httplib.POST, pattern, perm, h)
}

func (r *PermRouter) Delete(pattern string, perm Perm, h http.HandlerFunc) {
	r.HandleFunc(httplib.DELETE, pattern, perm, h)
}

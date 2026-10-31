package auth

import (
	"net/http"
	"slices"

	"support_bot/internal/pkg/httplib"
)

// Perm — именованное право матрицы ролей (ТЗ 4.1).
type Perm string

const (
	// PermSelfManage — свой профиль: свои сессии, API-токены, пароль,
	// привязка Telegram, а также /me и /logout.
	PermSelfManage Perm = "self.manage"
	// PermUsersManage — учётки, роли, полномочия, группы доступа
	// (создание, правка, удаление), сопоставление с AD.
	PermUsersManage Perm = "users.manage"
)

// Роли матрицы: в БД и Principal роль хранится строкой.
const (
	RoleAdmin  = "admin"
	RoleEditor = "editor"
	RoleViewer = "viewer"
)

// Матрица прав ТЗ 4.1 (LK-ROLE-01): право → роли. Роль лежит в Principal
// и читается из БД при каждом Authenticate, поэтому право вычисляется по
// текущему состоянию учётки на каждом запросе: понижение роли действует
// уже на следующий запрос.
var permRoles = map[Perm][]string{
	PermSelfManage:  {RoleAdmin, RoleEditor, RoleViewer},
	PermUsersManage: {RoleAdmin},
}

// Allowed — разрешено ли role право perm по матрице; неизвестная роль
// или право не разрешены.
func Allowed(role string, perm Perm) bool {
	roles, ok := permRoles[perm]
	if !ok {
		return false
	}

	return slices.Contains(roles, role)
}

// Known — право perm объявлено в матрице (проверка реестра маршрутов
// на опечатки в правах).
func Known(perm Perm) bool {
	_, ok := permRoles[perm]

	return ok
}

// ErrPermissionDenied — ответ на запрос к маршруту, право на который
// роли учётки не выдано (LK-ROLE-01: нарушение права — 403).
var ErrPermissionDenied = httplib.NewHTTPError(
	http.StatusForbidden, "permission_denied",
	"the account role does not grant access to this operation",
)

// RequirePerm пропускает запрос, только если роль Principal'а имеет право
// perm, иначе 403 permission_denied. Ставится после Authenticate — в группе
// маршрутов после CSRF; право назначается маршруту при регистрации
// (auth.PermRouter), а не в обработчиках.
func RequirePerm(perm Perm) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := PrincipalFrom(r.Context())
			if !ok || !Allowed(p.Role, perm) {
				ErrPermissionDenied.WriteCtx(w, r)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

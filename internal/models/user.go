package models

import (
	"math/rand/v2"
)

// Роли определяют полномочия пользователя Telegram-бота.
const (
	// PrimaryAdminRole — роль главного администратора.
	PrimaryAdminRole = "primary"
	// AdminRole — роль администратора.
	AdminRole = "admin"
	// UserRole — роль обычного пользователя.
	UserRole = "user"
)

// Значения отказа обозначают запрещённое действие пользователя.
const (
	// Denied — отказ в доступе.
	Denied = "denied"
)

// User хранит учётную запись пользователя Telegram-бота.
type User struct {
	// ID — внутренний идентификатор пользователя.
	ID int `db:"id" json:"id"`
	// TelegramID — идентификатор пользователя Telegram.
	TelegramID int64 `db:"telegram_id" json:"telegram_id"`
	// Username — имя пользователя Telegram.
	Username string `db:"username" json:"username"`
	// FirstName — имя пользователя.
	FirstName string `db:"first_name" json:"first_name"`
	// LastName — фамилия пользователя, если указана.
	LastName *string `db:"last_name" json:"last_name"`
	// Role — роль пользователя.
	Role string `db:"role" json:"role"` // admin или user или primary
}

// NewUser создаёт пользователя Telegram-бота с указанной ролью.
func NewUser(
	tgID int64,
	username, firstname string,
	lastname *string,
	isAdmin bool,
) User {
	u := User{
		TelegramID: tgID,
		Username:   username,
		FirstName:  firstname,
		LastName:   lastname,
		Role:       UserRole,
	}

	if isAdmin {
		u.Role = AdminRole
	}

	return u
}

// NewEmptyUser создаёт пользователя без Telegram-профиля со случайным идентификатором.
func NewEmptyUser(username string, isAdmin bool) User {
	role := UserRole

	if isAdmin {
		role = AdminRole
	}

	return User{
		TelegramID: rand.Int64(), //nolint:gosec // G404: ID пользователя не секрет, криптостойкость не нужна
		Username:   username,
		Role:       role,
	}
}

// IsAdmin сообщает, есть ли у пользователя права администратора.
func (u *User) IsAdmin() bool {
	return u.Role == AdminRole || u.Role == PrimaryAdminRole
}

// IsPrimaryAdmin сообщает, является ли пользователь главным администратором.
func (u *User) IsPrimaryAdmin() bool {
	return u.Role == PrimaryAdminRole
}

// Package dto contains the JSON wire types used by LK HTTP handlers.
package dto

import (
	"support_bot/internal/audit"
	"support_bot/internal/auth"
	"support_bot/internal/db/sqlcgen"

	"github.com/google/uuid"
)

const (
	TimeLayout = "2006-01-02T15:04:05.000Z07:00"
)

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type ResetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

// MeResponse is the current account profile.
type MeResponse struct {
	ID                 string   `json:"id"`
	Login              string   `json:"login"`
	DisplayName        string   `json:"display_name"`
	Email              string   `json:"email"`
	Source             string   `json:"source"`
	Role               string   `json:"role"`
	Permissions        []string `json:"permissions"`
	Groups             []string `json:"groups"`
	TelegramLinked     bool     `json:"telegram_linked"`
	CSRFToken          *string  `json:"csrf_token"`
	MustChangePassword bool     `json:"must_change_password"`
}

func Me(p auth.Principal) MeResponse {
	var csrf *string

	if p.Method != audit.MethodToken {
		csrf = &p.CSRFToken
	}

	return MeResponse{
		ID: p.AccountID.String(), Login: p.Login, DisplayName: p.DisplayName,
		Email: p.Email, Source: p.Source, Role: p.Role,
		Permissions: p.Permissions, Groups: []string{},
		CSRFToken: csrf, MustChangePassword: p.MustChangePassword,
	}
}

type Session struct {
	ID            string  `json:"id"`
	CreatedAt     string  `json:"created_at"`
	LastRequestAt string  `json:"last_request_at"`
	IP            *string `json:"ip"`
	UserAgent     string  `json:"user_agent"`
	Current       bool    `json:"current"`
}

func SessionFrom(row sqlcgen.ListSessionsRow, current uuid.UUID) Session {
	out := Session{
		ID:            uuid.UUID(row.ID.Bytes).String(),
		CreatedAt:     row.CreatedAt.Time.UTC().Format(TimeLayout),
		LastRequestAt: row.LastRequestAt.Time.UTC().Format(TimeLayout),
		UserAgent:     row.UserAgent,
		Current:       row.ID.Bytes == current,
	}
	if row.Ip != nil {
		ip := row.Ip.String()

		out.IP = &ip
	}

	return out
}

type CreateTokenRequest struct {
	Name    string `json:"name"`
	TTLDays *int   `json:"ttl_days"`
}

type Token struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Prefix     string  `json:"prefix"`
	CreatedAt  string  `json:"created_at"`
	ExpiresAt  string  `json:"expires_at"`
	LastUsedAt *string `json:"last_used_at"`
}

func TokenFrom(row sqlcgen.ListAPITokensRow) Token {
	out := Token{
		ID:        uuid.UUID(row.ID.Bytes).String(),
		Name:      row.Name,
		Prefix:    row.Prefix,
		CreatedAt: row.CreatedAt.Time.UTC().Format(TimeLayout),
		ExpiresAt: row.ExpiresAt.Time.UTC().Format(TimeLayout),
	}
	if row.LastUsedAt.Valid {
		used := row.LastUsedAt.Time.UTC().Format(TimeLayout)

		out.LastUsedAt = &used
	}

	return out
}

type CreatedToken struct {
	Token

	Value string `json:"token"`
}

func NewCreatedToken(token auth.CreatedToken) CreatedToken {
	return CreatedToken{
		ID: token.ID.String(), Name: token.Name, Prefix: token.Prefix,
		CreatedAt: token.CreatedAt.UTC().Format(TimeLayout),
		ExpiresAt: token.ExpiresAt.UTC().Format(TimeLayout),
		Value:     token.Token,
	}
}

// GroupRef is the compact group representation embedded in user responses
// and returned to editors in the groups list.
type GroupRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func GroupRefFrom(g auth.Group) GroupRef {
	return GroupRef{ID: g.ID.String(), Name: g.Name}
}

type Group struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Revision  int64  `json:"revision"`
	CreatedAt string `json:"created_at"`
}

func GroupFrom(g auth.Group) Group {
	return Group{
		ID: g.ID.String(), Name: g.Name, Revision: g.Revision,
		CreatedAt: g.CreatedAt.UTC().Format(TimeLayout),
	}
}

type GroupRequest struct {
	Name string `json:"name"`
}

type UserCreateRequest struct {
	Login       string   `json:"login"`
	DisplayName string   `json:"display_name"`
	Email       string   `json:"email"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
	Groups      []string `json:"groups"`
	Password    string   `json:"password"`
}

type UserUpdateRequest struct {
	DisplayName string   `json:"display_name"`
	Email       string   `json:"email"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions"`
	Groups      []string `json:"groups"`
	Disabled    bool     `json:"disabled"`
}

type User struct {
	ID             string     `json:"id"`
	Login          string     `json:"login"`
	DisplayName    string     `json:"display_name"`
	Email          string     `json:"email"`
	Source         string     `json:"source"`
	Role           string     `json:"role"`
	Permissions    []string   `json:"permissions"`
	Groups         []GroupRef `json:"groups"`
	Disabled       bool       `json:"disabled"`
	Locked         bool       `json:"locked"`
	TelegramLinked bool       `json:"telegram_linked"`
	LastLoginAt    *string    `json:"last_login_at"`
	CreatedAt      string     `json:"created_at"`
	Revision       int64      `json:"revision"`
}

func UserFrom(acc auth.AdminAccount) User {
	groups := make([]GroupRef, 0, len(acc.Groups))
	for _, g := range acc.Groups {
		groups = append(groups, GroupRef{ID: g.ID.String(), Name: g.Name})
	}

	out := User{
		ID:          acc.ID.String(),
		Login:       acc.Login,
		DisplayName: acc.DisplayName,
		Email:       acc.Email,
		Source:      acc.Source,
		Role:        acc.Role,
		Permissions: auth.EffectivePermissions(acc.Role, acc.Permissions),
		Groups:      groups,
		Disabled:    acc.Disabled,
		Locked:      acc.Locked,
		CreatedAt: acc.CreatedAt.UTC().
			Format(TimeLayout),
		Revision: acc.Revision,
	}
	if !acc.LastLoginAt.IsZero() {
		lastLogin := acc.LastLoginAt.UTC().Format(TimeLayout)

		out.LastLoginAt = &lastLogin
	}

	return out
}

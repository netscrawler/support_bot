package models

import "time"

// PublicLink описывает ссылку для доступа к отчёту без входа в личный кабинет.
type PublicLink struct {
	// ID — идентификатор ссылки.
	ID string
	// Report — системное имя доступного по ссылке отчёта.
	Report string
	// CreatedAt — время создания ссылки.
	CreatedAt time.Time
	// ExpiresAt — время окончания доступа; nil означает бессрочную ссылку.
	ExpiresAt *time.Time
}

// Active сообщает, действует ли ссылка в момент now.
func (l PublicLink) Active(now time.Time) bool {
	return l.ExpiresAt == nil || l.ExpiresAt.After(now)
}

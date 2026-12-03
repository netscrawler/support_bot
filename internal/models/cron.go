// Package models содержит доменные модели отчётов, пользователей и событий.
package models

import (
	"errors"
	"fmt"

	"github.com/robfig/cron/v3"
)

// SheduleUnit связывает отчёт и тип события с cron-выражением.
type SheduleUnit struct {
	// Crontab — cron-выражение для запуска отчёта.
	Crontab string `db:"cron"`
	// Name — системное имя отчёта.
	Name string `db:"name"`

	// EventType — тип запускаемого события.
	EventType int `db:"event_type"`
}

// ReportCronEvent задаёт имя отчёта и расписания для запуска через очередь событий.
type ReportCronEvent struct {
	// Name — системное имя отчёта.
	Name string
	// CronName — имя расписания.
	CronName string
}

// String возвращает имя расписания вместе с cron-выражением.
func (s SheduleUnit) String() string {
	return fmt.Sprintf("%s: %s", s.Name, s.Crontab)
}

// CronVO содержит проверенное пятичастное cron-выражение без секунд.
type CronVO string

// ErrInvalidCron означает, что cron-выражение не прошло проверку.
var ErrInvalidCron = errors.New("invalid cron")

// NewCron проверяет стандартное cron-выражение из пяти полей.
func NewCron(cronExpr string) (CronVO, error) {
	_, err := cron.ParseStandard(cronExpr) // 5 полей (без секунд)
	if err != nil {
		return "", ErrInvalidCron
	}

	return CronVO(cronExpr), nil
}

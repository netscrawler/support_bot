package models

import "time"

// RunKind указывает способ запуска отчёта.
type RunKind string

// Способы запуска различают расписание, ручной запуск и проверку.
const (
	// RunKindCron — запуск по расписанию.
	RunKindCron RunKind = "cron"
	// RunKindManual — ручной запуск.
	RunKindManual RunKind = "manual"
	// RunKindLK — запуск из личного кабинета.
	RunKindLK RunKind = "lk"
	// RunKindTest — пробный запуск.
	RunKindTest RunKind = "test"
)

// RunStatus описывает результат запуска отчёта.
type RunStatus string

// Статусы фиксируют итог попытки сформировать и отправить отчёт.
const (
	// RunStatusSuccess — успешный запуск.
	RunStatusSuccess RunStatus = "success"
	// RunStatusSkipped — запуск без отправки отчёта.
	RunStatusSkipped RunStatus = "skipped"
	// RunStatusFailed — запуск с ошибкой.
	RunStatusFailed RunStatus = "failed"
	// RunStatusPartial — запуск с частичным успехом.
	RunStatusPartial RunStatus = "partial"
)

// RunReasonDuplicate означает пропуск отправки из-за неизменившихся данных.
const (
	// RunReasonDuplicate обозначает повтор данных прошлого успешного запуска.
	RunReasonDuplicate = "duplicate"
)

// Run содержит запись о запуске отчёта. Пустые Reason, Error и DataHash хранятся в БД как NULL.
type Run struct {
	// ReportName — системное имя отчёта.
	ReportName string
	// Kind — способ запуска.
	Kind RunKind
	// Status — итог запуска.
	Status RunStatus
	// Reason — причина пропуска или другой особый результат.
	Reason string
	// Error — текст ошибки запуска.
	Error string
	// DataHash — хэш данных отчёта для обнаружения повторов.
	DataHash string
	// ChatID — идентификатор чата назначения, если применимо.
	ChatID *int64
	// StartedAt — время начала запуска.
	StartedAt time.Time
	// FinishedAt — время завершения запуска.
	FinishedAt time.Time
}

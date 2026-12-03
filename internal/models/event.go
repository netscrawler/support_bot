package models

// eventType определяет действие обработчика события.
type eventType int

// Типы событий определяют генерацию и удаление отчёта.
const (
	// EventTypeGenReport запускает генерацию отчёта.
	EventTypeGenReport eventType = iota
	// EventTypeDeleteSentReport удаляет ранее отправленный отчёт.
	EventTypeDeleteSentReport
	// EventTypeGenReportForTG генерирует отчёт для Telegram.
	EventTypeGenReportForTG
)

// Event передаёт обработчику имя отчёта и требуемое действие.
type Event struct {
	// Name — системное имя отчёта.
	Name string
	// Type — действие обработчика событий.
	Type eventType
}

// NewEvent создаёт событие; неизвестный тип трактуется как генерация отчёта.
func NewEvent(name string, t int) Event {
	var et eventType

	switch t {
	case int(EventTypeDeleteSentReport):
		et = EventTypeDeleteSentReport
	case int(EventTypeGenReport):
		et = EventTypeGenReport
	default:
		et = EventTypeGenReport
	}

	return Event{
		Name: name,
		Type: et,
	}
}

// SpecialEventForLK содержит параметры запуска отчёта из личного кабинета.
type SpecialEventForLK struct {
	// Event — имя отчёта и действие обработчика.
	Event
	// Recipient — адресат результата запуска.
	Recipient

	// Test — пробный запуск админа.
	Test bool

	// Period — период выгрузки; пусто — период по умолчанию отчёта.
	Period PeriodName
}

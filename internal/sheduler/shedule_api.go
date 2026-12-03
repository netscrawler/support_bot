// Package sheduler планирует запуск отчётов по расписанию.
package sheduler

// SheduleAPIEvent обозначает команду управления планировщиком.
type SheduleAPIEvent string

// Команды управления запускают или останавливают cron-задачи.
const (
	// eventStart запускает планировщик.
	eventStart SheduleAPIEvent = "start"
	// eventStop останавливает планировщик.
	eventStop SheduleAPIEvent = "stop"
)

// SheduleAPI передаёт команды управления планировщиком через канал.
type SheduleAPI struct {
	// c — канал команд планировщика.
	c chan SheduleAPIEvent
}

// NewSheduleAPI создаёт API управления планировщиком с указанным каналом.
func NewSheduleAPI(c chan SheduleAPIEvent) *SheduleAPI {
	return &SheduleAPI{c: c}
}

// Start посылает команду запуска; закрытый канал игнорируется.
func (sha *SheduleAPI) Start() {
	defer func() { recover() }() //nolint:errcheck // отправка в закрытый канал даёт панику, она ожидаема

	sha.c <- eventStart
}

// Stop посылает команду остановки; закрытый канал игнорируется.
func (sha *SheduleAPI) Stop() {
	defer func() { recover() }() //nolint:errcheck // отправка в закрытый канал даёт панику, она ожидаема

	sha.c <- eventStop
}

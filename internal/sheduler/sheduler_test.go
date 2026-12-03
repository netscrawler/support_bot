package sheduler

import (
	"context"
	"log/slog"
	"runtime"
	"testing"
	"time"

	"support_bot/internal/metrics"
	"support_bot/internal/models"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
)

// TestStopResetsRunningGauge проверяет сброс метрики после остановки.
func TestStopResetsRunningGauge(t *testing.T) {
	metrics.SchedulerRunning.Set(1)

	NewSheduler(nil, slog.Default(), nil, nil).Stop()

	assert.InDelta(t, 0, testutil.ToFloat64(metrics.SchedulerRunning), 0)
}

// emptyScheduleLoader возвращает пустой список активных расписаний для теста.
type emptyScheduleLoader struct{}

// LoadActive возвращает пустой список расписаний без ошибки.
func (emptyScheduleLoader) LoadActive(
	context.Context,
) ([]models.SheduleUnit, error) {
	return nil, nil
}

// TestRepeatedStartDoesNotLeakMonitors проверяет, что повторный запуск не множит обработчики команд.
func TestRepeatedStartDoesNotLeakMonitors(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	s := NewSheduler(
		emptyScheduleLoader{},
		slog.New(slog.DiscardHandler),
		nil,
		make(chan SheduleAPIEvent),
	)
	defer s.Stop()

	before := runtime.NumGoroutine()

	for range 20 {
		if err := s.Start(ctx); err != nil {
			t.Fatal(err)
		}
	}

	time.Sleep(20 * time.Millisecond)

	if leaked := runtime.NumGoroutine() - before; leaked > 5 {
		t.Fatalf("repeated Start left %d extra goroutines", leaked)
	}
}

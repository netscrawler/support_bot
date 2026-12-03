package sheduler

import (
	"context"
	"log/slog"
	"sync"

	"support_bot/internal/metrics"
	models2 "support_bot/internal/models"

	"github.com/robfig/cron/v3"
)

// SheduleLoader загружает включённые расписания отчётов.
type SheduleLoader interface {
	// LoadActive возвращает активные расписания для запуска.
	LoadActive(ctx context.Context) ([]models2.SheduleUnit, error)
}

// Sheduler запускает отчёты по cron-расписанию и принимает команды управления.
type Sheduler struct {
	// cron управляет заданиями по расписанию.
	cron *cron.Cron
	// log записывает события планировщика.
	log *slog.Logger
	// loader загружает активные расписания.
	loader SheduleLoader

	// EventChan передаёт события запуска отчётов обработчику.
	EventChan chan models2.Event

	// api принимает команды запуска и остановки.
	api chan SheduleAPIEvent
	// monitorOnce гарантирует один фоновый обработчик команд.
	monitorOnce sync.Once
}

// NewSheduler создаёт планировщик с хранилищем расписаний и каналами событий.
func NewSheduler(
	shLoader SheduleLoader,
	log *slog.Logger,
	events chan models2.Event,
	apiChan chan SheduleAPIEvent,
) *Sheduler {
	l := log.With(slog.Any("module", "sheduler"))

	return &Sheduler{
		cron:      cron.New(),
		log:       l,
		loader:    shLoader,
		EventChan: events,
		api:       apiChan,
	}
}

// Start перезагружает активные cron-задачи и запускает обработчик команд.
func (s *Sheduler) Start(ctx context.Context) error {
	s.cron.Stop()

	s.cron = cron.New()
	s.log.InfoContext(ctx, "Starting")

	units, err := s.loader.LoadActive(ctx)
	if err != nil {
		s.log.ErrorContext(
			ctx,
			"Error while loading shedule",
			slog.Any("error", err),
		)

		return err
	}

	// Неверное выражение одного расписания не останавливает остальные задания.
	for _, u := range units {
		entry, err := s.cron.AddFunc(u.Crontab, func() {
			go func() {
				s.log.Debug("cron job executed", slog.Any("job_name", u.Name))

				s.EventChan <- models2.NewEvent(u.Name, u.EventType)
			}()
		})
		if err != nil {
			s.log.ErrorContext(
				ctx,
				"Error start job",
				slog.Any("job", u),
				slog.Any("error", err),
			)

			continue
		}

		s.log.InfoContext(
			ctx,
			"Started job",
			slog.Any("job", u),
			slog.Any("entry", entry),
		)
	}

	s.log.InfoContext(ctx, "Scheduler started")

	s.cron.Start()
	metrics.SchedulerRunning.Set(1)
	s.monitorOnce.Do(func() { s.startMonitor(ctx) })

	return nil
}

// Stop останавливает cron-задачи и сбрасывает метрику состояния.
func (s *Sheduler) Stop() {
	s.log.Info("stoping sheduler")
	s.cron.Stop()
	metrics.SchedulerRunning.Set(0)
}

// startMonitor обрабатывает команды управления до отмены контекста.
func (s *Sheduler) startMonitor(ctx context.Context) {
	s.log.DebugContext(ctx, "starting event monitor")

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-s.api:
				switch ev {
				case eventStart:
					s.log.DebugContext(ctx, "received start event")
					s.Stop()

					if err := s.Start(ctx); err != nil {
						s.log.ErrorContext(
							ctx,
							"start on event failed",
							slog.Any("error", err),
						)
					}

				case eventStop:
					s.log.DebugContext(ctx, "received stop event")
					s.Stop()

				default:
					s.log.DebugContext(
						ctx,
						"received unknown event",
						slog.Any("event", ev),
					)
				}
			}
		}
	}()
}

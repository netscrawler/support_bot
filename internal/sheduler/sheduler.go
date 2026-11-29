package sheduler

import (
	"context"
	"log/slog"
	"sync"

	"support_bot/internal/metrics"
	models2 "support_bot/internal/models"

	"github.com/robfig/cron/v3"
)

type SheduleLoader interface {
	LoadActive(ctx context.Context) ([]models2.SheduleUnit, error)
}

type Sheduler struct {
	cron   *cron.Cron
	log    *slog.Logger
	loader SheduleLoader

	EventChan chan models2.Event

	api         chan SheduleAPIEvent
	monitorOnce sync.Once
}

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

func (s *Sheduler) Stop() {
	s.log.Info("stoping sheduler")
	s.cron.Stop()
	metrics.SchedulerRunning.Set(0)
}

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

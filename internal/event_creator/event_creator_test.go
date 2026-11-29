package eventcreator

import (
	"context"
	"log/slog"
	"testing"

	"support_bot/internal/models"
)

type cronEventsFake struct{ calls int }

func (*cronEventsFake) LoadEvents(
	context.Context,
) ([]models.ReportCronEvent, error) {
	return nil, nil
}

func (f *cronEventsFake) LoadEventsByCronName(
	context.Context,
	string,
) ([]models.ReportCronEvent, error) {
	f.calls++

	return []models.ReportCronEvent{{CronName: "morning", Name: "sales"}}, nil
}

func TestGetByCronNameCachesReportName(t *testing.T) {
	provider := &cronEventsFake{}
	creator := New(nil, nil, slog.Default(), provider)

	for range 2 {
		events, err := creator.getByCronName(t.Context(), "morning")
		if err != nil {
			t.Fatal(err)
		}

		if len(events) != 1 || events[0].Name != "sales" {
			t.Fatalf("got events %+v, want report sales", events)
		}
	}

	if provider.calls != 1 {
		t.Fatalf(
			"provider called %d times, want one cache miss",
			provider.calls,
		)
	}
}

package pipeline

import (
	"context"

	"support_bot/internal/models"
)

// Runner выполняет один этап пайплайна над набором данных отчёта.
type Runner interface {
	// Run возвращает набор данных после выполнения этапа.
	Run(
		ctx context.Context,
		step Step,
		data models.Dataset,
	) (models.Dataset, error)
}

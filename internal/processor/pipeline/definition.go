// Package pipeline запускает этапы обработки данных отчёта.
package pipeline

import "support_bot/internal/models"

type (
	// Pipeline — настройки последовательности обработки, общие с [models.Pipeline].
	Pipeline = models.Pipeline
	// Step — один этап обработки, общий с [models.Step].
	Step = models.Step
)

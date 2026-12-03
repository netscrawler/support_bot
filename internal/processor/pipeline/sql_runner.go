package pipeline

import (
	"context"

	"support_bot/internal/models"
	"support_bot/internal/processor/duck"
)

// SQLRunner выполняет SQL-этап пайплайна в DuckDB.
type SQLRunner struct{}

// Run загружает данные в DuckDB и добавляет результат запроса в отдельный лист.
func (s *SQLRunner) Run(
	ctx context.Context,
	step Step,
	data models.Dataset,
) (models.Dataset, error) {
	db, err := duck.New()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	err = db.LoadDataFromMapSlice(ctx, data)
	if err != nil {
		return nil, err
	}

	out, err := db.ExecuteQuery(ctx, step.Script)
	if err != nil {
		return nil, err
	}

	var outKey string

	// Если лист с именем этапа существует, сохраняем SQL-результат под новым именем.
	_, ok := data[step.ID]
	if ok {
		outKey = step.ID + "_duck"
	} else {
		outKey = step.ID
	}

	data[outKey] = out

	return data, nil
}

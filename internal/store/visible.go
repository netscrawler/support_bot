package store

import (
	"support_bot/internal/models"
)

// GetVisible — «найти или not found» с проверкой видимости: объект,
// невидимый вызывающему, отвечает models.ErrNotFound, как несуществующий,
// причём до любых зависимых шагов (чтение ETag/revision, сборка
// зависимостей), чтобы не раскрывать его существование.
//
// Порядок: load → visible → next. Ошибка load транслируется как у обычных
// методов пакета (pgx.ErrNoRows → models.ErrNotFound), next вызывается
// только для видимого объекта.
func GetVisible[T any](
	load func() (T, error),
	visible func(T) bool,
	next func(T) (T, error),
) (T, error) {
	obj, err := load()
	if err != nil {
		var zero T

		return zero, translateNoRows(err)
	}

	if !visible(obj) {
		var zero T

		return zero, models.ErrNotFound
	}

	return next(obj)
}

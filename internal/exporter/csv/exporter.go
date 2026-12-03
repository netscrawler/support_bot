package csv

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"

	"support_bot/internal/models"
	"support_bot/internal/pkg"
)

// Exporter создаёт отдельный CSV-файл для каждого листа данных.
type Exporter struct {
	// buf — именованные листы данных.
	buf map[string][]map[string]any
	// order — порядок столбцов каждого листа.
	order map[string][]string
	// name — основа имён выходных файлов.
	name string
}

// New создаёт экспортёр CSV для данных с заданным порядком столбцов.
func New(
	data map[string][]map[string]any,
	name string,
	order map[string][]string,
) *Exporter {
	return &Exporter{
		buf:   data,
		order: order,
		name:  name,
	}
}

// Export формирует CSV-файл для каждого листа данных.
func (e *Exporter) Export() ([]models.Data, error) {
	var fd []models.Data

	var err error

	for k, v := range e.buf {
		var ordering []string

		if o, ok := e.order[k]; ok {
			ordering = o
		}

		cBuf := pkg.ConvertSortedRows(v, ordering)

		buf, wErr := writeCsv(cBuf)
		if wErr != nil {
			err = errors.Join(err, wErr)

			continue
		}

		dt, eErr := models.NewFileData(buf, e.name+"_"+k+".csv")
		if eErr != nil {
			err = errors.Join(err, eErr)

			continue
		}

		fd = append(fd, dt)
	}

	return fd, nil
}

// writeCsv кодирует матрицу строк в CSV; пустая матрица даёт nil-буфер.
func writeCsv(data [][]any) (*bytes.Buffer, error) {
	if len(data) == 0 {
		return nil, nil //nolint:nilnil // nil buffer means no data
	}

	var buf bytes.Buffer

	r := csv.NewWriter(&buf)

	if dt, ok := any(data).([][]string); ok {
		if err := r.WriteAll(dt); err != nil {
			return nil, fmt.Errorf("write csv: %w", err)
		}

		return &buf, nil
	}

	var rd [][]string

	for _, row := range data {
		outRow := make([]string, len(row))

		for i, v := range row {
			outRow[i] = fmt.Sprint(v)
		}

		rd = append(rd, outRow)
	}

	if err := r.WriteAll(rd); err != nil {
		return nil, fmt.Errorf("write csv: %w", err)
	}

	return &buf, nil
}

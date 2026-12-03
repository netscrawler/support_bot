// Package common содержит общие операции для HTTP-обработчиков.
package common

import "github.com/google/uuid"

// PathValue обозначает имя параметра пути HTTP-запроса.
type PathValue = string

// Имена параметров пути определяют значения, ожидаемые обработчиками отчётов.
const (
	// ReportIDPV — имя параметра пути с идентификатором отчёта.
	ReportIDPV PathValue = "report_id"
)

// ValidateReportIDPV проверяет, что параметр пути содержит корректный UUID отчёта.
func ValidateReportIDPV(pv string) error {
	_, err := uuid.Parse(pv)
	if err != nil {
		return err
	}

	return nil
}

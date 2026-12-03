package models

// reportFormat обозначает формат экспортированного отчёта.
type reportFormat = string

// Форматы определяют доступные представления готового отчёта.
const (
	// ReportFormatText обозначает обычный текст.
	ReportFormatText reportFormat = "text"
	// ReportFormatHTML обозначает HTML-документ.
	ReportFormatHTML reportFormat = "html"
	// ReportFormatPng обозначает изображение PNG.
	ReportFormatPng reportFormat = "png"
	// ReportFormatPdf обозначает документ PDF.
	ReportFormatPdf reportFormat = "pdf"
	// ReportFormatCsv обозначает таблицу CSV.
	ReportFormatCsv reportFormat = "csv"
	// ReportFormatXlsx обозначает книгу XLSX.
	ReportFormatXlsx reportFormat = "xlsx"
)

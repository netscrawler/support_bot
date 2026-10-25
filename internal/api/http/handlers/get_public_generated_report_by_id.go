package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"support_bot/internal/api/http/common"
	"support_bot/internal/models"
	"support_bot/internal/pkg/httplib"
)

// GetGeneratedReportByID обслуживает /api/v1/public/report/{report_id}.
func (h *Handler) GetGeneratedReportByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	reportID := r.PathValue(common.ReportIDPV)

	err := common.ValidateReportIDPV(reportID)
	if err != nil {
		httplib.NewHTTPError(
			http.StatusBadRequest,
			"invalid_path_param",
			"invalid report id",
		).WriteCtx(w, r)

		return
	}

	report, err := h.rp.GenerateReport(r.Context(), reportID)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			httplib.ErrNotFound.WriteCtx(w, r)

			return
		}

		if errors.Is(err, models.ErrLinkExpired) {
			httplib.ErrGone.WriteCtx(w, r)

			return
		}

		h.log.ErrorContext(
			r.Context(),
			"generate report failed",
			slog.Any("error", err),
		)
		httplib.ErrInternal.WriteCtx(w, r)

		return
	}

	httplib.File(w, report.FileName, report.Data)
}

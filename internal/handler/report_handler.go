package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"practice/internal/dto"
)

func (h *Handler) CreateReport(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	request, err := decodeJSONBody[dto.ReportRequest](w, r)
	if err != nil {
		writeDecodeError(w, err)
		return
	}

	report, err := h.reportSvc.CreateReport(r.Context(), user.ID, request.ToModel())
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusAccepted, dto.NewReportResponse(report))
}

func (h *Handler) GetReport(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	report, err := h.reportSvc.GetReport(r.Context(), user.ID, chi.URLParam(r, "id"))
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, dto.NewReportResponse(report))
}

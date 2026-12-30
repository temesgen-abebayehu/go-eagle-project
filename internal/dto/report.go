package dto

import (
	"time"

	"practice/internal/model"
)

type ReportRequest struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
}

type ReportResponse struct {
	ID               string                     `json:"id"`
	Status           model.ReportStatus         `json:"status"`
	Summary          *FinancialSummaryResponse  `json:"summary,omitempty"`
	CategorySpending []CategorySpendingResponse `json:"category_spending,omitempty"`
	Error            string                     `json:"error,omitempty"`
	CreatedAt        time.Time                  `json:"created_at"`
	UpdatedAt        time.Time                  `json:"updated_at"`
}

func (r ReportRequest) ToModel() model.ReportRequest {
	return model.ReportRequest{
		From: r.From,
		To:   r.To,
	}
}

func NewReportResponse(report model.Report) ReportResponse {
	response := ReportResponse{
		ID:        report.ID,
		Status:    report.Status,
		Error:     report.Error,
		CreatedAt: report.CreatedAt,
		UpdatedAt: report.UpdatedAt,
	}

	if report.Result != nil {
		response.Summary = &FinancialSummaryResponse{
			TotalIncome:   report.Result.Summary.TotalIncome,
			TotalExpenses: report.Result.Summary.TotalExpenses,
			Balance:       report.Result.Summary.Balance,
		}
		response.CategorySpending = NewCategorySpendingResponses(report.Result.CategorySpending)
	}

	return response
}

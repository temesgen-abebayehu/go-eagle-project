package model

import (
	"time"
)

type ReportStatus string

const (
	ReportStatusPending   ReportStatus = "pending"
	ReportStatusRunning   ReportStatus = "running"
	ReportStatusCompleted ReportStatus = "completed"
	ReportStatusFailed    ReportStatus = "failed"
	ReportStatusCancelled ReportStatus = "cancelled"
)

type ReportRequest struct {
	From time.Time
	To   time.Time
}

type ReportResult struct {
	Summary          FinancialSummary
	CategorySpending []CategorySpending
}

type Report struct {
	ID        string
	UserID    string
	Request   ReportRequest
	Status    ReportStatus
	Result    *ReportResult
	Error     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

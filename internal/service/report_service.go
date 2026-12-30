package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"practice/internal/model"
	"practice/platform/workerpool"
)

const defaultReportTimeout = 30 * time.Second

type ReportService struct {
	repository    model.IReportRepository
	analytics     model.IAnalyticsService
	pool          workerpool.Pool
	reportTimeout time.Duration
	logger        *log.Logger
}

func NewReportService(repository model.IReportRepository, analytics model.IAnalyticsService, pool workerpool.Pool, reportTimeout time.Duration, logger *log.Logger) model.IReportService {
	if reportTimeout <= 0 {
		reportTimeout = defaultReportTimeout
	}
	if logger == nil {
		logger = log.Default()
	}

	return &ReportService{
		repository:    repository,
		analytics:     analytics,
		pool:          pool,
		reportTimeout: reportTimeout,
		logger:        logger,
	}
}

func (s *ReportService) CreateReport(ctx context.Context, userID string, request model.ReportRequest) (model.Report, error) {
	if userID == "" {
		return model.Report{}, invalidReportInput("user ID is required")
	}
	if !request.From.IsZero() && !request.To.IsZero() && request.To.Before(request.From) {
		return model.Report{}, invalidReportInput("to date cannot be before from date")
	}

	report, err := s.repository.CreateReport(ctx, model.Report{
		UserID: userID,
		Request: model.ReportRequest{
			From: request.From,
			To:   request.To,
		},
		Status: model.ReportStatusPending,
	})
	if err != nil {
		return model.Report{}, err
	}

	if err := s.pool.Submit(func(workerCtx context.Context) error {
		return s.generateReport(workerCtx, report)
	}); err != nil {
		s.logger.Printf("report %s failed to queue: %v", report.ID, err)
		failureCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if updateErr := s.repository.MarkReportFailed(failureCtx, report.ID, err.Error()); updateErr != nil {
			return model.Report{}, fmt.Errorf("submit report: %w; record failure: %v", err, updateErr)
		}
		return model.Report{}, err
	}

	s.logger.Printf("report %s queued", report.ID)
	return report, nil
}

func (s *ReportService) GetReport(ctx context.Context, userID, reportID string) (model.Report, error) {
	if userID == "" {
		return model.Report{}, invalidReportInput("user ID is required")
	}
	if reportID == "" {
		return model.Report{}, invalidReportInput("report ID is required")
	}

	return s.repository.GetReport(ctx, userID, reportID)
}

func (s *ReportService) generateReport(workerCtx context.Context, report model.Report) error {
	claimed, err := s.repository.MarkReportRunning(workerCtx, report.ID)
	if err != nil {
		return s.recordReportFailure(report.ID, err)
	}
	if !claimed {
		s.logger.Printf("report %s was already claimed", report.ID)
		return nil
	}
	s.logger.Printf("report %s started", report.ID)

	ctx, cancel := context.WithTimeout(workerCtx, s.reportTimeout)
	defer cancel()

	type analyticsResult struct {
		kind             string
		summary          model.FinancialSummary
		categorySpending []model.CategorySpending
		err              error
	}

	results := make(chan analyticsResult, 2)
	go func() {
		summary, err := s.analytics.GetFinancialSummary(ctx, report.UserID, report.Request.From, report.Request.To)
		results <- analyticsResult{
			kind:    "summary",
			summary: summary,
			err:     err,
		}
	}()
	go func() {
		spending, err := s.analytics.GetCategorySpending(ctx, report.UserID, report.Request.From, report.Request.To)
		results <- analyticsResult{
			kind:             "category_spending",
			categorySpending: spending,
			err:              err,
		}
	}()

	var result model.ReportResult
	var processingErr error
	for range 2 {
		analyticsResult := <-results
		if analyticsResult.err != nil && processingErr == nil {
			processingErr = analyticsResult.err
		}
		if analyticsResult.kind == "summary" {
			result.Summary = analyticsResult.summary
		}
		if analyticsResult.kind == "category_spending" {
			result.CategorySpending = analyticsResult.categorySpending
		}
	}

	if processingErr != nil {
		return s.recordReportFailure(report.ID, processingErr)
	}
	if err := s.repository.MarkReportCompleted(ctx, report.ID, result); err != nil {
		return s.recordReportFailure(report.ID, err)
	}
	s.logger.Printf("report %s completed", report.ID)
	return nil
}

func (s *ReportService) recordReportFailure(reportID string, err error) error {
	updateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		s.logger.Printf("report %s cancelled: %v", reportID, err)
		return s.repository.MarkReportCancelled(updateCtx, reportID, err.Error())
	}
	s.logger.Printf("report %s failed: %v", reportID, err)
	return s.repository.MarkReportFailed(updateCtx, reportID, err.Error())
}

func invalidReportInput(message string) error {
	return fmt.Errorf("%w: %s", model.ErrInvalidInput, message)
}

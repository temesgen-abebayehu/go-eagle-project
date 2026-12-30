package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	dbmodel "practice/internal/constant/model/db"
	"practice/internal/model"
)

type ReportRepository struct {
	queries *dbmodel.Queries
}

func NewReportRepository(queries *dbmodel.Queries) model.IReportRepository {
	return &ReportRepository{queries: queries}
}

func (r *ReportRepository) CreateReport(ctx context.Context, report model.Report) (model.Report, error) {
	userID, err := parseUUID(report.UserID)
	if err != nil {
		return model.Report{}, err
	}

	created, err := r.queries.CreateReport(ctx, dbmodel.CreateReportParams{
		UserID:   userID,
		FromDate: reportDate(report.Request.From),
		ToDate:   reportDate(report.Request.To),
		Status:   string(report.Status),
	})
	if err != nil {
		return model.Report{}, err
	}
	return convertDatabaseReportToModel(created)
}

func (r *ReportRepository) GetReport(ctx context.Context, userID, reportID string) (model.Report, error) {
	parsedUserID, err := parseUUID(userID)
	if err != nil {
		return model.Report{}, err
	}
	parsedReportID, err := parseUUID(reportID)
	if err != nil {
		return model.Report{}, err
	}

	row, err := r.queries.GetReport(ctx, dbmodel.GetReportParams{
		ID:     parsedReportID,
		UserID: parsedUserID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Report{}, model.ErrReportNotFound
	}
	if err != nil {
		return model.Report{}, err
	}
	return convertDatabaseReportToModel(row)
}

func (r *ReportRepository) MarkReportRunning(ctx context.Context, reportID string) (bool, error) {
	parsedReportID, err := parseUUID(reportID)
	if err != nil {
		return false, err
	}
	rowsAffected, err := r.queries.MarkReportRunning(ctx, parsedReportID)
	return rowsAffected == 1, err
}

func (r *ReportRepository) MarkReportCompleted(ctx context.Context, reportID string, result model.ReportResult) error {
	parsedReportID, err := parseUUID(reportID)
	if err != nil {
		return err
	}
	encodedResult, err := json.Marshal(result)
	if err != nil {
		return err
	}
	return r.queries.MarkReportCompleted(ctx, dbmodel.MarkReportCompletedParams{
		ID:     parsedReportID,
		Result: encodedResult,
	})
}

func (r *ReportRepository) MarkReportFailed(ctx context.Context, reportID, message string) error {
	parsedReportID, err := parseUUID(reportID)
	if err != nil {
		return err
	}
	return r.queries.MarkReportFailed(ctx, dbmodel.MarkReportFailedParams{
		ID:           parsedReportID,
		ErrorMessage: message,
	})
}

func (r *ReportRepository) MarkReportCancelled(ctx context.Context, reportID, message string) error {
	parsedReportID, err := parseUUID(reportID)
	if err != nil {
		return err
	}
	return r.queries.MarkReportCancelled(ctx, dbmodel.MarkReportCancelledParams{
		ID:           parsedReportID,
		ErrorMessage: message,
	})
}

func convertDatabaseReportToModel(row dbmodel.Report) (model.Report, error) {
	report := model.Report{
		ID:     row.ID.String(),
		UserID: row.UserID.String(),
		Request: model.ReportRequest{
			From: row.FromDate.Time,
			To:   row.ToDate.Time,
		},
		Status:    model.ReportStatus(row.Status),
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
		Error:     row.ErrorMessage,
	}

	if len(row.Result) > 0 && string(row.Result) != "{}" {
		var result model.ReportResult
		if err := json.Unmarshal(row.Result, &result); err != nil {
			return model.Report{}, err
		}
		report.Result = &result
	}

	return report, nil
}

func reportDate(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value, Valid: !value.IsZero()}
}

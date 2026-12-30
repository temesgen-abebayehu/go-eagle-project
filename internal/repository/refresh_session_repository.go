package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	dbmodel "practice/internal/constant/model/db"
	"practice/internal/model"
)

type RefreshSessionRepository struct {
	pool    *pgxpool.Pool
	queries *dbmodel.Queries
}

func NewRefreshSessionRepository(pool *pgxpool.Pool, queries *dbmodel.Queries) model.IRefreshTokenStore {
	return &RefreshSessionRepository{
		pool:    pool,
		queries: queries,
	}
}

func (r *RefreshSessionRepository) CreateRefreshSession(ctx context.Context, session model.RefreshSession) error {
	userID, err := parseUUID(session.UserID)
	if err != nil {
		return err
	}
	return r.queries.CreateRefreshSession(ctx, dbmodel.CreateRefreshSessionParams{
		ID:        session.ID,
		SessionID: session.SessionID,
		UserID:    userID,
		TokenHash: session.TokenHash,
		ExpiresAt: pgtype.Timestamptz{Time: session.ExpiresAt, Valid: true},
	})
}

func (r *RefreshSessionRepository) GetActiveRefreshSessionByHash(ctx context.Context, tokenHash string) (model.RefreshSession, error) {
	session, err := r.queries.GetActiveRefreshSessionByHash(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.RefreshSession{}, model.ErrUnauthorized
	}
	if err != nil {
		return model.RefreshSession{}, err
	}
	return model.RefreshSession{
		ID:        session.ID,
		SessionID: session.SessionID,
		UserID:    session.UserID,
		TokenHash: session.TokenHash,
		ExpiresAt: session.ExpiresAt.Time,
	}, nil
}

func (r *RefreshSessionRepository) RotateRefreshSession(ctx context.Context, oldHash string, replacement model.RefreshSession) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	queries := r.queries.WithTx(tx)
	oldID, err := queries.GetActiveRefreshSessionForUpdate(ctx, oldHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ErrUnauthorized
	}
	if err != nil {
		return err
	}

	userID, err := parseUUID(replacement.UserID)
	if err != nil {
		return err
	}
	if err := queries.CreateRefreshSession(ctx, dbmodel.CreateRefreshSessionParams{
		ID:        replacement.ID,
		SessionID: replacement.SessionID,
		UserID:    userID,
		TokenHash: replacement.TokenHash,
		ExpiresAt: pgtype.Timestamptz{Time: replacement.ExpiresAt, Valid: true},
	}); err != nil {
		return err
	}
	if err := queries.RevokeRefreshSession(ctx, dbmodel.RevokeRefreshSessionParams{
		ReplacedBy: pgtype.Text{String: replacement.ID, Valid: true},
		ID:         oldID,
	}); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *RefreshSessionRepository) RevokeRefreshSessionBySessionID(ctx context.Context, sessionID string) error {
	return r.queries.RevokeRefreshSessionBySessionID(ctx, sessionID)
}

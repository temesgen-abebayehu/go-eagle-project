package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	dbmodel "practice/internal/constant/model/db"
	"practice/internal/model"
)

type UserRepository struct {
	queries *dbmodel.Queries
}

func NewUserRepository(queries *dbmodel.Queries) model.IUserRepository {
	return &UserRepository{queries: queries}
}

func (r *UserRepository) CreateUser(ctx context.Context, user model.User) (model.User, error) {
	created, err := r.queries.CreateUser(ctx, dbmodel.CreateUserParams{
		Name:         user.Name,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         user.Role,
		Age:          int32(user.Age),
	})
	if err != nil {
		return model.User{}, translatePostgresError(err)
	}
	return convertDatabaseUser(created.ID, created.Name, created.Email, created.PasswordHash, created.Role, created.Age), nil
}

func (r *UserRepository) ListUsersPage(ctx context.Context, query model.UserListQuery) (model.UserPage, error) {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 {
		query.PageSize = 20
	}
	if query.PageSize > 100 {
		query.PageSize = 100
	}
	if query.Sort == "" {
		query.Sort = "id"
	}
	if query.Order == "" {
		query.Order = "asc"
	}

	email := pgtype.Text{String: query.Email, Valid: query.Email != ""}
	total, err := r.queries.CountUsers(ctx, email)
	if err != nil {
		return model.UserPage{}, err
	}
	rows, err := r.queries.ListUsersPage(ctx, dbmodel.ListUsersPageParams{
		Email:      email,
		Sort:       query.Sort,
		SortOrder:  query.Order,
		OffsetRows: int32((query.Page - 1) * query.PageSize),
		PageSize:   int32(query.PageSize),
	})
	if err != nil {
		return model.UserPage{}, err
	}

	users := make([]model.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, convertDatabaseUser(row.ID, row.Name, row.Email, row.PasswordHash, row.Role, row.Age))
	}
	totalPages := (int(total) + query.PageSize - 1) / query.PageSize
	if totalPages == 0 {
		totalPages = 1
	}

	return model.UserPage{
		Users:      users,
		Page:       query.Page,
		PageSize:   query.PageSize,
		Total:      int(total),
		TotalPages: totalPages,
	}, nil
}

func (r *UserRepository) GetUser(ctx context.Context, id string) (model.User, error) {
	userID, err := parseUUID(id)
	if err != nil {
		return model.User{}, err
	}
	row, err := r.queries.GetUser(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	return convertDatabaseUser(row.ID, row.Name, row.Email, row.PasswordHash, row.Role, row.Age), nil
}

func (r *UserRepository) FindUserByEmail(ctx context.Context, email string) (model.User, error) {
	row, err := r.queries.FindUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	return convertDatabaseUser(row.ID, row.Name, row.Email, row.PasswordHash, row.Role, row.Age), nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, id string, user model.User) (model.User, error) {
	userID, err := parseUUID(id)
	if err != nil {
		return model.User{}, err
	}
	updated, err := r.queries.UpdateUser(ctx, dbmodel.UpdateUserParams{
		Name:   user.Name,
		Email:  user.Email,
		Age:    int32(user.Age),
		UserID: userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	if err != nil {
		return model.User{}, translatePostgresError(err)
	}
	return convertDatabaseUser(updated.ID, updated.Name, updated.Email, updated.PasswordHash, updated.Role, updated.Age), nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, id string) error {
	userID, err := parseUUID(id)
	if err != nil {
		return err
	}
	result, err := r.queries.DeleteUser(ctx, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return model.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) UpdateUserRole(ctx context.Context, id, role string) (model.User, error) {
	userID, err := parseUUID(id)
	if err != nil {
		return model.User{}, err
	}
	updated, err := r.queries.UpdateUserRole(ctx, dbmodel.UpdateUserRoleParams{
		Role:   role,
		UserID: userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.ErrUserNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	return convertDatabaseUser(updated.ID, updated.Name, updated.Email, updated.PasswordHash, updated.Role, updated.Age), nil
}

func convertDatabaseUser(id, name, email, passwordHash, role string, age int32) model.User {
	return model.User{
		ID:           id,
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
		Age:          int(age),
	}
}

func translatePostgresError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%w", model.ErrEmailTaken)
	}
	return err
}

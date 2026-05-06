package persistent

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pkg/errors"
	"vantruong.com/hoc-golang/internal/entity"
	"vantruong.com/hoc-golang/pkg/postgres"
)

type UserRepo struct {
	*postgres.Postgres
}

func NewUserRepo(postgres *postgres.Postgres) *UserRepo {
	return &UserRepo{postgres}
}

func (repo *UserRepo) Save(c context.Context, user *entity.User) error {
	sql, args, err := repo.Builder.
		Insert("users").
		Columns("id, username, email, password_hash, created_at, updated_at").
		Values(user.ID, user.Username, user.Email, user.PasswordHash, user.CreatedAt, user.UpdatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("UserRepo - Save - repo.Builder: %w", err)
	}

	_, err = repo.Pool.Exec(c, sql, args...)
	if err != nil {
		var pggErr *pgconn.PgError
		if errors.As(err, &pggErr) && pggErr.Code == "23505" {
			return entity.ErrUserAlreadyExists
		}

		return fmt.Errorf("UserRepo - Save - Error in save: %w", err)
	}

	return nil
}

package repository

import (
	"context"

	"vantruong.com/hoc-golang/internal/entity"
)

type (
	UserRepo interface {
		Save(c context.Context, user *entity.User) error
	}
)

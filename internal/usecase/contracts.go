package usecase

import (
	"context"

	"vantruong.com/hoc-golang/internal/entity"
)

type (
	User interface {
		Register(c context.Context, user *entity.User) error
	}
)

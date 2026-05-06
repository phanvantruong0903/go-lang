package v1

import (
	"github.com/go-playground/validator/v10"
	"vantruong.com/hoc-golang/internal/usecase"
	"vantruong.com/hoc-golang/pkg/logger"
)

type V1 struct {
	u usecase.User
	l logger.Interface
	v *validator.Validate
}

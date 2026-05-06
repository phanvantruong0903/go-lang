package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"vantruong.com/hoc-golang/internal/usecase"
	"vantruong.com/hoc-golang/pkg/jwt"
	"vantruong.com/hoc-golang/pkg/logger"
)

func NewRouter(apiV1Group *gin.RouterGroup, u usecase.User, jwtManager *jwt.Manager, l logger.Interface) {
	router := &V1{u: u, l: l, v: validator.New(validator.WithRequiredStructEnabled())}

	authGroup := apiV1Group.Group("/auth")
	{
		authGroup.POST("/register")
	}
}

package http

import (
	"github.com/gin-gonic/gin"
	"vantruong.com/hoc-golang/config"
	"vantruong.com/hoc-golang/internal/usecase"
	"vantruong.com/hoc-golang/pkg/jwt"
)

func NewRouter(app *gin.Engine, cfg *config.Config, uc usecase.User, jwtManager *jwt.Manager) {
	apiV1Group := app.Group("/api/v1"){
		
	}
}

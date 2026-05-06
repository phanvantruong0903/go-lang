package app

import (
	"fmt"
	"net/http"

	"vantruong.com/hoc-golang/config"
	"vantruong.com/hoc-golang/internal/repository/persistent"
	"vantruong.com/hoc-golang/internal/usecase/user"
	"vantruong.com/hoc-golang/pkg/httpserver"
	"vantruong.com/hoc-golang/pkg/jwt"
	"vantruong.com/hoc-golang/pkg/logger"
	"vantruong.com/hoc-golang/pkg/postgres"
)

type useCases struct {
	user *user.UseCase
}

type servers struct {
	httpServer *http.Server
}

func initUseCases(pg *postgres.Postgres, jwtManager *jwt.Manager) useCases {
	userRepo := persistent.NewUserRepo(pg)

	return useCases{
		user: user.New(userRepo, jwtManager),
	}
}

func initServers(cfg *config.Config, uc useCases, jwtManager *jwt.Manager, l logger.Interface) servers {
	httpServer := httpserver.New(l, httpserver.Port(cfg.HTTP.Port), httpserver.Prefork(cfg.HTTP.UsePreforkMode))
}

func Run(cfg *config.Config) {
	l := logger.New(cfg.LOG.Level)

	// Repository
	pg, err := postgres.New(cfg.PG.URL)
	if err != nil {
		l.Fatal(fmt.Errorf("cannot connect to database: %w", err))
	}
	defer pg.Close()

	// JWT
	jwtManager := jwt.New(cfg.JWT.Secret, cfg.JWT.TokenExpiry)

	uc := initUseCases(pg, jwtManager)
}

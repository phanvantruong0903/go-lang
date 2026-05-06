package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"vantruong.com/hoc-golang/internal/entity"
	"vantruong.com/hoc-golang/internal/repository"
	"vantruong.com/hoc-golang/pkg/jwt"
)

type UseCase struct {
	userRepo   repository.UserRepo
	jwtManager *jwt.Manager
}

func New(userRepo repository.UserRepo, jwtManager *jwt.Manager) *UseCase {
	return &UseCase{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

func (uc *UseCase) Register(c context.Context, username string, email string, password string) (entity.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return entity.User{}, fmt.Errorf("User usecase - Register - uc.repo.save: %w", err)
	}

	now := time.Now()
	user := entity.User{
		ID:           uuid.New(),
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err = uc.userRepo.Save(c, &user)
	if err != nil {
		return entity.User{}, fmt.Errorf("User usecase - Register - uc.repo.save: %w", err)
	}

	return user, nil
}

package auth

import (
	"ilmafood/internal/config"
	"ilmafood/internal/dto"
	"ilmafood/internal/repository/user"
)

type IService interface {
	Login(req dto.LoginRequest) (string, dto.UserResponse, error)
}

type service struct {
	repo user.IRepository
	cfg  *config.Config
}

func NewService(repo user.IRepository, cfg *config.Config) IService {
	return &service{
		repo: repo,
		cfg:  cfg,
	}
}

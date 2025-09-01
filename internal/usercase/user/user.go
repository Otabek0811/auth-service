package user

import (
	"GolandProjects/auth-service/config"
	"GolandProjects/auth-service/internal/entity"
	"GolandProjects/auth-service/internal/repo"
	"GolandProjects/auth-service/internal/repo/user"
	"GolandProjects/auth-service/internal/usercase/helper"
	"GolandProjects/auth-service/pkg/logger"
	"GolandProjects/auth-service/pkg/postgres"
	"context"
	"fmt"
)

// UsersService -.
type UsersService struct {
	cfg  *config.Config
	log  *logger.Logger
	repo repo.UsersRepoI
}

// NewUsersService -.
func NewUsersService(pg *postgres.Postgres, cfg *config.Config, log *logger.Logger) *UsersService {
	return &UsersService{
		cfg:  cfg,
		log:  log,
		repo: user.New(pg),
	}
}

// GetList - getting users from the store.
func (uc *UsersService) GetList(ctx context.Context, req entity.GetListFilter) (res entity.GetUsers, err error) {
	res, err = uc.repo.GetList(ctx, req)
	if err != nil {
		return res, fmt.Errorf("UsersService - GetList - s.repo.GetList: %w", err)
	}

	return res, err
}

func (uc *UsersService) GetSingle(ctx context.Context, req entity.UserPK) (res entity.User, err error) {
	if req.ID == "" {
		return res, fmt.Errorf("UsersService - GetSingle - helper.Validation: invalid id")
	}
	res, err = uc.repo.GetSingle(ctx, req)
	if err != nil {
		return res, fmt.Errorf("UsersService - GetSingle - s.repo.GetSingle: %w", err)
	}
	return res, err
}

func (uc *UsersService) Update(ctx context.Context, req entity.UpdateUser) (res entity.UserPK, err error) {
	res, err = uc.repo.Update(ctx, req)
	if err != nil {
		return res, fmt.Errorf("UsersService - Update - s.repo.Update: %w", err)
	}
	return res, err
}

func (uc *UsersService) Delete(ctx context.Context, req entity.UserPK) (err error) {
	if !helper.IsUUIDValid(req.ID) {
		return fmt.Errorf("UsersService - Delete - helper.Validation: invalid id")
	}
	err = uc.repo.Delete(ctx, req)
	if err != nil {
		return fmt.Errorf("UsersService - Delete - s.repo.Delete: %w", err)
	}
	return err
}

func (uc *UsersService) UpdateLogin(ctx context.Context, req entity.UserLogin) (res entity.UserPK, err error) {
	switch {
	case !helper.IsLoginValid(req.Username):
		return res, fmt.Errorf("UsersService - UpdateLogin - helper.Validation: invalid username")
	case !helper.IsPasswordValid(req.Password):
		return res, fmt.Errorf("UsersService - UpdateLogin - helper.Validation: invalid password")
	case !helper.IsUUIDValid(req.ID):
		return res, fmt.Errorf("UsersService - UpdateLogin - helper.Validation: invalid id")
	case !helper.IsEmailValid(req.Email):
		return res, fmt.Errorf("UsersService - UpdateLogin - helper.Validation: invalid email")
	}

	checkLogin, err := uc.repo.CheckLogin(ctx, req)
	if err != nil {
		return res, fmt.Errorf("UsersService - UpdateLogin - s.repo.CheckLogin: %w", err)
	}
	if checkLogin {
		return res, fmt.Errorf("UsersService - UpdateLogin - s.repo.CheckLogin: login already exists")
	}

	req.Password, err = helper.HashPassword(req.Password)
	if err != nil {
		return res, fmt.Errorf("UsersService - UpdateLogin - helper.HashPassword: %w", err)
	}

	res, err = uc.repo.UpdateLogin(ctx, req)
	if err != nil {
		return res, fmt.Errorf("UsersService - UpdateLogin - s.repo.Update: %w", err)
	}

	return res, err
}

func (uc *UsersService) DeActivate(ctx context.Context, req entity.ActivationModel) (res entity.UserPK, err error) {
	req.Status = entity.BLOCKED.String()
	res, err = uc.repo.DeActivate(ctx, req)
	if err != nil {
		return res, fmt.Errorf("UsersService - Login - s.repo.GetByUsername: %w", err)
	}
	return res, nil

}

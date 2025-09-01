package auth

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
	"github.com/google/uuid"
	"time"
)

// AuthService -.
type AuthService struct {
	cfg  *config.Config
	log  *logger.Logger
	repo repo.UsersRepoI
}

// NewAuthService -.
func NewAuthService(pg *postgres.Postgres, cfg *config.Config, log *logger.Logger) *AuthService {
	return &AuthService{
		cfg:  cfg,
		log:  log,
		repo: user.New(pg),
	}
}

// Register - .
func (uc *AuthService) Register(ctx context.Context, req entity.User) (res entity.UserPK, err error) {

	req.ID = uuid.NewString()
	switch {
	case !helper.IsEmailValid(req.Email):
		return res, fmt.Errorf("UsersService - Register - helper.Validation: invalid email")

	case !helper.IsPasswordValid(req.Password):
		return res, fmt.Errorf("UsersService - Register - helper.Validation: invalid password")

	case !helper.IsLoginValid(req.Username):
		return res, fmt.Errorf("UsersService - Register - helper.Validation: invalid username")

	case !helper.IsPhoneValid(req.PhoneNumber):
		return res, fmt.Errorf("UsersService - Register - helper.Validation: invalid phone number")
	}

	// CreatedBy stores the ID of the user who created this record.
	// If the user is created by an Admin or Superadmin, this will contain their ID.
	req.CreatedBy = req.ID
	req.UpdatedBy = req.ID

	req.Password, err = helper.HashPassword(req.Password)
	if err != nil {
		return res, fmt.Errorf("UsersService - Register - helper.HashPassword: %w", err)
	}
	req.Status = entity.IN_VERIFY.String()
	res, err = uc.repo.Create(ctx, req)
	if err != nil {
		return res, fmt.Errorf("UsersService - Register - s.repo.Create: %w", err)
	}

	go func(req *entity.User) {
		emailCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		activationUrl, resendUrl, err := helper.GenerateActivationLink(req.ID, uc.cfg.App.BaseUrl)
		if err != nil {
			uc.log.Error(fmt.Errorf("UsersService - Register - helper.GenerateActivationLink: %w", err))
		}

		if err := helper.SendEmail(uc.cfg, uc.cfg.Resource.Path+"/activate.html", map[string]string{
			"subject":             "Verify your email address",
			"to":                  req.Email,
			"username":            req.Name,
			"activationUrl":       activationUrl,
			"resendActivationUrl": resendUrl,
		}); err != nil {
			uc.log.Error(fmt.Errorf("UsersService - Register - helper.SendEmail: %w", err))
		}

		select {
		case <-emailCtx.Done():
			uc.log.Error("email send canceled or timeout")
		default:
			if err != nil {
				uc.log.Error(fmt.Errorf("UsersService - ResendActivationURl - helper.SendEmail: %w", err))
			}
		}
	}(&req)

	return res, err
}

func (uc *AuthService) Activate(ctx context.Context, req string) (res entity.UserPK, err error) {
	userID, err := helper.ParseActivationToken(req)
	if err != nil {
		return res, fmt.Errorf("UsersService - Activate - helper.ParseActivationToken: %w", err)
	}
	userRes, err := uc.repo.GetSingle(ctx, entity.UserPK{ID: userID})
	switch {
	case err != nil:
		return res, fmt.Errorf("UsersService - Activate - s.repo.GetSingle: %w", err)
	case userRes.Status == entity.ACTIVE.String():
		return res, nil
	}
	res, err = uc.repo.Activate(ctx, entity.ActivationModel{
		ID:        userID,
		Status:    entity.ACTIVE.String(),
		UpdatedBy: userRes.ID,
	})
	if err != nil {
		return res, fmt.Errorf("UsersService - Activate - s.repo.Activate: %w", err)
	}
	return res, err
}

func (uc *AuthService) ResendActivationUrl(ctx context.Context, req string) (res entity.UserPK, err error) {
	params, err := helper.ResendActivationLink(req, uc.cfg.App.BaseUrl)
	if err != nil {
		return res, fmt.Errorf("UsersService - ResendActivationURl - helper.ParseActivationToken: %w", err)
	}

	userResponse, err := uc.repo.GetSingle(ctx, entity.UserPK{ID: params["user_id"]})
	if err != nil {
		return res, fmt.Errorf("UsersService - ResendActivationURl - s.repo.GetSingle: %w", err)
	}

	if userResponse.Status == entity.ACTIVE.String() {
		return res, fmt.Errorf("UsersService - ResendActivationURl - helper.CheckPasswordHash: user is already active")
	}

	go func(u *entity.User, params map[string]string) {
		emailCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		err := helper.SendEmail(uc.cfg,
			uc.cfg.Resource.Path+"/activate.html",
			map[string]string{
				"subject":             "Verify your email address",
				"to":                  u.Email,
				"username":            u.Name,
				"activationUrl":       params["activation_url"],
				"resendActivationUrl": params["resend_url"],
			},
		)
		select {
		case <-emailCtx.Done():
			uc.log.Error("email send canceled or timeout")
		default:
			if err != nil {
				uc.log.Error(fmt.Errorf("UsersService - ResendActivationURl - helper.SendEmail: %w", err))
			}
		}
	}(&userResponse, params)

	return res, err
}

func (uc *AuthService) Login(ctx context.Context, req entity.Login) (res entity.User, err error) {
	if len(req.Login) < 8 || len(req.Password) < 8 {
		return res, fmt.Errorf("UsersService - Login - helper.Validation: invalid login or password")
	}

	userRes, err := uc.repo.GetByUsername(ctx, req.Login)
	if err != nil {
		return res, fmt.Errorf("UsersService - Login - s.repo.GetByUsername: %w", err)
	}
	switch {
	case !helper.CheckPasswordHash(req.Password, userRes.Password):
		return res, fmt.Errorf("UsersService - Login - helper.CheckPasswordHash: invalid password")
	case userRes.Status != entity.ACTIVE.String():
		return res, fmt.Errorf("UsersService - Login - helper.CheckPasswordHash: user is not active")
	}

	return userRes, nil

}

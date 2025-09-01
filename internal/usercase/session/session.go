package session

import (
	"GolandProjects/auth-service/config"
	"GolandProjects/auth-service/internal/entity"
	"GolandProjects/auth-service/internal/repo"
	"GolandProjects/auth-service/internal/repo/session"
	"GolandProjects/auth-service/internal/usercase/helper"
	"GolandProjects/auth-service/pkg/logger"
	"GolandProjects/auth-service/pkg/postgres"
	"context"
	"fmt"
	"github.com/google/uuid"
)

// SessionsService -.
type SessionsService struct {
	cfg  *config.Config
	log  *logger.Logger
	repo repo.SessionsRepoI
}

// NewSessionsService -.
func NewSessionsService(pg *postgres.Postgres, cfg *config.Config, log *logger.Logger) *SessionsService {
	return &SessionsService{
		cfg:  cfg,
		log:  log,
		repo: session.New(pg),
	}
}

func (uc *SessionsService) Create(ctx context.Context, req entity.Session) (res entity.Session, err error) {
	req.ID = uuid.NewString()
	id, err := uc.repo.Create(ctx, req)
	if err != nil {
		return res, fmt.Errorf("SessionsService - Create - s.repo.Create: %w", err)
	}
	res, err = uc.repo.GetSingle(ctx, id)
	if err != nil {
		return res, fmt.Errorf("SessionsService - Create - s.repo.GetSingle: %w", err)
	}
	return res, err
}

func (uc *SessionsService) GetList(ctx context.Context, req entity.GetListFilter) (res entity.SessionList, err error) {
	res, err = uc.repo.GetList(ctx, req)
	if err != nil {
		return res, fmt.Errorf("SessionsService - GetList - s.repo.GetList: %w", err)
	}
	return res, err
}

func (uc *SessionsService) GetSingle(ctx context.Context, req entity.SessionPK) (res entity.Session, err error) {
	if req.ID == "" {
		return res, fmt.Errorf("SessionsService - GetSingle - helper.Validation: invalid id")
	}
	res, err = uc.repo.GetSingle(ctx, req)
	if err != nil {
		return res, fmt.Errorf("SessionsService - GetSingle - s.repo.GetSingle: %w", err)
	}
	return res, err
}

func (uc *SessionsService) Update(ctx context.Context, req entity.Session) (res entity.Session, err error) {
	res, err = uc.repo.Update(ctx, req)
	if err != nil {
		return res, fmt.Errorf("SessionsService - Update - s.repo.Update: %w", err)
	}
	return res, err
}

func (uc *SessionsService) Delete(ctx context.Context, req entity.SessionPK) (err error) {
	if req.ID == "" {
		return fmt.Errorf("SessionsService - GetSingle - helper.Validation: invalid id")
	}
	err = uc.repo.Delete(ctx, req)
	if err != nil {
		return fmt.Errorf("SessionsService - Delete - s.repo.Delete: %w", err)
	}
	return err
}

func (uc *SessionsService) UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (res entity.RowsEffected, err error) {
	res, err = uc.repo.UpdateField(ctx, req)
	if err != nil {
		return res, fmt.Errorf("SessionsService - UpdateField - s.repo.UpdateField: %w", err)
	}
	return res, err
}

func (uc *SessionsService) DeactivateSession(ctx context.Context, req entity.DeactivateSession) error {
	if !helper.IsUUIDValid(req.ID) {
		return fmt.Errorf("SessionsService - DeactivateSession - helper.Validation: invalid id")
	}
	err := uc.repo.DeactivateSession(ctx, req)
	if err != nil {
		return fmt.Errorf("SessionsService - DeactivateSession - s.repo.DeactivateSession: %w", err)
	}
	return err
}

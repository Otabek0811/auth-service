package role

import (
	"GolandProjects/auth-service/config"
	"GolandProjects/auth-service/internal/entity"
	"GolandProjects/auth-service/internal/repo"
	"GolandProjects/auth-service/internal/repo/role"
	"GolandProjects/auth-service/pkg/logger"
	"GolandProjects/auth-service/pkg/postgres"
	"context"
	"fmt"
	"github.com/google/uuid"
)

// RolesService -.
type RolesService struct {
	cfg  *config.Config
	log  *logger.Logger
	repo repo.RolesRepoI
}

// NewRolesService -.
func NewRolesService(pg *postgres.Postgres, cfg *config.Config, log *logger.Logger) *RolesService {
	return &RolesService{
		cfg:  cfg,
		log:  log,
		repo: role.New(pg),
	}
}

func (uc *RolesService) Create(ctx context.Context, req entity.Role) (res entity.RolePK, err error) {
	switch {
	case req.Name == "":
		return res, fmt.Errorf("RolesService - Create - helper.Validation: invalid name")
	case req.CreatedBy == "":
		return res, fmt.Errorf("RolesService - Create - helper.Validation: invalid created by")
	}
	req.Status = true
	req.ID = uuid.NewString()
	res, err = uc.repo.Create(ctx, req)
	if err != nil {
		return res, fmt.Errorf("RolesService - Create - s.repo.Create: %w", err)
	}
	return res, err
}

func (uc *RolesService) GetList(ctx context.Context, req entity.GetListFilter) (res entity.GetRoles, err error) {
	res, err = uc.repo.GetList(ctx, req)
	if err != nil {
		return res, fmt.Errorf("RolesService - GetList - s.repo.GetList: %w", err)
	}
	return res, err
}

func (uc *RolesService) GetSingle(ctx context.Context, req entity.RolePK) (res entity.Role, err error) {
	if req.ID == "" {
		return res, fmt.Errorf("RolesService - GetSingle - helper.Validation: invalid id")
	}
	res, err = uc.repo.GetSingle(ctx, req)
	if err != nil {
		return res, fmt.Errorf("RolesService - GetSingle - s.repo.GetSingle: %w", err)
	}
	return res, err
}

func (uc *RolesService) Update(ctx context.Context, req entity.UpdateRole) (res entity.RolePK, err error) {
	switch {
	case req.Name == "":
		return res, fmt.Errorf("RolesService - Create - helper.Validation: invalid name")
	case req.UpdatedBy == "":
		return res, fmt.Errorf("RolesService - Create - helper.Validation: invalid updated by")
	}
	res, err = uc.repo.Update(ctx, req)
	if err != nil {
		return res, fmt.Errorf("RolesService - Update - s.repo.Update: %w", err)
	}
	return res, err
}

func (uc *RolesService) Delete(ctx context.Context, req entity.RolePK) (err error) {
	if req.ID == "" {
		return fmt.Errorf("RolesService - GetSingle - helper.Validation: invalid id")
	}
	err = uc.repo.Delete(ctx, req)
	if err != nil {
		return fmt.Errorf("RolesService - Delete - s.repo.Delete: %w", err)
	}
	return err
}

func (uc *RolesService) UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (res entity.RowsEffected, err error) {
	res, err = uc.repo.UpdateField(ctx, req)
	if err != nil {
		return res, fmt.Errorf("RolesService - UpdateField - s.repo.UpdateField: %w", err)
	}
	return res, err
}

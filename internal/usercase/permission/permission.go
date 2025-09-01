package permission

import (
	"GolandProjects/auth-service/config"
	"GolandProjects/auth-service/internal/entity"
	"GolandProjects/auth-service/internal/repo"
	"GolandProjects/auth-service/internal/repo/permission"
	"GolandProjects/auth-service/internal/usercase/helper"
	"GolandProjects/auth-service/pkg/logger"
	"GolandProjects/auth-service/pkg/postgres"
	"context"
	"fmt"
	"github.com/google/uuid"
)

// PermissionsService -.
type PermissionsService struct {
	cfg  *config.Config
	log  *logger.Logger
	repo repo.PermissionsRepoI
}

// NewPermissionsService -.
func NewPermissionsService(pg *postgres.Postgres, cfg *config.Config, log *logger.Logger) *PermissionsService {
	return &PermissionsService{
		cfg:  cfg,
		log:  log,
		repo: permission.New(pg),
	}
}

func (uc *PermissionsService) Create(ctx context.Context, req entity.Permission) (res entity.PermissionPK, err error) {
	switch {
	case req.Name == "":
		return res, fmt.Errorf("PermissionsService - Create - helper.Validation: invalid name")
	case req.CreatedBy == "":
		return res, fmt.Errorf("PermissionsService - Create - helper.Validation: invalid created by")
	case req.Path == "":
		return res, fmt.Errorf("PermissionsService - Create - helper.Validation: invalid path")
	}
	req.ID = uuid.NewString()
	req.Status = true
	res, err = uc.repo.Create(ctx, req)
	if err != nil {
		return res, fmt.Errorf("PermissionsService - Create - s.repo.Create: %w", err)
	}
	return res, err
}

func (uc *PermissionsService) GetList(ctx context.Context, req entity.GetListFilter) (res entity.GetPermissions, err error) {
	res, err = uc.repo.GetList(ctx, req)
	if err != nil {
		return res, fmt.Errorf("PermissionsService - GetList - s.repo.GetList: %w", err)
	}
	return res, err
}

func (uc *PermissionsService) GetSingle(ctx context.Context, req entity.PermissionPK) (res entity.Permission, err error) {
	if req.ID == "" {
		return res, fmt.Errorf("PermissionsService - GetSingle - helper.Validation: invalid id")
	}
	res, err = uc.repo.GetSingle(ctx, req)
	if err != nil {
		return res, fmt.Errorf("PermissionsService - GetSingle - s.repo.GetSingle: %w", err)
	}
	return res, err
}

func (uc *PermissionsService) Update(ctx context.Context, req entity.UpdatePermission) (res entity.PermissionPK, err error) {
	switch {
	case req.Name == "":
		return res, fmt.Errorf("PermissionsService - Create - helper.Validation: invalid name")
	case req.UpdatedBy == "":
		return res, fmt.Errorf("PermissionsService - Create - helper.Validation: invalid updated by")
	}
	res, err = uc.repo.Update(ctx, req)
	if err != nil {
		return res, fmt.Errorf("PermissionsService - Update - s.repo.Update: %w", err)
	}
	return res, err
}

func (uc *PermissionsService) Delete(ctx context.Context, req entity.PermissionPK) (err error) {
	if req.ID == "" {
		return fmt.Errorf("PermissionsService - GetSingle - helper.Validation: invalid id")
	}
	err = uc.repo.Delete(ctx, req)
	if err != nil {
		return fmt.Errorf("PermissionsService - Delete - s.repo.Delete: %w", err)
	}
	return err
}

func (uc *PermissionsService) UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (res entity.RowsEffected, err error) {
	res, err = uc.repo.UpdateField(ctx, req)
	if err != nil {
		return res, fmt.Errorf("PermissionsService - UpdateField - s.repo.UpdateField: %w", err)
	}
	return res, err
}

func (uc *PermissionsService) AddRolePermission(ctx context.Context, req entity.RolePermission) (res string, err error) {
	req.ID = uuid.NewString()
	res, err = uc.repo.AddRolePermission(ctx, req)
	if err != nil {
		return res, fmt.Errorf("PermissionsService - AddRolePermission - s.repo.AddRolePermission: %w", err)
	}
	return res, err
}

func (uc *PermissionsService) BatchAddRolePermission(ctx context.Context, req []entity.RolePermission) (err error) {
	err = uc.repo.BatchAddRolePermissions(ctx, req)
	if err != nil {
		return fmt.Errorf("PermissionsService - BatchAddRolePermission - s.repo.BatchAddRolePermission: %w", err)
	}
	return err
}

func (uc *PermissionsService) DeleteRolePermission(ctx context.Context, req string) (err error) {
	if helper.IsUUIDValid(req) == false {
		return fmt.Errorf("PermissionsService - DeleteRolePermission - helper.Validation: invalid id")
	}
	err = uc.repo.DeleteRolePermission(ctx, req)
	if err != nil {
		return fmt.Errorf("PermissionsService - DeleteRolePermission - s.repo.DeleteRolePermission: %w", err)
	}
	return err
}

func (uc *PermissionsService) AddUserPermission(ctx context.Context, req entity.UserPermission) (res string, err error) {
	req.ID = uuid.NewString()
	res, err = uc.repo.AddUserPermission(ctx, req)
	if err != nil {
		return res, fmt.Errorf("PermissionsService - AddUserPermission - s.repo.AddUserPermission: %w", err)
	}
	return res, err
}

func (uc *PermissionsService) BatchAddUserPermission(ctx context.Context, req []entity.UserPermission) (err error) {
	err = uc.repo.BatchAddUserPermissions(ctx, req)
	if err != nil {
		return fmt.Errorf("PermissionsService - BatchAddUserPermission - s.repo.BatchAddUserPermission: %w", err)
	}
	return err
}

func (uc *PermissionsService) DeleteUserPermission(ctx context.Context, req string) (err error) {
	if helper.IsUUIDValid(req) == false {
		return fmt.Errorf("PermissionsService - DeleteUserPermission - helper.Validation: invalid id")
	}
	err = uc.repo.DeleteUserPermission(ctx, req)
	if err != nil {
		return fmt.Errorf("PermissionsService - DeleteUserPermission - s.repo.DeleteUserPermission: %w", err)
	}
	return err
}

func (uc *PermissionsService) HasPermission(ctx context.Context, req entity.CheckPermission) (res bool, err error) {
	if req.UserID == "" && req.RoleID == "" {
		return res, fmt.Errorf("PermissionsService - HasPermission - helper.Validation: invalid user id or role id")
	}
	res, err = uc.repo.HasPermission(ctx, req)
	if err != nil {
		return res, fmt.Errorf("PermissionsService - HasPermission - s.repo.HasPermission: %w", err)
	}
	return res, err
}

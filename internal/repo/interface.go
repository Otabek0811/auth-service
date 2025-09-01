// Package repo implements application outer layer logic. Each logic group in an own file.
package repo

import (
	"GolandProjects/auth-service/internal/entity"
	"context"
)

//go:generate mockgen -source=contracts.go -destination=../usecase/mocks_repo_test.go -package=usecase_test

type (
	UsersRepoI interface {
		Create(ctx context.Context, req entity.User) (res entity.UserPK, err error)
		GetList(context.Context, entity.GetListFilter) (entity.GetUsers, error)
		Activate(ctx context.Context, req entity.ActivationModel) (res entity.UserPK, err error)
		DeActivate(ctx context.Context, req entity.ActivationModel) (res entity.UserPK, err error)
		GetSingle(ctx context.Context, req entity.UserPK) (entity.User, error)
		GetByUsername(ctx context.Context, login string) (entity.User, error)
		Update(ctx context.Context, req entity.UpdateUser) (res entity.UserPK, err error)
		UpdateLogin(ctx context.Context, req entity.UserLogin) (res entity.UserPK, err error)
		Delete(ctx context.Context, req entity.UserPK) error
		CheckLogin(ctx context.Context, req entity.UserLogin) (bool, error)
	}

	RolesRepoI interface {
		Create(ctx context.Context, req entity.Role) (res entity.RolePK, err error)
		GetList(ctx context.Context, req entity.GetListFilter) (entity.GetRoles, error)
		GetSingle(ctx context.Context, req entity.RolePK) (entity.Role, error)
		Update(ctx context.Context, req entity.UpdateRole) (res entity.RolePK, err error)
		Delete(ctx context.Context, req entity.RolePK) (err error)
		UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error)
	}

	PermissionsRepoI interface {
		Create(ctx context.Context, req entity.Permission) (res entity.PermissionPK, err error)
		GetList(ctx context.Context, req entity.GetListFilter) (entity.GetPermissions, error)
		GetSingle(ctx context.Context, req entity.PermissionPK) (entity.Permission, error)
		Update(ctx context.Context, req entity.UpdatePermission) (res entity.PermissionPK, err error)
		Delete(ctx context.Context, req entity.PermissionPK) (err error)
		UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error)
		AddRolePermission(ctx context.Context, req entity.RolePermission) (string, error)
		BatchAddRolePermissions(ctx context.Context, reqs []entity.RolePermission) error
		DeleteRolePermission(ctx context.Context, req string) error
		AddUserPermission(ctx context.Context, req entity.UserPermission) (string, error)
		BatchAddUserPermissions(ctx context.Context, reqs []entity.UserPermission) error
		DeleteUserPermission(ctx context.Context, req string) error
		HasPermission(ctx context.Context, req entity.CheckPermission) (bool, error)
	}

	SessionsRepoI interface {
		Create(ctx context.Context, req entity.Session) (entity.SessionPK, error)
		GetSingle(ctx context.Context, req entity.SessionPK) (entity.Session, error)
		GetList(ctx context.Context, req entity.GetListFilter) (entity.SessionList, error)
		Update(ctx context.Context, req entity.Session) (entity.Session, error)
		Delete(ctx context.Context, req entity.SessionPK) error
		UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error)
		DeactivateSession(ctx context.Context, req entity.DeactivateSession) error
	}
)

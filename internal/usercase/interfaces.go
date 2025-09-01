// Package usecase implements application business logic. Each logic group in own file.
package usecase

import (
	"GolandProjects/auth-service/internal/entity"
	"context"
)

//go:generate mockgen -source=interfaces.go -destination=./mocks_test.go -package=usecase_test

type (
	AuthServiceI interface {
		Register(ctx context.Context, req entity.User) (res entity.UserPK, err error)
		Activate(ctx context.Context, req string) (res entity.UserPK, err error)
		ResendActivationUrl(ctx context.Context, req string) (res entity.UserPK, err error)
		Login(ctx context.Context, req entity.Login) (res entity.User, err error)
	}

	UsersServiceI interface {
		GetList(ctx context.Context, req entity.GetListFilter) (entity.GetUsers, error)
		GetSingle(ctx context.Context, req entity.UserPK) (res entity.User, err error)
		Update(ctx context.Context, req entity.UpdateUser) (res entity.UserPK, err error)
		Delete(ctx context.Context, req entity.UserPK) (err error)
		UpdateLogin(ctx context.Context, req entity.UserLogin) (res entity.UserPK, err error)
		DeActivate(ctx context.Context, req entity.ActivationModel) (res entity.UserPK, err error)
	}

	RolesServiceI interface {
		Create(ctx context.Context, req entity.Role) (res entity.RolePK, err error)
		GetList(ctx context.Context, req entity.GetListFilter) (entity.GetRoles, error)
		GetSingle(ctx context.Context, req entity.RolePK) (entity.Role, error)
		Update(ctx context.Context, req entity.UpdateRole) (res entity.RolePK, err error)
		Delete(ctx context.Context, req entity.RolePK) (err error)
		UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error)
	}

	PermissionsServiceI interface {
		Create(ctx context.Context, req entity.Permission) (res entity.PermissionPK, err error)
		GetList(ctx context.Context, req entity.GetListFilter) (entity.GetPermissions, error)
		GetSingle(ctx context.Context, req entity.PermissionPK) (entity.Permission, error)
		Update(ctx context.Context, req entity.UpdatePermission) (res entity.PermissionPK, err error)
		Delete(ctx context.Context, req entity.PermissionPK) (err error)
		UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error)
		AddRolePermission(ctx context.Context, req entity.RolePermission) (res string, err error)
		BatchAddRolePermission(ctx context.Context, req []entity.RolePermission) (err error)
		DeleteRolePermission(ctx context.Context, req string) (err error)
		AddUserPermission(ctx context.Context, req entity.UserPermission) (res string, err error)
		BatchAddUserPermission(ctx context.Context, req []entity.UserPermission) (err error)
		DeleteUserPermission(ctx context.Context, req string) (err error)
		HasPermission(ctx context.Context, req entity.CheckPermission) (res bool, err error)
	}

	SessionsServiceI interface {
		Create(ctx context.Context, req entity.Session) (entity.Session, error)
		GetList(ctx context.Context, req entity.GetListFilter) (entity.SessionList, error)
		GetSingle(ctx context.Context, req entity.SessionPK) (entity.Session, error)
		Update(ctx context.Context, req entity.Session) (entity.Session, error)
		Delete(ctx context.Context, req entity.SessionPK) error
		UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error)
		DeactivateSession(ctx context.Context, req entity.DeactivateSession) error
	}
)

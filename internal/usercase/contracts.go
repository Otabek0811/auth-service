// Package usecase implements application business logic. Each logic group in own file.
package usecase

import (
	"GolandProjects/auth-service/config"
	"GolandProjects/auth-service/internal/usercase/auth"
	"GolandProjects/auth-service/internal/usercase/permission"
	"GolandProjects/auth-service/internal/usercase/role"
	"GolandProjects/auth-service/internal/usercase/session"
	"GolandProjects/auth-service/internal/usercase/user"
	"GolandProjects/auth-service/pkg/logger"
	"GolandProjects/auth-service/pkg/postgres"
)

//go:generate mockgen -source=interfaces.go -destination=./mocks_usecase_test.go -package=usecase_test

// UseCase -.
type UseCase struct {
	AuthService        AuthServiceI
	UsersService       UsersServiceI
	RolesService       RolesServiceI
	PermissionsService PermissionsServiceI
	SessionsService    SessionsServiceI
}

// New -.
func New(pg *postgres.Postgres, config *config.Config, logger *logger.Logger) *UseCase {
	return &UseCase{
		AuthService:        auth.NewAuthService(pg, config, logger),
		UsersService:       user.NewUsersService(pg, config, logger),
		RolesService:       role.NewRolesService(pg, config, logger),
		PermissionsService: permission.NewPermissionsService(pg, config, logger),
		SessionsService:    session.NewSessionsService(pg, config, logger),
	}
}

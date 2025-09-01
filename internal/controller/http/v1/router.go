package v1

import (
	"GolandProjects/auth-service/config"
	usecase "GolandProjects/auth-service/internal/usercase"
	"GolandProjects/auth-service/pkg/logger"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// NewUserRoutes -.
func NewUserRoutes(apiV1Group fiber.Router, userCase *usecase.UseCase, log logger.Interface, cfg *config.Config) {
	r := &V1{userCase: userCase, log: log, validator: validator.New(validator.WithRequiredStructEnabled()), cfg: cfg, loginLimiter: NewLoginLimiter()}

	authGroup := apiV1Group.Group("/auth")
	{
		authGroup.Post("/register", r.register)
		authGroup.Get("/activate/:activation_token", r.activate)
		authGroup.Get("/resend-activation/:activation_token", r.resendActivation)
		authGroup.Post("/login", r.login)
		authGroup.Get("/has-access", r.hasAccess)
	}

	userGroup := apiV1Group.Group("/users")

	{
		userGroup.Get("/", r.getUserList)
		userGroup.Get("/:id", r.getUser)
		userGroup.Put("/:id", r.updateUser)
		userGroup.Delete("/:id", r.deleteUser)
		userGroup.Put("/user-login", r.updateUserLogin)
		userGroup.Put("/deactivate/:id", r.deActivateUser)
	}

	roleGroup := apiV1Group.Group("/roles")
	{
		roleGroup.Post("/", r.createRole)
		roleGroup.Get("/", r.getRoleList)
		roleGroup.Get("/:id", r.getRole)
		roleGroup.Put("/:id", r.updateRole)
		roleGroup.Delete("/:id", r.deleteRole)
		roleGroup.Patch("/", r.updateRoleField)

	}

	permissionGroup := apiV1Group.Group("/permissions")
	{
		permissionGroup.Post("/", r.createPermission)
		permissionGroup.Get("/", r.getPermissionList)
		permissionGroup.Get("/:id", r.getPermission)
		permissionGroup.Put("/:id", r.updatePermission)
		permissionGroup.Delete("/:id", r.deletePermission)
		permissionGroup.Patch("/", r.updatePermissionField)
		permissionGroup.Post("/add-role-permission", r.addRolePermission)
		permissionGroup.Delete("/delete-role-permission/:id", r.deleteRolePermission)
		permissionGroup.Post("/add-user-permission", r.addUserPermission)
		permissionGroup.Delete("/delete-user-permission/:id", r.deleteUserPermission)
	}

}

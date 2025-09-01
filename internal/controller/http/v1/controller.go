package v1

import (
	"GolandProjects/auth-service/config"
	usecase "GolandProjects/auth-service/internal/usercase"
	"GolandProjects/auth-service/pkg/logger"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// V1 -.
type V1 struct {
	userCase     *usecase.UseCase
	log          logger.Interface
	validator    *validator.Validate
	cfg          *config.Config
	loginLimiter *LoginLimiter
}

func (r *V1) HandleSuccessResponse(ctx *fiber.Ctx, code int, data interface{}) error {
	return ctx.Status(code).JSON(fiber.Map{
		"code":    code,
		"success": true,
		"data":    data,
	})
}

func (r *V1) HandleErrorResponse(ctx *fiber.Ctx, code int, msg string, err error) error {
	return ctx.Status(code).JSON(fiber.Map{
		"success": false,
		"message": msg,
		"error":   err.Error(),
		"code":    code,
	})
}

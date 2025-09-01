package http

import (
	"GolandProjects/auth-service/config"
	"GolandProjects/auth-service/internal/controller/http/middleware"
	v1 "GolandProjects/auth-service/internal/controller/http/v1"
	usecase "GolandProjects/auth-service/internal/usercase"
	"GolandProjects/auth-service/pkg/logger"
	"github.com/ansrivas/fiberprometheus/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"net/http"
)

// NewRouter -.
// Swagger spec:
// @title       Go Clean Template API
// @description Using a translation service as an example
// @version     1.0
// @host        localhost:8080
// @BasePath    /v1
func NewRouter(app *fiber.App, cfg *config.Config, useCase *usecase.UseCase, log logger.Interface) {
	// Options
	app.Use(middleware.Logger(log))
	app.Use(middleware.Recovery(log))

	// Prometheus metrics
	if cfg.Metrics.Enabled {
		prometheus := fiberprometheus.New("my-service-name")
		prometheus.RegisterAt(app, "/metrics")
		app.Use(prometheus.Middleware)
	}

	// Swagger
	if cfg.Swagger.Enabled {
		app.Get("/swagger/*", swagger.HandlerDefault)
	}

	// K8s
	app.Get("/health", func(ctx *fiber.Ctx) error { return ctx.SendStatus(http.StatusOK) })

	// Routers
	apiV1Group := app.Group("/api/v1")
	{
		v1.NewUserRoutes(apiV1Group, useCase, log, cfg)
	}
}

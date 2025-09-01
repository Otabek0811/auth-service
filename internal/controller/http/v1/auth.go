package v1

import (
	"GolandProjects/auth-service/internal/entity"
	"GolandProjects/auth-service/pkg/jwt"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"html/template"
	"net/http"
	"strings"
	"time"
)

const (
	_atExpireInTime = time.Hour * 6
	_rtExpireInTime = time.Hour * 48
)

func (r *V1) register(ctx *fiber.Ctx) error {
	req := entity.User{}
	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - register user")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}

	res, err := r.userCase.AuthService.Register(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - register user")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}

	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) activate(ctx *fiber.Ctx) error {
	req := ctx.Params("activation_token")
	templateFile := r.cfg.Resource.Path + "/activate_success.html"
	res, err := r.userCase.AuthService.Activate(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - activate user")
		templateFile = r.cfg.Resource.Path + "/activate_error.html"
	}

	tmpl, err := template.ParseFiles(templateFile)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).SendString("template error: " + err.Error())
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, res); err != nil {
		return ctx.Status(http.StatusInternalServerError).SendString("template execution error: " + err.Error())
	}

	ctx.Type("html")
	return ctx.Status(http.StatusOK).SendString(buf.String())
}

func (r *V1) resendActivation(ctx *fiber.Ctx) error {
	var templateFile string
	activationToken := ctx.Params("activation_token")
	res, err := r.userCase.AuthService.ResendActivationUrl(ctx.UserContext(), activationToken)

	switch {
	case err == nil:
		templateFile = r.cfg.Resource.Path + "/resend_activate_success.html"
	case err.Error() == "UsersService - ResendActivationURl - helper.CheckPasswordHash: user is already active":
		templateFile = r.cfg.Resource.Path + "/activate_already_success.html"
	default:
		templateFile = r.cfg.Resource.Path + "/resend_activate_error.html"
	}

	tmpl, err := template.ParseFiles(templateFile)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).SendString("template error: " + err.Error())
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, res); err != nil {
		return ctx.Status(http.StatusInternalServerError).SendString("template execution error: " + err.Error())
	}

	ctx.Type("html")
	return ctx.Status(http.StatusOK).SendString(buf.String())
}

func (r *V1) login(ctx *fiber.Ctx) error {
	ip := ctx.IP()
	attempts, lastTime := r.loginLimiter.Get(ip)

	if attempts > 3 && time.Since(lastTime) < 5*time.Minute {
		return r.HandleErrorResponse(ctx, http.StatusTooManyRequests, "too many attempts", errors.New("try again later"))
	}
	req := entity.Login{}
	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - login user")
		r.loginLimiter.Increment(ip)
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}

	user, err := r.userCase.AuthService.Login(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - login user")
		r.loginLimiter.Increment(ip)
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	r.loginLimiter.Reset(ip)

	// create session
	newSession := entity.Session{
		UserID:       user.ID,
		IPAddress:    ctx.IP(),
		ExpiresAt:    time.Now().Add(time.Hour * 24),
		UserAgent:    ctx.Get("User-Agent"),
		IsActive:     true,
		LastActiveAt: time.Now(),
		Platform:     req.Platform,
	}
	newSession.CreatedBy = user.ID
	newSession.UpdatedBy = user.ID

	session, err := r.userCase.SessionsService.Create(ctx.UserContext(), newSession)
	if err != nil {
		r.log.Error(err, "http - v1 - create session")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}

	// generate jwt token
	jwtFields := map[string]interface{}{
		"user_id":      user.ID,
		"user_role":    user.Role.Name,
		"user_role_id": user.Role.ID,
		"platform":     req.Platform,
		"session_id":   session.ID,
		"iat":          time.Now().Unix(),
		"exp":          time.Now().Add(_atExpireInTime).Unix(),
	}

	atToken, err := jwt.GenerateJWT(jwtFields, r.cfg.Jwt.Secret)
	if err != nil {
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}

	jwtFields["iat"] = time.Now().Unix()
	jwtFields["exp"] = time.Now().Add(_rtExpireInTime).Unix()

	rtToken, err := jwt.GenerateJWT(jwtFields, r.cfg.Jwt.Secret)
	if err != nil {
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}

	return r.HandleSuccessResponse(ctx, http.StatusOK, map[string]interface{}{
		"access_token":  atToken,
		"refresh_token": rtToken,
		"user":          user,
		"session":       session,
	})
}

func (r *V1) hasAccess(ctx *fiber.Ctx) error {
	token := ctx.Get("Authorization")
	if token == "" {
		return ctx.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized", "has_access": false})
	}

	permName := ctx.Query("perm_name", "")
	if permName == "" {
		return ctx.Status(http.StatusForbidden).JSON(fiber.Map{"error": "permission denied", "has_access": false})
	}

	token = strings.TrimPrefix(token, "Bearer ")

	claims, err := jwt.ParseJWT(token, r.cfg.Jwt.Secret)
	if err != nil {
		return ctx.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized", "has_access": false})
	}
	for key, value := range claims {
		ctx.Request().Header.Set(key, fmt.Sprintf("%v", value))
	}

	session, err := r.userCase.SessionsService.GetSingle(ctx.Context(), entity.SessionPK{
		ID: ctx.Get("session_id"),
	})
	if err != nil {
		return ctx.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Session is invalid", "has_access": false})
	}

	if !session.IsActive {
		return ctx.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Session is not active", "has_access": false})
	}

	check, err := r.userCase.PermissionsService.HasPermission(ctx.UserContext(), entity.CheckPermission{
		RoleID:   ctx.Get("user_role_id"),
		UserID:   ctx.Get("user_id"),
		PermName: ctx.Query("perm_name"),
	})

	if err != nil {
		return ctx.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized", "has_access": false})
	}

	if !check && ctx.Get("user_role") != "SUPERADMIN" {
		return ctx.Status(http.StatusForbidden).JSON(fiber.Map{"error": "permission denied", "has_access": false})
	}
	payload := map[string]interface{}{
		"has_access":   true,
		"user_id":      ctx.Get("user_id"),
		"user_role":    ctx.Get("user_role"),
		"user_role_id": ctx.Get("user_role_id"),
	}

	return ctx.Status(http.StatusOK).JSON(payload)
}

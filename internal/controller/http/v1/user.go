package v1

import (
	"GolandProjects/auth-service/internal/entity"
	"encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

func (r *V1) getUserList(ctx *fiber.Ctx) error {
	var (
		req entity.GetListFilter
	)

	req.Page = ctx.QueryInt("page", 0)
	req.Limit = ctx.QueryInt("limit", 10)
	search := ctx.Query("search", "")

	if search != "" {

		req.Filters = append(req.Filters,
			entity.Filter{
				Column: "slug",
				Type:   "search",
				Value:  search,
			},
		)
	}

	req.OrderBy = append(req.OrderBy, entity.OrderBy{
		Column: "created_at",
		Order:  "desc",
	})

	res, err := r.userCase.UsersService.GetList(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - get user list")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}

	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) getUser(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	res, err := r.userCase.UsersService.GetSingle(ctx.UserContext(), entity.UserPK{
		ID: id,
	})
	if err != nil {
		r.log.Error(err, "http - v1 - get role")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) updateUser(ctx *fiber.Ctx) error {
	req := entity.UpdateUser{}

	req.ID = ctx.Params("id")
	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - update user")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}
	userID := ctx.Get("user_id")

	req.UpdatedBy = userID

	res, err := r.userCase.UsersService.Update(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - update user")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) updateUserLogin(ctx *fiber.Ctx) error {
	req := entity.UserLogin{}

	req.ID = ctx.Params("id")
	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - update user login")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}
	userID := ctx.Get("user_id")

	req.UpdatedBy = userID

	res, err := r.userCase.UsersService.UpdateLogin(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - update user login")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) deleteUser(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := r.userCase.UsersService.Delete(ctx.UserContext(), entity.UserPK{ID: id})
	if err != nil {
		r.log.Error(err, "http - v1 - delete user")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, nil)
}

func (r *V1) deActivateUser(ctx *fiber.Ctx) error {
	var req entity.ActivationModel
	req.ID = ctx.Params("id")
	req.UpdatedBy = ctx.Get("user_id")
	res, err := r.userCase.UsersService.DeActivate(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - deActivate user")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

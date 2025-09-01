package v1

import (
	"GolandProjects/auth-service/internal/entity"
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"net/http"
)

func (r *V1) createRole(ctx *fiber.Ctx) error {
	req := entity.Role{}

	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - create role")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}
	userID := ctx.Get("user_id")

	req.CreatedBy, req.UpdatedBy = userID, userID

	res, err := r.userCase.RolesService.Create(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - register user")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}

	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) getRoleList(ctx *fiber.Ctx) error {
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

	res, err := r.userCase.RolesService.GetList(ctx.UserContext(), entity.GetListFilter{})
	if err != nil {
		r.log.Error(err, "http - v1 - get role list")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) getRole(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	res, err := r.userCase.RolesService.GetSingle(ctx.UserContext(), entity.RolePK{
		ID: id,
	})
	if err != nil {
		r.log.Error(err, "http - v1 - get role")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) updateRole(ctx *fiber.Ctx) error {
	req := entity.UpdateRole{}

	req.ID = ctx.Params("id")
	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - create role")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}
	userID := ctx.Get("user_id")

	req.UpdatedBy = userID

	res, err := r.userCase.RolesService.Update(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - update role")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) updateRoleField(ctx *fiber.Ctx) error {
	req := entity.UpdateFieldRequest{}
	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - update role field")
		return r.HandleErrorResponse(ctx, http.StatusBadRequest, "internal server error", err)
	}
	userID := ctx.Get("user_id")

	req.Items = append(req.Items, entity.UpdateFieldItem{
		Column: "updated_by",
		Value:  userID,
	})

	res, err := r.userCase.RolesService.UpdateField(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - update role field")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) deleteRole(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := r.userCase.RolesService.Delete(ctx.UserContext(), entity.RolePK{ID: id})
	if err != nil {
		r.log.Error(err, "http - v1 - delete role")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, nil)
}

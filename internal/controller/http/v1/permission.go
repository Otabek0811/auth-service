package v1

import (
	"GolandProjects/auth-service/internal/entity"
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"net/http"
)

func (r *V1) createPermission(ctx *fiber.Ctx) error {
	req := entity.Permission{}

	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - create permission - unmarshal error")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}

	userID := ctx.Get("user_id")

	req.UpdatedBy = userID
	req.CreatedBy = userID

	res, err := r.userCase.PermissionsService.Create(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - create permission - service error")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}

	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) getPermissionList(ctx *fiber.Ctx) error {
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

	res, err := r.userCase.PermissionsService.GetList(ctx.UserContext(), entity.GetListFilter{})
	if err != nil {
		r.log.Error(err, "http - v1 - get permission list")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) getPermission(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	res, err := r.userCase.PermissionsService.GetSingle(ctx.UserContext(), entity.PermissionPK{
		ID: id,
	})
	if err != nil {
		r.log.Error(err, "http - v1 - get permission")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) updatePermission(ctx *fiber.Ctx) error {
	req := entity.UpdatePermission{}

	req.ID = ctx.Params("id")
	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - create permission")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}

	userID := ctx.Get("user_id")

	req.UpdatedBy = userID

	res, err := r.userCase.PermissionsService.Update(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - register user")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) updatePermissionField(ctx *fiber.Ctx) error {
	req := entity.UpdateFieldRequest{}
	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - update permission field")
		return r.HandleErrorResponse(ctx, http.StatusBadRequest, "internal server error", err)
	}
	userID := ctx.Get("user_id")

	req.Items = append(req.Items, entity.UpdateFieldItem{
		Column: "updated_by",
		Value:  userID,
	})

	res, err := r.userCase.PermissionsService.UpdateField(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - update permission field")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) deletePermission(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := r.userCase.PermissionsService.Delete(ctx.UserContext(), entity.PermissionPK{ID: id})
	if err != nil {
		r.log.Error(err, "http - v1 - delete permission")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, nil)
}

func (r *V1) addRolePermission(ctx *fiber.Ctx) error {
	req := entity.RolePermission{}

	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - add role permission")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}

	userID := ctx.Get("user_id")

	req.UpdatedBy = userID
	req.CreatedBy = userID

	res, err := r.userCase.PermissionsService.AddRolePermission(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - add role permission")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) deleteRolePermission(ctx *fiber.Ctx) error {
	req := ctx.Params("id")
	err := r.userCase.PermissionsService.DeleteRolePermission(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - delete role permission")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, nil)
}

func (r *V1) addUserPermission(ctx *fiber.Ctx) error {
	req := entity.UserPermission{}

	err := json.Unmarshal(ctx.Body(), &req)
	if err != nil {
		r.log.Error(err, "http - v1 - add user permission")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "invalid payload", err)
	}

	userID := ctx.Get("user_id")

	req.UpdatedBy = userID
	req.CreatedBy = userID

	res, err := r.userCase.PermissionsService.AddUserPermission(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - add user permission")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, res)
}

func (r *V1) deleteUserPermission(ctx *fiber.Ctx) error {
	req := ctx.Params("id")
	err := r.userCase.PermissionsService.DeleteUserPermission(ctx.UserContext(), req)
	if err != nil {
		r.log.Error(err, "http - v1 - delete user permission")
		return r.HandleErrorResponse(ctx, http.StatusInternalServerError, "internal server error", err)
	}
	return r.HandleSuccessResponse(ctx, http.StatusOK, nil)
}

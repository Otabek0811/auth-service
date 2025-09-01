package permission

import (
	"GolandProjects/auth-service/internal/entity"
	"GolandProjects/auth-service/internal/repo"
	"GolandProjects/auth-service/pkg/postgres"
	"context"
	"github.com/google/uuid"
)

const _defaultEntityCap = 64

// PermissionsRepo -.
type PermissionsRepo struct {
	pg *postgres.Postgres
}

// New -.
func New(pg *postgres.Postgres) *PermissionsRepo {
	return &PermissionsRepo{pg: pg}
}

func (r *PermissionsRepo) Create(ctx context.Context, req entity.Permission) (res entity.PermissionPK, err error) {
	query, args, err := r.pg.Builder.Insert("permissions").
		Columns(`
				id, 
				name, 
				description, 
				path,
				method,
				status, 
				created_by, 
				updated_by`).
		Values(req.ID, req.Name, req.Description, req.Path, req.Method, req.Status, req.CreatedBy, req.UpdatedBy).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}

	return entity.PermissionPK{
		ID: req.ID,
	}, nil
}

func (r *PermissionsRepo) GetList(ctx context.Context, req entity.GetListFilter) (res entity.GetPermissions, err error) {
	permissions := make([]entity.Permission, 0, _defaultEntityCap)
	queryBuilder := r.pg.Builder.
		Select(`
				id, 
				name, 
				description,
				path,
				method,
				status,
				created_at, 
				created_by, 
				updated_at,
				updated_by`,
		).From("permissions")

	queryBuilder, where := repo.PrepareGetListQuery(queryBuilder, req)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return res, err
	}

	rows, err := r.pg.Pool.Query(ctx, query, args...)
	if err != nil {
		return res, err
	}
	defer rows.Close()

	for rows.Next() {
		var item entity.Permission
		err = rows.Scan(&item.ID, &item.Name, &item.Description, &item.Path, &item.Method, &item.Status, &item.CreatedAt, &item.CreatedBy, &item.UpdatedAt, &item.UpdatedBy)
		if err != nil {
			return res, err
		}

		permissions = append(permissions, item)
	}

	countQuery, args, err := r.pg.Builder.Select("COUNT(1)").From("permissions").Where(where).ToSql()
	if err != nil {
		return res, err
	}

	err = r.pg.Pool.QueryRow(ctx, countQuery, args...).Scan(&res.Count)
	if err != nil {
		return res, err
	}

	res.Permissions = permissions

	return res, nil
}

func (r *PermissionsRepo) GetSingle(ctx context.Context, req entity.PermissionPK) (res entity.Permission, err error) {

	queryBuilder := r.pg.Builder.
		Select(`
				id, 
				name, 
				description, 
				path,
				method,
				status,
				created_at, 
				created_by, 
				updated_at,
				updated_by`,
		).
		From("permissions").
		Where("id = ?", req.ID)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return res, err
	}

	err = r.pg.Pool.QueryRow(ctx, query, args...).
		Scan(&res.ID, &res.Name, &res.Description, &res.Path, &res.Method, &res.Status, &res.CreatedAt, &res.CreatedBy, &res.UpdatedAt, &res.UpdatedBy)
	if err != nil {
		return res, err
	}

	return res, nil
}

func (r *PermissionsRepo) Update(ctx context.Context, req entity.UpdatePermission) (res entity.PermissionPK, err error) {
	mp := map[string]interface{}{
		"id":          req.ID,
		"name":        req.Name,
		"description": req.Description,
		"path":        req.Path,
		"method":      req.Method,
		"status":      req.Status,
		"updated_by":  req.UpdatedBy,
		"updated_at":  "now()",
	}

	query, args, err := r.pg.Builder.Update("permissions").SetMap(mp).Where("id = ?", req.ID).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}

	return entity.PermissionPK{
		ID: req.ID,
	}, nil
}

func (r *PermissionsRepo) Delete(ctx context.Context, req entity.PermissionPK) error {
	query, args, err := r.pg.Builder.Delete("permissions").Where("id = ?", req.ID).ToSql()
	if err != nil {
		return err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *PermissionsRepo) UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error) {
	mp := map[string]interface{}{}
	response := entity.RowsEffected{}

	for _, item := range req.Items {
		mp[item.Column] = item.Value
	}

	query, args, err := r.pg.Builder.Update("permissions").SetMap(mp).Where(repo.PrepareFilter(req.Filter)).ToSql()
	if err != nil {
		return response, err
	}

	n, err := r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return response, err
	}

	response.RowsEffected = int(n.RowsAffected())

	return response, nil
}

func (r *PermissionsRepo) AddRolePermission(ctx context.Context, req entity.RolePermission) (string, error) {
	query, args, err := r.pg.Builder.Insert("role_permissions").
		Columns(`
				id, 
				role_id, 
				permission_id, 
				created_by, 
				updated_by`).
		Values(req.ID, req.RoleID, req.PermID, req.CreatedBy, req.UpdatedBy).ToSql()
	if err != nil {
		return "", err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return "", err
	}
	return req.ID, nil
}

func (r *PermissionsRepo) BatchAddRolePermissions(ctx context.Context, reqs []entity.RolePermission) error {
	if len(reqs) == 0 {
		return nil
	}

	builder := r.pg.Builder.Insert("role_permissions").
		Columns("id", "role_id", "permission_id", "created_by", "updated_by")

	for _, req := range reqs {
		builder = builder.Values(uuid.NewString(), req.RoleID, req.PermID, req.CreatedBy, req.UpdatedBy)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	return err
}

func (r *PermissionsRepo) DeleteRolePermission(ctx context.Context, req string) error {
	query, args, err := r.pg.Builder.Delete("role_permissions").Where("id = ?", req).ToSql()
	if err != nil {
		return err
	}
	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	return nil
}

func (r *PermissionsRepo) AddUserPermission(ctx context.Context, req entity.UserPermission) (string, error) {
	query, args, err := r.pg.Builder.Insert("user_permissions").
		Columns(`
				id, 
				role_id, 
				permission_id, 
				created_by, 
				updated_by`).
		Values(req.ID, req.UserID, req.PermID, req.CreatedBy, req.UpdatedBy).ToSql()
	if err != nil {
		return "", err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return "", err
	}
	return req.ID, nil
}

func (r *PermissionsRepo) BatchAddUserPermissions(ctx context.Context, reqs []entity.UserPermission) error {
	if len(reqs) == 0 {
		return nil
	}

	builder := r.pg.Builder.Insert("user_permissions").
		Columns("id", "user_id", "permission_id", "created_by", "updated_by")

	for _, req := range reqs {
		builder = builder.Values(uuid.NewString(), req.UserID, req.PermID, req.CreatedBy, req.UpdatedBy)
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	return err
}

func (r *PermissionsRepo) DeleteUserPermission(ctx context.Context, req string) error {
	query, args, err := r.pg.Builder.Delete("user_permissions").Where("id = ?", req).ToSql()
	if err != nil {
		return err
	}
	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	return nil
}

func (r *PermissionsRepo) HasPermission(ctx context.Context, req entity.CheckPermission) (bool, error) {
	var exists bool

	query := `
		SELECT EXISTS (
			SELECT 1 
			FROM user_permissions u
			JOIN permissions p ON p.id = u.permission_id
			WHERE u.user_id = $1 AND p.name = $2
		)
		OR EXISTS (
			SELECT 1 
			FROM role_permissions r
			JOIN permissions p ON p.id = r.permission_id
			WHERE r.role_id = $3 AND p.name = $4
		);
	`

	err := r.pg.Pool.QueryRow(ctx, query, req.UserID, req.PermName, req.RoleID, req.PermName).
		Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

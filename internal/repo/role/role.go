package role

import (
	"GolandProjects/auth-service/internal/entity"
	"GolandProjects/auth-service/internal/repo"
	"GolandProjects/auth-service/pkg/postgres"
	"context"
)

const _defaultEntityCap = 64

// RolesRepo -.
type RolesRepo struct {
	pg *postgres.Postgres
}

// New -.
func New(pg *postgres.Postgres) *RolesRepo {
	return &RolesRepo{pg: pg}
}

func (r *RolesRepo) Create(ctx context.Context, req entity.Role) (res entity.RolePK, err error) {
	query, args, err := r.pg.Builder.Insert("roles").
		Columns(`
				id, 
				name, 
				description, 
				status, 
				created_by, 
				updated_by`).
		Values(req.ID, req.Name, req.Description, req.Status, req.CreatedBy, req.UpdatedBy).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}
	return entity.RolePK{
		ID: req.ID,
	}, nil
}

func (r *RolesRepo) GetList(ctx context.Context, req entity.GetListFilter) (res entity.GetRoles, err error) {
	roles := make([]entity.Role, 0, _defaultEntityCap)
	queryBuilder := r.pg.Builder.
		Select(`
				id, 
				name, 
				description,
				status,
				created_at, 
				created_by, 
				updated_at,
				updated_by`,
		).From("roles")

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
		var item entity.Role
		err = rows.Scan(&item.ID, &item.Name, &item.Description, &item.Status, &item.CreatedAt, &item.CreatedBy, &item.UpdatedAt, &item.UpdatedBy)
		if err != nil {
			return res, err
		}

		roles = append(roles, item)
	}

	countQuery, args, err := r.pg.Builder.Select("COUNT(1)").From("roles").Where(where).ToSql()
	if err != nil {
		return res, err
	}

	err = r.pg.Pool.QueryRow(ctx, countQuery, args...).Scan(&res.Count)
	if err != nil {
		return res, err
	}

	res.Roles = roles

	return res, nil
}

func (r *RolesRepo) GetSingle(ctx context.Context, req entity.RolePK) (res entity.Role, err error) {

	queryBuilder := r.pg.Builder.
		Select(`
				id, 
				name, 
				description, 
				status,
				created_at, 
				created_by, 
				updated_at,
				updated_by`,
		).
		From("roles").
		Where("id = ?", req.ID)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return res, err
	}

	err = r.pg.Pool.QueryRow(ctx, query, args...).
		Scan(&res.ID, &res.Name, &res.Description, &res.Status, &res.CreatedAt, &res.CreatedBy, &res.UpdatedAt, &res.UpdatedBy)
	if err != nil {
		return res, err
	}

	return res, nil
}

func (r *RolesRepo) Update(ctx context.Context, req entity.UpdateRole) (res entity.RolePK, err error) {
	mp := map[string]interface{}{
		"id":          req.ID,
		"name":        req.Name,
		"description": req.Description,
		"status":      req.Status,
		"updated_by":  req.UpdatedBy,
		"updated_at":  "now()",
	}

	query, args, err := r.pg.Builder.Update("roles").SetMap(mp).Where("id = ?", req.ID).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}

	return entity.RolePK{
		ID: req.ID,
	}, nil
}

func (r *RolesRepo) Delete(ctx context.Context, req entity.RolePK) error {
	query, args, err := r.pg.Builder.Delete("roles").Where("id = ?", req.ID).ToSql()
	if err != nil {
		return err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *RolesRepo) UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error) {
	mp := map[string]interface{}{}
	response := entity.RowsEffected{}

	for _, item := range req.Items {
		mp[item.Column] = item.Value
	}

	query, args, err := r.pg.Builder.Update("roles").SetMap(mp).Where(repo.PrepareFilter(req.Filter)).ToSql()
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

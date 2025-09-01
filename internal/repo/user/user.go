package user

import (
	"GolandProjects/auth-service/internal/entity"
	"GolandProjects/auth-service/internal/repo"
	"GolandProjects/auth-service/pkg/postgres"
	"context"
	"fmt"
)

const _defaultEntityCap = 64

// UsersRepo -.
type UsersRepo struct {
	*postgres.Postgres
}

// New -.
func New(pg *postgres.Postgres) *UsersRepo {
	return &UsersRepo{pg}
}

func (r *UsersRepo) Create(ctx context.Context, req entity.User) (res entity.UserPK, err error) {
	query, args, err := r.Builder.Insert("users").
		Columns(`
				id,
				name,
			    username,
				phone_number,
				email,
				password,
				address,
				image,
				status,
				role_id,
				created_by,
				updated_by
	`).
		Values(
			req.ID,
			req.Name,
			req.Username,
			req.PhoneNumber,
			req.Email,
			req.Password,
			req.Address,
			req.Image,
			req.Status,
			req.Role.ID,
			req.CreatedBy,
			req.UpdatedBy,
		).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}
	res.ID = req.ID
	return res, nil
}

func (r *UsersRepo) GetList(ctx context.Context, req entity.GetListFilter) (res entity.GetUsers, err error) {
	queryBuilder := r.Builder.
		Select(`
				u.id,
				u.name,
				u.phone_number,
                u.username,
				u.email,
				u.password,
				u.address,
				u.image,
				u.status,
				u.created_at,
				u.created_by,
				u.updated_at,
				u.updated_by,
				r.id as role_id,
				r.name as role_name	,
				r.description as role_description,
				r.status as role_status,
				r.created_at as role_created_at,
				r.created_by as role_created_by,
				r.updated_at as role_updated_at,
				r.updated_by as role_updated_by
				`).
		From("users as u").
		LeftJoin("roles as r on u.role_id = r.id")

	queryBuilder, where := repo.PrepareGetListQuery(queryBuilder, req)
	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return res, fmt.Errorf("UsersRepo - GetUsers - r.Builder: %w", err)
	}

	rows, err := r.Pool.Query(ctx, query, args...)
	if err != nil {
		return res, fmt.Errorf("UsersRepo - GetUsers - r.Pool.Query: %w", err)
	}
	defer rows.Close()

	entities := make([]entity.User, 0, _defaultEntityCap)

	for rows.Next() {
		e := entity.User{}

		err = rows.Scan(
			&e.ID,
			&e.Name,
			&e.PhoneNumber,
			&e.Username,
			&e.Email,
			&e.Password,
			&e.Address,
			&e.Image,
			&e.Status,
			&e.CreatedAt,
			&e.CreatedBy,
			&e.UpdatedAt,
			&e.UpdatedBy,
			&e.Role.ID,
			&e.Role.Name,
			&e.Role.Description,
			&e.Role.Status,
			&e.Role.CreatedAt,
			&e.Role.CreatedBy,
			&e.Role.UpdatedAt,
			&e.Role.UpdatedBy,
		)
		if err != nil {
			return res, fmt.Errorf("UsersRepo - GetUsers - rows.Scan: %w", err)
		}

		entities = append(entities, e)
	}
	if err = rows.Err(); err != nil {
		return res, fmt.Errorf("UsersRepo - GetUsers - rows.Err: %w", err)
	}

	countQuery, args, err := r.Builder.Select("COUNT(1)").From("users").Where(where).ToSql()
	if err != nil {
		return res, fmt.Errorf("UsersRepo - GetUsers - count r.Builder: %w", err)
	}

	err = r.Pool.QueryRow(ctx, countQuery, args...).Scan(&res.Count)
	if err != nil {
		return res, fmt.Errorf("UsersRepo - GetUsers - count Pool.QueryRow: %w", err)
	}

	res.Users = entities

	return res, nil
}

func (r *UsersRepo) Activate(ctx context.Context, req entity.ActivationModel) (res entity.UserPK, err error) {
	mp := map[string]interface{}{
		"id":         req.ID,
		"status":     req.Status,
		"updated_at": "now()",
		"updated_by": req.UpdatedBy,
	}

	query, args, err := r.Builder.Update("users").SetMap(mp).Where("id = ?", req.ID).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}

	return entity.UserPK{
		ID: req.ID,
	}, nil
}

func (r *UsersRepo) DeActivate(ctx context.Context, req entity.ActivationModel) (res entity.UserPK, err error) {
	mp := map[string]interface{}{
		"id":         req.ID,
		"status":     req.Status,
		"updated_at": "now()",
		"updated_by": req.UpdatedBy,
	}

	query, args, err := r.Builder.Update("users").SetMap(mp).Where("id = ?", req.ID).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}

	return entity.UserPK{
		ID: req.ID,
	}, nil
}

func (r *UsersRepo) GetSingle(ctx context.Context, req entity.UserPK) (entity.User, error) {
	e := entity.User{}

	queryBuilder := r.Builder.
		Select(`
				u.id,
				u.name,
				u.phone_number,
                u.username,
				u.email,
				u.password,
				u.address,
				u.image,
				u.status,
				u.created_at,
				u.created_by,
				u.updated_at,
				u.updated_by,
				r.id as role_id,
				r.name as role_name	,
				r.description as role_description,
				r.status as role_status,
				r.created_at as role_created_at,
				r.created_by as role_created_by,
				r.updated_at as role_updated_at,
				r.updated_by as role_updated_by
		`).
		From("users as u").
		LeftJoin("roles as r on u.role_id = r.id").
		Where("u.id = ?", req.ID)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return entity.User{}, err
	}

	err = r.Pool.QueryRow(ctx, query, args...).
		Scan(
			&e.ID,
			&e.Name,
			&e.PhoneNumber,
			&e.Username,
			&e.Email,
			&e.Password,
			&e.Address,
			&e.Image,
			&e.Status,
			&e.CreatedAt,
			&e.CreatedBy,
			&e.UpdatedAt,
			&e.UpdatedBy,
			&e.Role.ID,
			&e.Role.Name,
			&e.Role.Description,
			&e.Role.Status,
			&e.Role.CreatedAt,
			&e.Role.CreatedBy,
			&e.Role.UpdatedAt,
			&e.Role.UpdatedBy,
		)
	if err != nil {
		return entity.User{}, err
	}

	return e, nil
}

func (r *UsersRepo) GetByUsername(ctx context.Context, login string) (entity.User, error) {
	e := entity.User{}

	queryBuilder := r.Builder.
		Select(`
				u.id,
				u.name,
				u.phone_number,
                u.username,
				u.email,
				u.password,
				u.address,
				u.image,
				u.status,
				u.created_at,
				u.created_by,
				u.updated_at,
				u.updated_by,
				r.id as role_id,
				r.name as role_name	,
				r.description as role_description,
				r.status as role_status,
				r.created_at as role_created_at,
				r.created_by as role_created_by,
				r.updated_at as role_updated_at,
				r.updated_by as role_updated_by
		`).
		From("users as u").
		LeftJoin("roles as r on u.role_id = r.id").
		Where("u.username = ? or u.email = ?", login, login)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return entity.User{}, err
	}

	err = r.Pool.QueryRow(ctx, query, args...).
		Scan(
			&e.ID,
			&e.Name,
			&e.PhoneNumber,
			&e.Username,
			&e.Email,
			&e.Password,
			&e.Address,
			&e.Image,
			&e.Status,
			&e.CreatedAt,
			&e.CreatedBy,
			&e.UpdatedAt,
			&e.UpdatedBy,
			&e.Role.ID,
			&e.Role.Name,
			&e.Role.Description,
			&e.Role.Status,
			&e.Role.CreatedAt,
			&e.Role.CreatedBy,
			&e.Role.UpdatedAt,
			&e.Role.UpdatedBy,
		)
	if err != nil {
		return entity.User{}, err
	}

	return e, nil
}

func (r *UsersRepo) Update(ctx context.Context, req entity.UpdateUser) (res entity.UserPK, err error) {
	mp := map[string]interface{}{
		"name":         req.Name,
		"phone_number": req.PhoneNumber,
		"address":      req.Address,
		"image":        req.Image,
		"status":       req.Status,
		"role_id":      req.Role.ID,
		"updated_by":   req.UpdatedBy,
		"updated_at":   "now()",
	}

	query, args, err := r.Builder.Update("users").SetMap(mp).Where("id = ?", req.ID).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}

	return entity.UserPK{
		ID: req.ID,
	}, nil
}

func (r *UsersRepo) UpdateLogin(ctx context.Context, req entity.UserLogin) (res entity.UserPK, err error) {
	mp := map[string]interface{}{
		"username":   req.Username,
		"password":   req.Password,
		"email":      req.Email,
		"updated_by": req.UpdatedBy,
		"updated_at": "now()",
	}

	query, args, err := r.Builder.Update("users").SetMap(mp).Where("id = ?", req.ID).ToSql()
	if err != nil {
		return res, err
	}

	_, err = r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return res, err
	}

	return entity.UserPK{
		ID: req.ID,
	}, nil
}

func (r *UsersRepo) Delete(ctx context.Context, req entity.UserPK) error {
	query, args, err := r.Builder.Delete("users").Where("id = ?", req.ID).ToSql()
	if err != nil {
		return err
	}

	_, err = r.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *UsersRepo) CheckLogin(ctx context.Context, req entity.UserLogin) (bool, error) {
	var count int
	countQuery, args, err := r.Builder.
		Select("COUNT(1)").
		From("users").
		Where("username = ? OR email = ?", req.Username, req.Email).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("UsersRepo - CheckLogin - build query: %w", err)
	}

	err = r.Pool.QueryRow(ctx, countQuery, args...).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("UsersRepo - CheckLogin - query: %w", err)
	}

	return count > 0, nil
}

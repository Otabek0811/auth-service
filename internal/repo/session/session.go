package session

import (
	"GolandProjects/auth-service/internal/entity"
	"GolandProjects/auth-service/internal/repo"
	"GolandProjects/auth-service/pkg/postgres"
	"context"
	"database/sql"
)

type SessionsRepo struct {
	pg *postgres.Postgres
}

// New -.
func New(pg *postgres.Postgres) *SessionsRepo {
	return &SessionsRepo{
		pg: pg,
	}
}

func (r *SessionsRepo) Create(ctx context.Context, req entity.Session) (entity.SessionPK, error) {

	deactivateQuery, deactivateArgs, err := r.pg.Builder.
		Update("sessions").
		Set("is_active", false).
		Where("user_id = ? AND is_active = true", req.UserID).
		ToSql()
	if err != nil {
		return entity.SessionPK{}, err
	}

	_, err = r.pg.Pool.Exec(ctx, deactivateQuery, deactivateArgs...)
	if err != nil {
		return entity.SessionPK{}, err
	}

	query, args, err := r.pg.Builder.Insert("sessions").
		Columns(`id, user_id, ip_address, user_agent, is_active, last_active_at, expires_at, platform, created_by, updated_by`).
		Values(req.ID, req.UserID, req.IPAddress, req.UserAgent, req.IsActive, req.LastActiveAt, req.ExpiresAt, req.Platform, req.CreatedBy, req.UpdatedBy).ToSql()
	if err != nil {
		return entity.SessionPK{}, err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return entity.SessionPK{}, err
	}

	return entity.SessionPK{ID: req.ID}, nil
}

func (r *SessionsRepo) GetSingle(ctx context.Context, req entity.SessionPK) (entity.Session, error) {
	response := entity.Session{}
	var (
		expiresAt, lastActiveAt sql.NullTime
	)

	queryBuilder := r.pg.Builder.
		Select(`id, user_id, ip_address, user_agent, is_active, expires_at, last_active_at, platform, created_at, created_by, updated_at, updated_by`).
		From("sessions").Where("id = ?", req.ID)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return entity.Session{}, err
	}

	err = r.pg.Pool.QueryRow(ctx, query, args...).
		Scan(&response.ID, &response.UserID, &response.IPAddress, &response.UserAgent,
			&response.IsActive, &expiresAt, &lastActiveAt, &response.Platform, &response.CreatedAt, &response.CreatedBy, &response.UpdatedAt, &response.UpdatedBy)
	if err != nil {
		return entity.Session{}, err
	}
	if expiresAt.Valid {
		response.ExpiresAt = expiresAt.Time
	}

	if lastActiveAt.Valid {
		response.LastActiveAt = lastActiveAt.Time
	}

	return response, nil
}

func (r *SessionsRepo) GetList(ctx context.Context, req entity.GetListFilter) (entity.SessionList, error) {
	var (
		response = entity.SessionList{}
	)

	queryBuilder := r.pg.Builder.
		Select(`id, user_id, ip_address, user_agent, is_active, expires_at, last_active_at, platform, created_at, created_by, updated_at, updated_by`).
		From("sessions")

	queryBuilder, where := repo.PrepareGetListQuery(queryBuilder, req)
	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return response, err
	}

	rows, err := r.pg.Pool.Query(ctx, query, args...)
	if err != nil {
		return response, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			expiresAt, lastActiveAt sql.NullTime
			item                    entity.Session
		)
		err = rows.Scan(&item.ID, &item.UserID, &item.IPAddress, &item.UserAgent,
			&item.IsActive, &expiresAt, &lastActiveAt, &item.Platform, &item.CreatedAt, &item.CreatedBy, &item.UpdatedAt, &item.UpdatedBy)
		if err != nil {
			return response, err
		}

		if expiresAt.Valid {
			item.ExpiresAt = expiresAt.Time
		}

		if lastActiveAt.Valid {
			item.LastActiveAt = lastActiveAt.Time
		}

		response.Items = append(response.Items, item)
	}

	countQuery, args, err := r.pg.Builder.Select("COUNT(1)").From("sessions").Where(where).ToSql()
	if err != nil {
		return response, err
	}

	err = r.pg.Pool.QueryRow(ctx, countQuery, args...).Scan(&response.Count)
	if err != nil {
		return response, err
	}

	return response, nil
}

func (r *SessionsRepo) Update(ctx context.Context, req entity.Session) (entity.Session, error) {
	mp := map[string]interface{}{
		"ip_address":     req.IPAddress,
		"is_active":      req.IsActive,
		"last_active_at": "now()",
		"updated_by":     req.UpdatedBy,
		"updated_at":     "now()",
	}

	query, args, err := r.pg.Builder.Update("sessions").SetMap(mp).Where("id = ?", req.ID).ToSql()
	if err != nil {
		return entity.Session{}, err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return entity.Session{}, err
	}

	return req, nil
}

func (r *SessionsRepo) Delete(ctx context.Context, req entity.SessionPK) error {
	query, args, err := r.pg.Builder.Delete("sessions").Where("id = ?", req.ID).ToSql()
	if err != nil {
		return err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *SessionsRepo) UpdateField(ctx context.Context, req entity.UpdateFieldRequest) (entity.RowsEffected, error) {
	mp := map[string]interface{}{}
	response := entity.RowsEffected{}

	for _, item := range req.Items {
		mp[item.Column] = item.Value
	}

	query, args, err := r.pg.Builder.Update("sessions").SetMap(mp).Where(repo.PrepareFilter(req.Filter)).ToSql()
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

func (r *SessionsRepo) DeactivateSession(ctx context.Context, req entity.DeactivateSession) error {
	mp := map[string]interface{}{
		"is_active":      false,
		"last_active_at": "now()",
		"updated_by":     req.UpdatedBy,
		"updated_at":     "now()",
	}

	query, args, err := r.pg.Builder.Update("sessions").SetMap(mp).Where("id = ?", req.ID).ToSql()
	if err != nil {
		return err
	}

	_, err = r.pg.Pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

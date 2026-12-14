package postgres

import (
	"context"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tahminator/fin/internal/domain"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

const findUserByEmail = `
SELECT
    u.id,
    u.email,
    u.google_sub,
    u.name,
    u.is_admin,
    u.terms_accepted_at,
    u.created_at
FROM users AS u
WHERE lower(u.email) = lower($1);
`

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	return r.findOne(ctx, findUserByEmail, email)
}

const findUserByID = `
SELECT
    u.id,
    u.email,
    u.google_sub,
    u.name,
    u.is_admin,
    u.terms_accepted_at,
    u.created_at
FROM users AS u
WHERE u.id = $1;
`

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return r.findOne(ctx, findUserByID, id)
}

const upsertUser = `
INSERT INTO users (email)
VALUES ($1)
ON CONFLICT ((lower(email))) DO UPDATE
SET email = EXCLUDED.email
RETURNING
    id,
    email,
    google_sub,
    name,
    is_admin,
    terms_accepted_at,
    created_at;
`

func (r *UserRepository) Upsert(ctx context.Context, email string) (domain.User, error) {
	return r.findOne(ctx, upsertUser, email)
}

const setUserGoogleSub = `
UPDATE users
SET google_sub = $2,
    name       = COALESCE($3, name)
WHERE id = $1;
`

func (r *UserRepository) SetGoogleSub(ctx context.Context, id uuid.UUID, googleSub string, name *string) error {
	tag, err := r.pool.Exec(ctx, setUserGoogleSub, id, googleSub, name)
	if err != nil {
		return fmt.Errorf("set google sub: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}

const countUsers = `
SELECT COUNT(*) AS count
FROM users;
`

func (r *UserRepository) Count(ctx context.Context) (int, error) {
	return count(ctx, r.pool, countUsers)
}

const countAdmins = `
SELECT COUNT(*) AS count
FROM users AS u
WHERE u.is_admin;
`

func (r *UserRepository) CountAdmins(ctx context.Context) (int, error) {
	return count(ctx, r.pool, countAdmins)
}

const listUserOverviews = `
SELECT
    u.id,
    u.email,
    u.google_sub,
    u.name,
    u.is_admin,
    u.terms_accepted_at,
    u.created_at,
    u.connections_linked,
    EXISTS (
        SELECT 1
        FROM user_provider_credentials AS c
        WHERE c.user_id = u.id
          AND c.provider = 'plaid'
    ) AS plaid_configured,
    EXISTS (
        SELECT 1
        FROM user_provider_credentials AS c
        WHERE c.user_id = u.id
          AND c.provider = 'alpaca'
    ) AS alpaca_configured
FROM users AS u
ORDER BY lower(u.email), u.id
LIMIT $1
OFFSET $2;
`

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]domain.UserOverview, int, error) {
	rows, err := r.pool.Query(ctx, listUserOverviews, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("query users: %w", err)
	}

	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.UserOverview])
	if err != nil {
		return nil, 0, fmt.Errorf("collect users: %w", err)
	}

	total, err := count(ctx, r.pool, countUsers)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

const createUser = `
INSERT INTO users (
    email,
    is_admin
)
VALUES ($1, $2)
RETURNING
    id,
    email,
    google_sub,
    name,
    is_admin,
    terms_accepted_at,
    created_at,
    connections_linked,
    false AS plaid_configured,
    false AS alpaca_configured;
`

func (r *UserRepository) Create(ctx context.Context, email string, isAdmin bool) (domain.UserOverview, error) {
	return r.findOverview(ctx, createUser, email, isAdmin)
}

const updateUser = `
WITH updated AS (
    UPDATE users
    SET email              = $2,
        is_admin           = $3,
        connections_linked = COALESCE($4, connections_linked)
    WHERE id = $1
    RETURNING
        id,
        email,
        google_sub,
        name,
        is_admin,
        terms_accepted_at,
        created_at,
        connections_linked
)
SELECT
    u.id,
    u.email,
    u.google_sub,
    u.name,
    u.is_admin,
    u.terms_accepted_at,
    u.created_at,
    u.connections_linked,
    EXISTS (
        SELECT 1
        FROM user_provider_credentials AS c
        WHERE c.user_id = u.id
          AND c.provider = 'plaid'
    ) AS plaid_configured,
    EXISTS (
        SELECT 1
        FROM user_provider_credentials AS c
        WHERE c.user_id = u.id
          AND c.provider = 'alpaca'
    ) AS alpaca_configured
FROM updated AS u;
`

func (r *UserRepository) Update(ctx context.Context, id uuid.UUID, input domain.UserUpdate) (domain.UserOverview, error) {
	return r.findOverview(ctx, updateUser, id, input.Email, input.IsAdmin, input.ConnectionsLinked)
}

const deleteUser = `
WITH user_connections AS (
    SELECT c.id::text AS key
    FROM connections AS c
    WHERE c.user_id = $1
),
user_securities AS (
    SELECT h.security_id
    FROM investment_holdings AS h
    WHERE h.user_id = $1
    UNION
    SELECT t.security_id
    FROM investment_transactions AS t
    WHERE t.user_id = $1
      AND t.security_id IS NOT NULL
),
deleted_rate_limits AS (
    DELETE FROM rate_limits AS r
    WHERE r.key = $1::text
       OR r.key IN (SELECT uc.key FROM user_connections AS uc)
),
deleted_securities AS (
    DELETE FROM investment_securities AS s
    WHERE s.id IN (SELECT us.security_id FROM user_securities AS us)
      AND NOT EXISTS (
          SELECT 1
          FROM investment_holdings AS h
          WHERE h.security_id = s.id
            AND h.user_id <> $1
      )
      AND NOT EXISTS (
          SELECT 1
          FROM investment_transactions AS t
          WHERE t.security_id = s.id
            AND t.user_id <> $1
      )
),
deleted_clients AS (
    DELETE FROM oauth_clients AS oc
    WHERE oc.id IN (SELECT g.client_id FROM oauth_grants AS g WHERE g.user_id = $1)
      AND NOT EXISTS (
          SELECT 1
          FROM oauth_grants AS g
          WHERE g.client_id = oc.id
            AND g.user_id <> $1
      )
      AND NOT EXISTS (
          SELECT 1
          FROM oauth_authorizations AS a
          WHERE a.client_id = oc.id
            AND a.user_id IS DISTINCT FROM $1
      )
),
deleted_user AS (
    DELETE FROM users AS u
    WHERE u.id = $1
    RETURNING u.id
)
SELECT COUNT(*) AS count
FROM deleted_user;
`

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	deleted, err := count(ctx, r.pool, deleteUser, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	if deleted == 0 {
		return domain.ErrNotFound
	}

	return nil
}

const acceptUserTerms = `
UPDATE users
SET terms_accepted_at = now()
WHERE id = $1
RETURNING
    id,
    email,
    google_sub,
    name,
    is_admin,
    terms_accepted_at,
    created_at;
`

func (r *UserRepository) AcceptTerms(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return r.findOne(ctx, acceptUserTerms, id)
}

func (r *UserRepository) findOne(ctx context.Context, query string, args ...any) (domain.User, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.User{}, fmt.Errorf("query user: %w", err)
	}

	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.User])
	if err != nil {
		return domain.User{}, notFound(err)
	}

	return user, nil
}

func (r *UserRepository) findOverview(ctx context.Context, query string, args ...any) (domain.UserOverview, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return domain.UserOverview{}, conflict(fmt.Errorf("query user: %w", err), duplicateEmail)
	}

	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[domain.UserOverview])
	if err != nil {
		return domain.UserOverview{}, conflict(notFound(err), duplicateEmail)
	}

	return user, nil
}

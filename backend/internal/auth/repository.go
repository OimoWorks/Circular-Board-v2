package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidToken = errors.New("invalid or expired token")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindUserByAssociationCodeAndEmail(ctx context.Context, code, email string) (*User, error) {
	const q = `
		SELECT u.id, u.association_id, u.email, u.username,
		       u.password_hash, u.role, u.is_active, u.created_at, u.updated_at
		FROM   users u
		JOIN   associations a ON a.id = u.association_id
		WHERE  a.code = $1
		  AND  u.email = $2
		  AND  u.deleted_at IS NULL
		  AND  a.deleted_at IS NULL
		  AND  a.is_active = true
	`
	var u User
	err := r.db.QueryRow(ctx, q, code, email).Scan(
		&u.ID, &u.AssociationID, &u.Email, &u.Username,
		&u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

func (r *Repository) FindUserByID(ctx context.Context, id uuid.UUID) (*User, error) {
	const q = `
		SELECT id, association_id, email, username,
		       password_hash, role, is_active, created_at, updated_at
		FROM   users
		WHERE  id = $1 AND deleted_at IS NULL
	`
	var u User
	err := r.db.QueryRow(ctx, q, id).Scan(
		&u.ID, &u.AssociationID, &u.Email, &u.Username,
		&u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

// SaveRefreshToken はリフレッシュトークンのハッシュのみをDBに保存する
func (r *Repository) SaveRefreshToken(ctx context.Context, userID uuid.UUID, rawToken string, expiresAt time.Time) error {
	const q = `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`
	_, err := r.db.Exec(ctx, q, userID, hashToken(rawToken), expiresAt)
	return err
}

// FindAndRevokeRefreshToken はトークンを検証し、同時に無効化（使い捨て）する
func (r *Repository) FindAndRevokeRefreshToken(ctx context.Context, rawToken string) (*uuid.UUID, error) {
	const q = `
		UPDATE refresh_tokens
		SET    revoked_at = NOW()
		WHERE  token_hash = $1
		  AND  revoked_at IS NULL
		  AND  expires_at > NOW()
		RETURNING user_id
	`
	var userID uuid.UUID
	err := r.db.QueryRow(ctx, q, hashToken(rawToken)).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}
	return &userID, nil
}

func (r *Repository) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	const q = `UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`
	_, err := r.db.Exec(ctx, q, userID)
	return err
}

func hashToken(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

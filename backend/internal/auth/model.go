package auth

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type User struct {
	ID            uuid.UUID
	AssociationID uuid.UUID
	Email         string
	Username      string
	PasswordHash  string
	Role          Role
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// --- Request / Response DTOs ---

type LoginRequest struct {
	AssociationCode string `json:"association_code"`
	Email           string `json:"email"`
	Password        string `json:"password"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type LoginResponse struct {
	TokenPair
	User UserResponse `json:"user"`
}

type UserResponse struct {
	ID            uuid.UUID `json:"id"`
	AssociationID uuid.UUID `json:"association_id"`
	Email         string    `json:"email"`
	Username      string    `json:"username"`
	Role          Role      `json:"role"`
}

// Claims はアクセストークンに埋め込むペイロード
type Claims struct {
	UserID        uuid.UUID
	AssociationID uuid.UUID
	Role          Role
}

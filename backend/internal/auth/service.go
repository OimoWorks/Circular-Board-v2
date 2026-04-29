package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/oimoworks/circular-board-v2/backend/internal/config"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("account is inactive")
)

type Service struct {
	repo *Repository
	cfg  config.JWTConfig
}

func NewService(repo *Repository, cfg config.JWTConfig) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	user, err := s.repo.FindUserByAssociationCodeAndEmail(ctx, req.AssociationCode, req.Email)
	if errors.Is(err, ErrNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}
	if err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	tokens, err := s.issueTokenPair(ctx, user)
	if err != nil {
		return nil, err
	}
	return &LoginResponse{
		TokenPair: *tokens,
		User:      toUserResponse(user),
	}, nil
}

func (s *Service) Refresh(ctx context.Context, req RefreshRequest) (*TokenPair, error) {
	userID, err := s.repo.FindAndRevokeRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	user, err := s.repo.FindUserByID(ctx, *userID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}
	return s.issueTokenPair(ctx, user)
}

func (s *Service) Logout(ctx context.Context, userID uuid.UUID) error {
	return s.repo.RevokeAllUserTokens(ctx, userID)
}

func (s *Service) GetMe(ctx context.Context, userID uuid.UUID) (*UserResponse, error) {
	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	resp := toUserResponse(user)
	return &resp, nil
}

// ValidateAccessToken はアクセストークンを検証してClaimsを返す
func (s *Service) ValidateAccessToken(tokenStr string) (*Claims, error) {
	type jwtPayload struct {
		UserID        uuid.UUID `json:"user_id"`
		AssociationID uuid.UUID `json:"association_id"`
		Role          Role      `json:"role"`
		jwt.RegisteredClaims
	}

	token, err := jwt.ParseWithClaims(tokenStr, &jwtPayload{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(s.cfg.Secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("invalid access token: %w", err)
	}
	p, ok := token.Claims.(*jwtPayload)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}
	return &Claims{
		UserID:        p.UserID,
		AssociationID: p.AssociationID,
		Role:          p.Role,
	}, nil
}

func (s *Service) issueTokenPair(ctx context.Context, user *User) (*TokenPair, error) {
	now := time.Now()

	type jwtPayload struct {
		UserID        uuid.UUID `json:"user_id"`
		AssociationID uuid.UUID `json:"association_id"`
		Role          Role      `json:"role"`
		jwt.RegisteredClaims
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtPayload{
		UserID:        user.ID,
		AssociationID: user.AssociationID,
		Role:          user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.AccessExpiry)),
		},
	}).SignedString([]byte(s.cfg.Secret))
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	rawRefresh, err := randomToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	if err = s.repo.SaveRefreshToken(ctx, user.ID, rawRefresh, now.Add(s.cfg.RefreshExpiry)); err != nil {
		return nil, fmt.Errorf("save refresh token: %w", err)
	}

	return &TokenPair{AccessToken: accessToken, RefreshToken: rawRefresh}, nil
}

func toUserResponse(u *User) UserResponse {
	return UserResponse{
		ID:            u.ID,
		AssociationID: u.AssociationID,
		Email:         u.Email,
		Username:      u.Username,
		Role:          u.Role,
	}
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

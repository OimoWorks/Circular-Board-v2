package auth

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oimoworks/circular-board-v2/backend/internal/config"
)

// ---- Login ----

func TestService_Login(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "SVC_LOGIN")
	_ = createTestUser(t, db, assocID, "active@svc.test", "correct-pass", RoleMember)
	_ = createInactiveUser(t, db, assocID, "inactive@svc.test", "correct-pass")

	repo := NewRepository(db)
	svc := NewService(repo, testJWTConfig())
	ctx := context.Background()

	t.Run("正しい資格情報でアクセストークンとリフレッシュトークンを返す", func(t *testing.T) {
		resp, err := svc.Login(ctx, LoginRequest{
			AssociationCode: "SVC_LOGIN",
			Email:           "active@svc.test",
			Password:        "correct-pass",
		})
		require.NoError(t, err)
		assert.NotEmpty(t, resp.AccessToken, "アクセストークンが発行されるべき")
		assert.NotEmpty(t, resp.RefreshToken, "リフレッシュトークンが発行されるべき")
		assert.Equal(t, "active@svc.test", resp.User.Email)
		assert.Equal(t, RoleMember, resp.User.Role)
		assert.Equal(t, assocID, resp.User.AssociationID)
		assert.Empty(t, resp.User.ID, "") // IDは空でない
		assert.NotEqual(t, uuid.Nil, resp.User.ID)
	})

	t.Run("パスワード不一致はErrInvalidCredentialsを返す", func(t *testing.T) {
		_, err := svc.Login(ctx, LoginRequest{
			AssociationCode: "SVC_LOGIN",
			Email:           "active@svc.test",
			Password:        "wrong-password",
		})
		assert.ErrorIs(t, err, ErrInvalidCredentials)
	})

	t.Run("存在しないユーザーはErrInvalidCredentialsを返す（ユーザー列挙防止）", func(t *testing.T) {
		_, err := svc.Login(ctx, LoginRequest{
			AssociationCode: "SVC_LOGIN",
			Email:           "ghost@nowhere.test",
			Password:        "any-password",
		})
		// ErrNotFound ではなく ErrInvalidCredentials を返すことで
		// ユーザーの存在有無を外部から判別させない
		assert.ErrorIs(t, err, ErrInvalidCredentials)
		assert.NotErrorIs(t, err, ErrNotFound)
	})

	t.Run("無効化ユーザーはErrUserInactiveを返す", func(t *testing.T) {
		_, err := svc.Login(ctx, LoginRequest{
			AssociationCode: "SVC_LOGIN",
			Email:           "inactive@svc.test",
			Password:        "correct-pass",
		})
		assert.ErrorIs(t, err, ErrUserInactive)
	})

	t.Run("存在しない自治会コードはErrInvalidCredentialsを返す", func(t *testing.T) {
		_, err := svc.Login(ctx, LoginRequest{
			AssociationCode: "NONEXISTENT_CODE",
			Email:           "active@svc.test",
			Password:        "correct-pass",
		})
		assert.ErrorIs(t, err, ErrInvalidCredentials)
	})

	t.Run("ログインするたびに異なるリフレッシュトークンが発行される", func(t *testing.T) {
		req := LoginRequest{AssociationCode: "SVC_LOGIN", Email: "active@svc.test", Password: "correct-pass"}
		resp1, err := svc.Login(ctx, req)
		require.NoError(t, err)
		resp2, err := svc.Login(ctx, req)
		require.NoError(t, err)

		assert.NotEqual(t, resp1.RefreshToken, resp2.RefreshToken, "トークンはログインごとに異なるべき")
	})
}

// ---- ValidateAccessToken ----

func TestService_ValidateAccessToken(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "SVC_VALIDATE")
	_ = createTestUser(t, db, assocID, "validate@svc.test", "password", RoleAdmin)

	repo := NewRepository(db)
	cfg := testJWTConfig()
	svc := NewService(repo, cfg)
	ctx := context.Background()

	// 基準トークンを発行
	loginResp, err := svc.Login(ctx, LoginRequest{
		AssociationCode: "SVC_VALIDATE",
		Email:           "validate@svc.test",
		Password:        "password",
	})
	require.NoError(t, err)

	t.Run("有効なアクセストークンでClaimsを取得できる", func(t *testing.T) {
		claims, err := svc.ValidateAccessToken(loginResp.AccessToken)
		require.NoError(t, err)
		assert.Equal(t, RoleAdmin, claims.Role)
		assert.Equal(t, assocID, claims.AssociationID)
		assert.NotEqual(t, uuid.Nil, claims.UserID)
	})

	t.Run("期限切れトークンはエラーを返す", func(t *testing.T) {
		// AccessExpiry を過去にしてトークンを発行
		expiredSvc := NewService(repo, config.JWTConfig{
			Secret:        cfg.Secret,
			AccessExpiry:  -time.Hour, // 発行時点ですでに期限切れ
			RefreshExpiry: 24 * time.Hour,
		})
		expiredResp, err := expiredSvc.Login(ctx, LoginRequest{
			AssociationCode: "SVC_VALIDATE",
			Email:           "validate@svc.test",
			Password:        "password",
		})
		require.NoError(t, err, "トークン発行自体は成功する")

		_, err = svc.ValidateAccessToken(expiredResp.AccessToken)
		assert.Error(t, err, "期限切れトークンは検証エラーになるべき")
	})

	t.Run("異なる秘密鍵で署名されたトークンはエラーを返す", func(t *testing.T) {
		otherSvc := NewService(repo, config.JWTConfig{
			Secret:        "completely-different-secret",
			AccessExpiry:  15 * time.Minute,
			RefreshExpiry: 24 * time.Hour,
		})
		otherResp, err := otherSvc.Login(ctx, LoginRequest{
			AssociationCode: "SVC_VALIDATE",
			Email:           "validate@svc.test",
			Password:        "password",
		})
		require.NoError(t, err)

		_, err = svc.ValidateAccessToken(otherResp.AccessToken)
		assert.Error(t, err, "異なる秘密鍵のトークンは無効であるべき")
	})

	t.Run("ペイロードを改ざんしたトークンはエラーを返す", func(t *testing.T) {
		parts := strings.Split(loginResp.AccessToken, ".")
		require.Len(t, parts, 3, "JWTは3パートからなる")

		// ペイロード部分を別の文字列で置き換え
		tampered := parts[0] + ".eyJ1c2VyX2lkIjoiZmFrZSJ9." + parts[2]
		_, err := svc.ValidateAccessToken(tampered)
		assert.Error(t, err)
	})

	t.Run("空文字はエラーを返す", func(t *testing.T) {
		_, err := svc.ValidateAccessToken("")
		assert.Error(t, err)
	})

	t.Run("不正な形式（3パートでない）はエラーを返す", func(t *testing.T) {
		_, err := svc.ValidateAccessToken("not.a.valid.jwt.at.all")
		assert.Error(t, err)
	})
}

// ---- Refresh ----

func TestService_Refresh(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "SVC_REFRESH")
	_ = createTestUser(t, db, assocID, "refresh@svc.test", "password", RoleMember)

	repo := NewRepository(db)
	svc := NewService(repo, testJWTConfig())
	ctx := context.Background()

	loginFor := func(t *testing.T) *LoginResponse {
		t.Helper()
		resp, err := svc.Login(ctx, LoginRequest{
			AssociationCode: "SVC_REFRESH",
			Email:           "refresh@svc.test",
			Password:        "password",
		})
		require.NoError(t, err)
		return resp
	}

	t.Run("有効なリフレッシュトークンで新しいトークンペアを取得できる", func(t *testing.T) {
		original := loginFor(t)

		tokens, err := svc.Refresh(ctx, RefreshRequest{RefreshToken: original.RefreshToken})
		require.NoError(t, err)
		assert.NotEmpty(t, tokens.AccessToken)
		assert.NotEmpty(t, tokens.RefreshToken)
		// 新旧のトークンは異なる値であること
		assert.NotEqual(t, original.AccessToken, tokens.AccessToken)
		assert.NotEqual(t, original.RefreshToken, tokens.RefreshToken)
	})

	t.Run("使用済みリフレッシュトークンはErrInvalidTokenを返す（再利用防止）", func(t *testing.T) {
		original := loginFor(t)

		// 1回目：成功
		_, err := svc.Refresh(ctx, RefreshRequest{RefreshToken: original.RefreshToken})
		require.NoError(t, err)

		// 2回目：同じトークンを再利用 → 失敗
		_, err = svc.Refresh(ctx, RefreshRequest{RefreshToken: original.RefreshToken})
		assert.ErrorIs(t, err, ErrInvalidToken, "使い捨てトークンの再利用を防止すべき")
	})

	t.Run("存在しないリフレッシュトークンはErrInvalidTokenを返す", func(t *testing.T) {
		_, err := svc.Refresh(ctx, RefreshRequest{RefreshToken: "nonexistent-bogus-token"})
		assert.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("リフレッシュ後に発行されたアクセストークンは有効である", func(t *testing.T) {
		original := loginFor(t)
		tokens, err := svc.Refresh(ctx, RefreshRequest{RefreshToken: original.RefreshToken})
		require.NoError(t, err)

		claims, err := svc.ValidateAccessToken(tokens.AccessToken)
		require.NoError(t, err)
		assert.Equal(t, RoleMember, claims.Role)
	})
}

// ---- Logout ----

func TestService_Logout(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "SVC_LOGOUT")
	userID := createTestUser(t, db, assocID, "logout@svc.test", "password", RoleMember)

	repo := NewRepository(db)
	svc := NewService(repo, testJWTConfig())
	ctx := context.Background()

	req := LoginRequest{AssociationCode: "SVC_LOGOUT", Email: "logout@svc.test", Password: "password"}

	t.Run("ログアウトで全リフレッシュトークンが無効化される", func(t *testing.T) {
		// 複数回ログインして複数のリフレッシュトークンを発行
		resp1, err := svc.Login(ctx, req)
		require.NoError(t, err)
		resp2, err := svc.Login(ctx, req)
		require.NoError(t, err)

		require.NoError(t, svc.Logout(ctx, userID))

		_, err = svc.Refresh(ctx, RefreshRequest{RefreshToken: resp1.RefreshToken})
		assert.ErrorIs(t, err, ErrInvalidToken, "ログアウト後は1つ目のトークンが無効なべき")

		_, err = svc.Refresh(ctx, RefreshRequest{RefreshToken: resp2.RefreshToken})
		assert.ErrorIs(t, err, ErrInvalidToken, "ログアウト後は2つ目のトークンも無効なべき")
	})

	t.Run("トークンが存在しない状態でのログアウトはエラーにならない", func(t *testing.T) {
		err := svc.Logout(ctx, uuid.New())
		assert.NoError(t, err)
	})
}

// ---- GetMe ----

func TestService_GetMe(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "SVC_GETME")
	userID := createTestUser(t, db, assocID, "getme@svc.test", "password", RoleAdmin)

	repo := NewRepository(db)
	svc := NewService(repo, testJWTConfig())
	ctx := context.Background()

	t.Run("存在するユーザーIDでUserResponseを返す", func(t *testing.T) {
		resp, err := svc.GetMe(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, userID, resp.ID)
		assert.Equal(t, "getme@svc.test", resp.Email)
		assert.Equal(t, RoleAdmin, resp.Role)
		assert.Equal(t, assocID, resp.AssociationID)
	})

	t.Run("存在しないユーザーIDはErrNotFoundを返す", func(t *testing.T) {
		_, err := svc.GetMe(ctx, uuid.New())
		assert.ErrorIs(t, err, ErrNotFound)
	})
}

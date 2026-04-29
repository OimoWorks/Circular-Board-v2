package auth

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- FindUserByAssociationCodeAndEmail ----

func TestRepository_FindUserByAssociationCodeAndEmail(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "REPO_FIND_EMAIL")
	userID := createTestUser(t, db, assocID, "user@repo.test", "password123", RoleMember)

	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("存在するユーザーを返す", func(t *testing.T) {
		u, err := repo.FindUserByAssociationCodeAndEmail(ctx, "REPO_FIND_EMAIL", "user@repo.test")
		require.NoError(t, err)
		assert.Equal(t, userID, u.ID)
		assert.Equal(t, assocID, u.AssociationID)
		assert.Equal(t, "user@repo.test", u.Email)
		assert.Equal(t, RoleMember, u.Role)
		assert.True(t, u.IsActive)
		assert.NotEmpty(t, u.PasswordHash)
	})

	t.Run("存在しない自治会コードはErrNotFoundを返す", func(t *testing.T) {
		_, err := repo.FindUserByAssociationCodeAndEmail(ctx, "NOTEXIST_CODE", "user@repo.test")
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("存在しないメールアドレスはErrNotFoundを返す", func(t *testing.T) {
		_, err := repo.FindUserByAssociationCodeAndEmail(ctx, "REPO_FIND_EMAIL", "ghost@nowhere.test")
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("is_active=falseの自治会ユーザーはErrNotFoundを返す", func(t *testing.T) {
		inactiveAssocID := createTestAssociationInactive(t, db, "無効自治会", "REPO_INACT_ASSOC")
		_ = createTestUser(t, db, inactiveAssocID, "user@inactive.test", "password", RoleMember)

		_, err := repo.FindUserByAssociationCodeAndEmail(ctx, "REPO_INACT_ASSOC", "user@inactive.test")
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("deleted_at が設定された自治会はErrNotFoundを返す", func(t *testing.T) {
		var deletedAssocID uuid.UUID
		err := db.QueryRow(ctx,
			"INSERT INTO associations (name, code, deleted_at) VALUES ($1, $2, NOW()) RETURNING id",
			"削除済み自治会", "REPO_DELETED_ASSOC",
		).Scan(&deletedAssocID)
		require.NoError(t, err)

		_ = createTestUser(t, db, deletedAssocID, "user@deleted.test", "password", RoleMember)

		_, err = repo.FindUserByAssociationCodeAndEmail(ctx, "REPO_DELETED_ASSOC", "user@deleted.test")
		assert.ErrorIs(t, err, ErrNotFound)
	})
}

// ---- FindUserByID ----

func TestRepository_FindUserByID(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "REPO_FINDID")
	userID := createTestUser(t, db, assocID, "findid@repo.test", "password", RoleAdmin)

	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("存在するIDでユーザーを返す", func(t *testing.T) {
		u, err := repo.FindUserByID(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, userID, u.ID)
		assert.Equal(t, RoleAdmin, u.Role)
		assert.Equal(t, "findid@repo.test", u.Email)
	})

	t.Run("存在しないIDはErrNotFoundを返す", func(t *testing.T) {
		_, err := repo.FindUserByID(ctx, uuid.New())
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("deleted_atが設定されたユーザーはErrNotFoundを返す", func(t *testing.T) {
		// ソフトデリート専用ユーザーを別途作成する
		softDeletedID := createTestUser(t, db, assocID, "softdel@repo.test", "pw", RoleMember)

		_, err := db.Exec(ctx, "UPDATE users SET deleted_at = NOW() WHERE id = $1", softDeletedID)
		require.NoError(t, err)

		_, err = repo.FindUserByID(ctx, softDeletedID)
		assert.ErrorIs(t, err, ErrNotFound)
	})
}

// ---- SaveRefreshToken / FindAndRevokeRefreshToken / RevokeAllUserTokens ----

func TestRepository_SaveRefreshToken(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "REPO_SAVE_RT")
	userID := createTestUser(t, db, assocID, "savert@repo.test", "pw", RoleMember)

	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("リフレッシュトークンをDBに保存できる（生トークンはハッシュされる）", func(t *testing.T) {
		rawToken := "raw-token-unique-" + uuid.New().String()
		err := repo.SaveRefreshToken(ctx, userID, rawToken, time.Now().Add(24*time.Hour))
		require.NoError(t, err)

		// DBに保存されているのはハッシュ値であることを確認
		var count int
		err = db.QueryRow(ctx,
			"SELECT COUNT(*) FROM refresh_tokens WHERE user_id = $1 AND token_hash != $2",
			userID, rawToken, // 生トークンとは一致しないはず
		).Scan(&count)
		require.NoError(t, err)
		assert.Equal(t, 1, count, "DBにはハッシュ値が保存されているべき")
	})

	t.Run("同一ユーザーに複数のトークンを保存できる", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			err := repo.SaveRefreshToken(ctx, userID,
				fmt.Sprintf("multi-token-%d-%s", i, uuid.New()),
				time.Now().Add(24*time.Hour),
			)
			require.NoError(t, err)
		}
		var count int
		require.NoError(t,
			db.QueryRow(ctx, "SELECT COUNT(*) FROM refresh_tokens WHERE user_id = $1", userID).Scan(&count),
		)
		assert.GreaterOrEqual(t, count, 3)
	})
}

func TestRepository_FindAndRevokeRefreshToken(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "REPO_REVOKE_RT")
	userID := createTestUser(t, db, assocID, "revokert@repo.test", "pw", RoleMember)

	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("有効なトークンでuserIDを取得し同時に無効化する（使い捨て）", func(t *testing.T) {
		rawToken := "valid-token-" + uuid.New().String()
		require.NoError(t, repo.SaveRefreshToken(ctx, userID, rawToken, time.Now().Add(24*time.Hour)))

		// 1回目：成功
		gotUserID, err := repo.FindAndRevokeRefreshToken(ctx, rawToken)
		require.NoError(t, err)
		assert.Equal(t, userID, *gotUserID)

		// 2回目：すでに無効化済みなのでErrInvalidToken
		_, err = repo.FindAndRevokeRefreshToken(ctx, rawToken)
		assert.ErrorIs(t, err, ErrInvalidToken, "使い捨てトークンは2回目に失敗すべき")
	})

	t.Run("存在しないトークンはErrInvalidTokenを返す", func(t *testing.T) {
		_, err := repo.FindAndRevokeRefreshToken(ctx, "nonexistent-bogus-token")
		assert.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("期限切れトークンはErrInvalidTokenを返す", func(t *testing.T) {
		expiredToken := "expired-token-" + uuid.New().String()
		// expires_at を過去に設定
		require.NoError(t, repo.SaveRefreshToken(ctx, userID, expiredToken, time.Now().Add(-time.Hour)))

		_, err := repo.FindAndRevokeRefreshToken(ctx, expiredToken)
		assert.ErrorIs(t, err, ErrInvalidToken)
	})

	t.Run("別ユーザーが保存したトークンはそのユーザーのIDを返す", func(t *testing.T) {
		otherUserID := createTestUser(t, db, assocID, "other@repo.test", "pw", RoleMember)
		rawToken := "other-user-token-" + uuid.New().String()
		require.NoError(t, repo.SaveRefreshToken(ctx, otherUserID, rawToken, time.Now().Add(24*time.Hour)))

		gotUserID, err := repo.FindAndRevokeRefreshToken(ctx, rawToken)
		require.NoError(t, err)
		assert.Equal(t, otherUserID, *gotUserID)
	})
}

func TestRepository_RevokeAllUserTokens(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "REPO_REVOKE_ALL")
	userID := createTestUser(t, db, assocID, "revokeall@repo.test", "pw", RoleMember)

	repo := NewRepository(db)
	ctx := context.Background()

	t.Run("ユーザーの全有効トークンを一括無効化する", func(t *testing.T) {
		tokens := []string{
			"bulk-token-1-" + uuid.New().String(),
			"bulk-token-2-" + uuid.New().String(),
			"bulk-token-3-" + uuid.New().String(),
		}
		for _, raw := range tokens {
			require.NoError(t, repo.SaveRefreshToken(ctx, userID, raw, time.Now().Add(24*time.Hour)))
		}

		require.NoError(t, repo.RevokeAllUserTokens(ctx, userID))

		for _, raw := range tokens {
			_, err := repo.FindAndRevokeRefreshToken(ctx, raw)
			assert.ErrorIs(t, err, ErrInvalidToken,
				"RevokeAll後はすべてのトークンが無効化されているべき")
		}
	})

	t.Run("他ユーザーのトークンは影響を受けない", func(t *testing.T) {
		otherUserID := createTestUser(t, db, assocID, "other2@repo.test", "pw", RoleMember)
		otherToken := "other-safe-token-" + uuid.New().String()
		require.NoError(t, repo.SaveRefreshToken(ctx, otherUserID, otherToken, time.Now().Add(24*time.Hour)))

		// userID の全トークンを無効化
		require.NoError(t, repo.RevokeAllUserTokens(ctx, userID))

		// otherUserID のトークンは有効なまま
		gotID, err := repo.FindAndRevokeRefreshToken(ctx, otherToken)
		require.NoError(t, err)
		assert.Equal(t, otherUserID, *gotID)
	})

	t.Run("トークンが存在しないユーザーに対してもエラーにならない", func(t *testing.T) {
		err := repo.RevokeAllUserTokens(ctx, uuid.New())
		assert.NoError(t, err)
	})
}

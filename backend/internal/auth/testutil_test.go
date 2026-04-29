package auth

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/oimoworks/circular-board-v2/backend/internal/config"
)

// testDB はテスト用DBプールを返す。テストDBが起動していない場合はスキップする。
func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), testDSN())
	if err != nil {
		t.Skipf("テストDB接続失敗（db_testが起動しているか確認してください）: %v", err)
	}
	if err = pool.Ping(context.Background()); err != nil {
		t.Skipf("テストDB ping失敗: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// testDSN は環境変数またはデフォルト値（ポート5433）からDSNを組み立てる。
func testDSN() string {
	if dsn := os.Getenv("TEST_DB_DSN"); dsn != "" {
		return dsn
	}
	return fmt.Sprintf(
		"host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
		envOr("TEST_DB_HOST", "localhost"),
		envOr("TEST_DB_PORT", "5433"),
		envOr("TEST_DB_NAME", "circular_board_test"),
		envOr("TEST_DB_USER", "cbuser"),
		envOr("TEST_DB_PASSWORD", "cbpassword"),
	)
}

func envOr(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

// testJWTConfig はテスト用JWT設定を返す。
func testJWTConfig() config.JWTConfig {
	return config.JWTConfig{
		Secret:        "test-secret-key-for-unit-tests",
		AccessExpiry:  15 * time.Minute,
		RefreshExpiry: 24 * time.Hour,
	}
}

// truncateTables はテスト終了時に全テーブルをクリアするクリーンアップを登録する。
// FK制約があるため refresh_tokens → users → associations の順に削除する。
func truncateTables(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	t.Cleanup(func() {
		ctx := context.Background()
		_, _ = db.Exec(ctx, "TRUNCATE TABLE refresh_tokens, users, associations RESTART IDENTITY CASCADE")
	})
}

// --- フィクスチャヘルパー ---

// createTestAssociation はテスト用自治会を作成し、テスト終了時に削除する。
func createTestAssociation(t *testing.T, db *pgxpool.Pool, name, code string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := db.QueryRow(context.Background(),
		"INSERT INTO associations (name, code) VALUES ($1, $2) RETURNING id",
		name, code,
	).Scan(&id)
	require.NoError(t, err, "createTestAssociation failed")
	return id
}

// createTestAssociationInactive はis_active=falseの自治会を作成する。
func createTestAssociationInactive(t *testing.T, db *pgxpool.Pool, name, code string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := db.QueryRow(context.Background(),
		"INSERT INTO associations (name, code, is_active) VALUES ($1, $2, false) RETURNING id",
		name, code,
	).Scan(&id)
	require.NoError(t, err, "createTestAssociationInactive failed")
	return id
}

// createTestUser はbcrypt.MinCost（高速）でハッシュしたテストユーザーを作成する。
func createTestUser(t *testing.T, db *pgxpool.Pool, assocID uuid.UUID, email, password string, role Role) uuid.UUID {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err, "bcrypt failed")

	var id uuid.UUID
	err = db.QueryRow(context.Background(),
		`INSERT INTO users (association_id, email, username, password_hash, role)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		assocID, email, "テストユーザー", string(hash), role,
	).Scan(&id)
	require.NoError(t, err, "createTestUser failed")
	return id
}

// createInactiveUser はis_active=falseのテストユーザーを作成する。
func createInactiveUser(t *testing.T, db *pgxpool.Pool, assocID uuid.UUID, email, password string) uuid.UUID {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)

	var id uuid.UUID
	err = db.QueryRow(context.Background(),
		`INSERT INTO users (association_id, email, username, password_hash, role, is_active)
		 VALUES ($1, $2, $3, $4, $5, false) RETURNING id`,
		assocID, email, "無効ユーザー", string(hash), RoleMember,
	).Scan(&id)
	require.NoError(t, err, "createInactiveUser failed")
	return id
}

package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oimoworks/circular-board-v2/backend/internal/config"
)

// --- テストユーティリティ ---

// jsonBody は任意の値をJSONにエンコードして io.Reader を返す。
func jsonBody(t *testing.T, v any) io.Reader {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return bytes.NewReader(b)
}

// doRequest はHTTPハンドラーを直接呼び出してレスポンスを返す。
func doRequest(
	t *testing.T,
	method, path string,
	body io.Reader,
	headers map[string]string,
	fn http.HandlerFunc,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	fn(rec, req)
	return rec
}

// doLogin はログインハンドラーを直接呼び出し、成功時のレスポンスを返す。
func doLogin(t *testing.T, h *Handler, assocCode, email, password string) LoginResponse {
	t.Helper()
	body := jsonBody(t, LoginRequest{AssociationCode: assocCode, Email: email, Password: password})
	rec := doRequest(t, http.MethodPost, "/api/v1/auth/login", body, nil, h.Login)
	require.Equal(t, http.StatusOK, rec.Code, "ログインが成功すべき: %s", rec.Body.String())

	var resp LoginResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp
}

// bearerHeader は Authorization: Bearer ヘッダーマップを生成する。
func bearerHeader(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

// --- POST /api/v1/auth/login ---

func TestHandler_Login(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "HDL_LOGIN")
	_ = createTestUser(t, db, assocID, "member@hdl.test", "correct-pass", RoleMember)
	_ = createTestUser(t, db, assocID, "admin@hdl.test", "correct-pass", RoleAdmin)
	_ = createInactiveUser(t, db, assocID, "inactive@hdl.test", "correct-pass")

	repo := NewRepository(db)
	svc := NewService(repo, testJWTConfig())
	h := NewHandler(svc)

	t.Run("正常系: 正しい資格情報で200とトークン・ユーザー情報を返す", func(t *testing.T) {
		body := jsonBody(t, LoginRequest{
			AssociationCode: "HDL_LOGIN",
			Email:           "member@hdl.test",
			Password:        "correct-pass",
		})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/login", body, nil, h.Login)

		require.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

		var resp LoginResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.NotEmpty(t, resp.AccessToken)
		assert.NotEmpty(t, resp.RefreshToken)
		assert.Equal(t, "member@hdl.test", resp.User.Email)
		assert.Equal(t, RoleMember, resp.User.Role)
	})

	t.Run("正常系: 管理者ユーザーもログインでき、roleがadminである", func(t *testing.T) {
		body := jsonBody(t, LoginRequest{
			AssociationCode: "HDL_LOGIN",
			Email:           "admin@hdl.test",
			Password:        "correct-pass",
		})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/login", body, nil, h.Login)

		require.Equal(t, http.StatusOK, rec.Code)
		var resp LoginResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		assert.Equal(t, RoleAdmin, resp.User.Role)
	})

	t.Run("異常系: リクエストボディが空は400を返す", func(t *testing.T) {
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/login", bytes.NewReader(nil), nil, h.Login)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("異常系: association_code欠落は400を返す（errorフィールドを含む）", func(t *testing.T) {
		body := jsonBody(t, map[string]string{"email": "a@b.com", "password": "pw"})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/login", body, nil, h.Login)
		assert.Equal(t, http.StatusBadRequest, rec.Code)

		var errBody map[string]string
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errBody))
		assert.NotEmpty(t, errBody["error"])
	})

	t.Run("異常系: email欠落は400を返す", func(t *testing.T) {
		body := jsonBody(t, map[string]string{"association_code": "HDL_LOGIN", "password": "pw"})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/login", body, nil, h.Login)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("異常系: password欠落は400を返す", func(t *testing.T) {
		body := jsonBody(t, map[string]string{"association_code": "HDL_LOGIN", "email": "a@b.com"})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/login", body, nil, h.Login)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("異常系: パスワード不一致は401を返す", func(t *testing.T) {
		body := jsonBody(t, LoginRequest{
			AssociationCode: "HDL_LOGIN",
			Email:           "member@hdl.test",
			Password:        "wrong-password",
		})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/login", body, nil, h.Login)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("異常系: 存在しないユーザーは401を返す（ユーザー存在を漏洩させない）", func(t *testing.T) {
		body := jsonBody(t, LoginRequest{
			AssociationCode: "HDL_LOGIN",
			Email:           "ghost@nowhere.test",
			Password:        "any-password",
		})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/login", body, nil, h.Login)
		// ErrNotFound ではなく 401 を返すことでユーザー存在を漏洩させない
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("異常系: 無効化ユーザーは403を返す", func(t *testing.T) {
		body := jsonBody(t, LoginRequest{
			AssociationCode: "HDL_LOGIN",
			Email:           "inactive@hdl.test",
			Password:        "correct-pass",
		})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/login", body, nil, h.Login)
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}

// --- POST /api/v1/auth/refresh ---

func TestHandler_Refresh(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "HDL_REFRESH")
	_ = createTestUser(t, db, assocID, "refresh@hdl.test", "password", RoleMember)

	repo := NewRepository(db)
	svc := NewService(repo, testJWTConfig())
	h := NewHandler(svc)

	t.Run("正常系: 有効なリフレッシュトークンで200と新しいトークンペアを返す", func(t *testing.T) {
		loginResp := doLogin(t, h, "HDL_REFRESH", "refresh@hdl.test", "password")

		body := jsonBody(t, RefreshRequest{RefreshToken: loginResp.RefreshToken})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/refresh", body, nil, h.Refresh)

		require.Equal(t, http.StatusOK, rec.Code)
		var tokens TokenPair
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tokens))
		assert.NotEmpty(t, tokens.AccessToken)
		assert.NotEmpty(t, tokens.RefreshToken)
		assert.NotEqual(t, loginResp.AccessToken, tokens.AccessToken, "新しいトークンが返されるべき")
	})

	t.Run("異常系: refresh_tokenが空文字は400を返す", func(t *testing.T) {
		body := jsonBody(t, map[string]string{"refresh_token": ""})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/refresh", body, nil, h.Refresh)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("異常系: リクエストボディなしは400を返す", func(t *testing.T) {
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(nil), nil, h.Refresh)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("異常系: 存在しないリフレッシュトークンは401を返す", func(t *testing.T) {
		body := jsonBody(t, RefreshRequest{RefreshToken: "totally-invalid-and-nonexistent-token"})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/refresh", body, nil, h.Refresh)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("異常系: 使用済みリフレッシュトークンは401を返す（再利用防止）", func(t *testing.T) {
		loginResp := doLogin(t, h, "HDL_REFRESH", "refresh@hdl.test", "password")

		// 1回目：成功
		body1 := jsonBody(t, RefreshRequest{RefreshToken: loginResp.RefreshToken})
		rec1 := doRequest(t, http.MethodPost, "/api/v1/auth/refresh", body1, nil, h.Refresh)
		require.Equal(t, http.StatusOK, rec1.Code)

		// 2回目：同一トークン再利用 → 失敗
		body2 := jsonBody(t, RefreshRequest{RefreshToken: loginResp.RefreshToken})
		rec2 := doRequest(t, http.MethodPost, "/api/v1/auth/refresh", body2, nil, h.Refresh)
		assert.Equal(t, http.StatusUnauthorized, rec2.Code)
	})
}

// --- POST /api/v1/auth/logout ---

func TestHandler_Logout(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "HDL_LOGOUT")
	_ = createTestUser(t, db, assocID, "logout@hdl.test", "password", RoleMember)

	repo := NewRepository(db)
	svc := NewService(repo, testJWTConfig())
	h := NewHandler(svc)

	logoutChain := svc.Middleware(http.HandlerFunc(h.Logout))

	t.Run("正常系: 有効なBearerトークンで200とメッセージを返す", func(t *testing.T) {
		loginResp := doLogin(t, h, "HDL_LOGOUT", "logout@hdl.test", "password")

		rec := doRequest(t, http.MethodPost, "/api/v1/auth/logout", nil,
			bearerHeader(loginResp.AccessToken), logoutChain.ServeHTTP)

		require.Equal(t, http.StatusOK, rec.Code)
		var body map[string]string
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "logged out", body["message"])
	})

	t.Run("正常系: ログアウト後はリフレッシュトークンが無効になる", func(t *testing.T) {
		loginResp := doLogin(t, h, "HDL_LOGOUT", "logout@hdl.test", "password")

		doRequest(t, http.MethodPost, "/api/v1/auth/logout", nil,
			bearerHeader(loginResp.AccessToken), logoutChain.ServeHTTP)

		// ログアウト後、リフレッシュが失敗することを確認
		refreshBody := jsonBody(t, RefreshRequest{RefreshToken: loginResp.RefreshToken})
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/refresh", refreshBody, nil, h.Refresh)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("異常系: Authorizationヘッダーなしは401を返す", func(t *testing.T) {
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/logout", nil, nil, logoutChain.ServeHTTP)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("異常系: 不正なトークンは401を返す", func(t *testing.T) {
		rec := doRequest(t, http.MethodPost, "/api/v1/auth/logout", nil,
			bearerHeader("invalid.token.here"), logoutChain.ServeHTTP)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

// --- GET /api/v1/auth/me ---

func TestHandler_Me(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "HDL_ME")
	_ = createTestUser(t, db, assocID, "me@hdl.test", "password", RoleAdmin)

	repo := NewRepository(db)
	svc := NewService(repo, testJWTConfig())
	h := NewHandler(svc)

	meChain := svc.Middleware(http.HandlerFunc(h.Me))

	t.Run("正常系: 有効なBearerトークンでユーザー情報を返す", func(t *testing.T) {
		loginResp := doLogin(t, h, "HDL_ME", "me@hdl.test", "password")

		rec := doRequest(t, http.MethodGet, "/api/v1/auth/me", nil,
			bearerHeader(loginResp.AccessToken), meChain.ServeHTTP)

		require.Equal(t, http.StatusOK, rec.Code)
		var user UserResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &user))
		assert.Equal(t, "me@hdl.test", user.Email)
		assert.Equal(t, RoleAdmin, user.Role)
		assert.Equal(t, assocID, user.AssociationID)
	})

	t.Run("異常系: Authorizationヘッダーなしは401を返す", func(t *testing.T) {
		rec := doRequest(t, http.MethodGet, "/api/v1/auth/me", nil, nil, meChain.ServeHTTP)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("異常系: 不正なトークンは401を返す", func(t *testing.T) {
		rec := doRequest(t, http.MethodGet, "/api/v1/auth/me", nil,
			bearerHeader("bad.token.value"), meChain.ServeHTTP)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

// --- Middleware ---

func TestMiddleware(t *testing.T) {
	db := testDB(t)
	truncateTables(t, db)

	assocID := createTestAssociation(t, db, "テスト自治会", "HDL_MW")
	_ = createTestUser(t, db, assocID, "mw@hdl.test", "password", RoleMember)

	repo := NewRepository(db)
	svc := NewService(repo, testJWTConfig())
	h := NewHandler(svc)

	var capturedClaims *Claims
	probe := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedClaims = ClaimsFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})
	chain := svc.Middleware(probe)

	t.Run("有効なBearerトークンはClaimsをContextに注入してnextを呼ぶ", func(t *testing.T) {
		capturedClaims = nil
		loginResp := doLogin(t, h, "HDL_MW", "mw@hdl.test", "password")

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+loginResp.AccessToken)
		rec := httptest.NewRecorder()
		chain.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		require.NotNil(t, capturedClaims, "ClaimsがContextに注入されているべき")
		assert.Equal(t, RoleMember, capturedClaims.Role)
		assert.Equal(t, assocID, capturedClaims.AssociationID)
	})

	t.Run("Authorizationヘッダーなしは401を返す", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		chain.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("Bearerプレフィックスなしは401を返す", func(t *testing.T) {
		loginResp := doLogin(t, h, "HDL_MW", "mw@hdl.test", "password")

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", loginResp.AccessToken) // "Bearer " なし
		rec := httptest.NewRecorder()
		chain.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("不正なJWTトークンは401を返す", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer invalid.jwt.token")
		rec := httptest.NewRecorder()
		chain.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("異なる秘密鍵で署名されたトークンは401を返す", func(t *testing.T) {
		// 別のシークレットで署名するサービスでトークンを発行
		diffCfg := config.JWTConfig{
			Secret:        "totally-different-secret",
			AccessExpiry:  testJWTConfig().AccessExpiry,
			RefreshExpiry: testJWTConfig().RefreshExpiry,
		}
		diffSvc := NewService(repo, diffCfg)
		diffH := NewHandler(diffSvc)
		loginResp := doLogin(t, diffH, "HDL_MW", "mw@hdl.test", "password")

		// 元の chain（元のシークレット）で検証 → 401
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+loginResp.AccessToken)
		rec := httptest.NewRecorder()
		chain.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}

// --- AdminOnly ミドルウェア ---

func TestAdminOnly(t *testing.T) {
	sentinel := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	chain := AdminOnly(sentinel)

	t.Run("adminロールのClaimsは通過する（200）", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), claimsKey, &Claims{Role: RoleAdmin})
		req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
		rec := httptest.NewRecorder()
		chain.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("memberロールのClaimsは403を返す", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), claimsKey, &Claims{Role: RoleMember})
		req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
		rec := httptest.NewRecorder()
		chain.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("Claimsがnilの場合（Middleware未適用）は403を返す", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		chain.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("レスポンスボディにerrorフィールドが含まれる", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), claimsKey, &Claims{Role: RoleMember})
		req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
		rec := httptest.NewRecorder()
		chain.ServeHTTP(rec, req)
		assert.Contains(t, rec.Body.String(), "forbidden")
	})
}

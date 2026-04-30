package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"github.com/oimoworks/circular-board-v2/backend/internal/auth"
	"github.com/oimoworks/circular-board-v2/backend/internal/config"
	"github.com/oimoworks/circular-board-v2/backend/internal/database"
	"github.com/oimoworks/circular-board-v2/backend/internal/files"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	ctx := context.Background()
	db, err := database.NewPool(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("DB接続エラー: %v", err)
	}
	defer db.Close()

	if cfg.Env == "development" {
		seedDevData(ctx, db)
	}

	// Auth
	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, cfg.JWT)
	authHandler := auth.NewHandler(authSvc)

	// Files
	fileRepo := files.NewRepository(db)
	fileSvc := files.NewService(fileRepo, cfg.Upload.Dir, cfg.Upload.MaxFileSize)
	fileHandler := files.NewHandler(fileSvc)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(corsMiddleware)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api/v1", func(r chi.Router) {
		// 認証エンドポイント（一部は認証不要）
		r.Route("/auth", func(r chi.Router) {
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)

			r.Group(func(r chi.Router) {
				r.Use(authSvc.Middleware)
				r.Post("/logout", authHandler.Logout)
				r.Get("/me", authHandler.Me)
			})
		})

		// ファイル管理（全エンドポイント認証必須）
		r.Route("/files", func(r chi.Router) {
			r.Use(authSvc.Middleware)
			r.Get("/", fileHandler.List)
			r.Get("/{id}", fileHandler.Download)
			r.With(auth.AdminOnly).Post("/", fileHandler.Upload)
			r.With(auth.AdminOnly).Delete("/{id}", fileHandler.Delete)
		})
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  30 * time.Second, // ファイルアップロードを考慮して延長
		WriteTimeout: 60 * time.Second, // ファイルダウンロードを考慮して延長
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("サーバー起動: :%s (ENV=%s)", cfg.Server.Port, cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("ListenAndServe: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("シャットダウン中...")
	shutCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		log.Fatalf("Shutdown: %v", err)
	}
	log.Println("サーバー停止")
}

func seedDevData(ctx context.Context, db *pgxpool.Pool) {
	var count int
	if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM associations WHERE deleted_at IS NULL").Scan(&count); err != nil || count > 0 {
		return
	}

	var assocID uuid.UUID
	err := db.QueryRow(ctx,
		"INSERT INTO associations (name, code) VALUES ($1, $2) RETURNING id",
		"テスト自治会", "TEST001",
	).Scan(&assocID)
	if err != nil {
		log.Printf("[seed] 自治会作成失敗: %v", err)
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("Admin1234!"), bcrypt.DefaultCost)
	if _, err = db.Exec(ctx,
		"INSERT INTO users (association_id, email, username, password_hash, role) VALUES ($1,$2,$3,$4,$5)",
		assocID, "admin@example.com", "管理者", string(hash), auth.RoleAdmin,
	); err != nil {
		log.Printf("[seed] 管理者ユーザー作成失敗: %v", err)
		return
	}
	log.Println("[DEV seed] 自治会コード=TEST001 / admin@example.com / Admin1234!")
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-Request-ID")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

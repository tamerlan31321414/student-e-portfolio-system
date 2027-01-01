package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"student-e-portfolio-system/backend/internal/auth"
	"student-e-portfolio-system/backend/internal/config"
	"student-e-portfolio-system/backend/internal/db"
	"student-e-portfolio-system/backend/internal/repository"
	"student-e-portfolio-system/backend/internal/router"
	"student-e-portfolio-system/backend/internal/storage"
)

func main() {
	// Load .env from repo root or current working directory if available.
	_ = godotenv.Load("../../.env", ".env")

	cfg := config.Load()
	gin.SetMode(cfg.GinMode)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	conn, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to PostgreSQL: %v", err)
	}
	defer conn.Close()

	if err := db.Migrate(ctx, conn); err != nil {
		log.Fatalf("failed to run database migrations: %v", err)
	}

	userRepo := repository.NewPostgresUserRepository(conn)
	profileRepo := repository.NewPostgresProfileRepository(conn)
	achievementRepo := repository.NewPostgresAchievementRepository(conn)
	fileRepo := repository.NewPostgresFileRepository(conn)
	privacyRepo := repository.NewPostgresPrivacyRepository(conn)
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTExpiration)

	minioStorage, err := storage.NewMinIOStorage(
		cfg.MinIOEndpoint,
		cfg.MinIOAccessKey,
		cfg.MinIOSecretKey,
		cfg.MinIOBucket,
		cfg.MinIOUseSSL,
	)
	if err != nil {
		log.Fatalf("failed to initialize MinIO client: %v", err)
	}
	bucketCtx, cancelBucket := context.WithTimeout(ctx, 5*time.Second)
	if err := minioStorage.EnsureBucket(bucketCtx); err != nil {
		log.Printf("warning: MinIO bucket initialization deferred (is MinIO running?): %v", err)
	}
	cancelBucket()

	engine := router.New(router.Dependencies{
		UserRepo:           userRepo,
		ProfileRepo:        profileRepo,
		AchievementRepo:    achievementRepo,
		FileRepo:           fileRepo,
		PrivacyRepo:        privacyRepo,
		ObjectStorage:      minioStorage,
		TokenManager:       tokenManager,
		CORSAllowedOrigins: cfg.CORSAllowedOrigins,
		DBHealthChecker:    conn.PingContext,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Student E-Portfolio API listening on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}
	log.Println("server stopped")
}

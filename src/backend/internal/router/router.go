package router

import (
	"github.com/gin-gonic/gin"

	"student-e-portfolio-system/backend/internal/auth"
	"student-e-portfolio-system/backend/internal/handlers"
	"student-e-portfolio-system/backend/internal/middleware"
	"student-e-portfolio-system/backend/internal/repository"
	"student-e-portfolio-system/backend/internal/storage"
)

type Dependencies struct {
	UserRepo           repository.UserRepository
	ProfileRepo        repository.ProfileRepository
	AchievementRepo    repository.AchievementRepository
	FileRepo           repository.FileRepository
	PrivacyRepo        repository.PrivacyRepository
	ObjectStorage      storage.ObjectStorage
	TokenManager       *auth.TokenManager
	CORSAllowedOrigins []string
	DBHealthChecker    handlers.DBHealthChecker
}

func New(deps Dependencies) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(middleware.CORS(deps.CORSAllowedOrigins))

	healthHandler := handlers.NewHealthHandler(deps.DBHealthChecker)
	authHandler := handlers.NewAuthHandler(deps.UserRepo, deps.TokenManager)
	profileHandler := handlers.NewProfileHandler(deps.ProfileRepo)
	achievementHandler := handlers.NewAchievementHandler(deps.AchievementRepo, deps.FileRepo, deps.ObjectStorage)
	fileHandler := handlers.NewFileHandler(deps.AchievementRepo, deps.FileRepo, deps.ObjectStorage)
	privacyHandler := handlers.NewPrivacyHandler(deps.PrivacyRepo)
	authMiddleware := middleware.AuthRequired(deps.TokenManager)

	api := r.Group("/api")
	{
		api.GET("/health", healthHandler.Health)

		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.GET("/me", authMiddleware, authHandler.Me)
		}

		profileGroup := api.Group("/profile", authMiddleware)
		{
			profileGroup.GET("", profileHandler.GetProfile)
			profileGroup.PUT("", profileHandler.UpdateProfile)
		}

		achievementsGroup := api.Group("/achievements", authMiddleware)
		{
			achievementsGroup.GET("", achievementHandler.List)
			achievementsGroup.POST("", achievementHandler.Create)
			achievementsGroup.GET("/:id", achievementHandler.GetByID)
			achievementsGroup.PUT("/:id", achievementHandler.Update)
			achievementsGroup.DELETE("/:id", achievementHandler.Delete)
			achievementsGroup.POST("/:id/files", fileHandler.Upload)
		}

		filesGroup := api.Group("/files", authMiddleware)
		{
			filesGroup.GET("/:id", fileHandler.Download)
			filesGroup.DELETE("/:id", fileHandler.Delete)
		}

		settingsGroup := api.Group("/settings", authMiddleware)
		{
			settingsGroup.GET("/privacy", privacyHandler.GetPrivacy)
			settingsGroup.PUT("/privacy", privacyHandler.UpdatePrivacy)
		}
	}

	return r
}

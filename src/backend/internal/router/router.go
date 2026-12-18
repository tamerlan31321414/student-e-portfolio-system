package router

import (
	"github.com/gin-gonic/gin"

	"student-e-portfolio-system/backend/internal/auth"
	"student-e-portfolio-system/backend/internal/handlers"
	"student-e-portfolio-system/backend/internal/middleware"
	"student-e-portfolio-system/backend/internal/repository"
)

type Dependencies struct {
	UserRepo           repository.UserRepository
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

	api := r.Group("/api")
	{
		api.GET("/health", healthHandler.Health)

		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.GET("/me", middleware.AuthRequired(deps.TokenManager), authHandler.Me)
		}
	}

	return r
}

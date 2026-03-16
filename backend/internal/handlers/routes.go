package handlers

import (
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"

	"github.com/example/subscription-monitor/internal/analytics"
	"github.com/example/subscription-monitor/internal/config"
	"github.com/example/subscription-monitor/internal/middleware"
	"github.com/example/subscription-monitor/internal/repositories"
)

// RegisterRoutes настраивает все HTTP-маршруты API.
func RegisterRoutes(r *gin.Engine, db *gorm.DB, cfg *config.Config) {
	userRepo := repositories.NewUserRepository(db)
	subRepo := repositories.NewSubscriptionRepository(db)
	resetRepo := repositories.NewPasswordResetRepository(db)

	authHandler := NewAuthHandler(db, cfg, userRepo, resetRepo)
	subHandler := NewSubscriptionHandler(db, subRepo)
	analyticsHandler := NewAnalyticsHandler(db)

	api := r.Group("/api")

	authGroup := api.Group("/auth")
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/google", authHandler.GoogleLogin)
		authGroup.POST("/forgot-password", authHandler.ForgotPassword)
		authGroup.POST("/verify-code", authHandler.VerifyCode)
		authGroup.POST("/reset-password", authHandler.ResetPassword)
	}

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		protected.GET("/subscriptions", subHandler.List)
		protected.POST("/subscriptions", subHandler.Create)
		protected.PUT("/subscriptions/:id", subHandler.Update)
		protected.DELETE("/subscriptions/:id", subHandler.Delete)

		protected.GET("/analytics/month", analyticsHandler.Monthly)
		protected.GET("/analytics/year", analyticsHandler.Year)
		protected.GET("/analytics/categories", analyticsHandler.ByCategories)

		// Простой эндпоинт прогноза по году на основе существующих подписок.
		protected.GET("/analytics/forecast-year", func(c *gin.Context) {
			userID := c.MustGet("user_id").(uint)
			total, err := analytics.CalculateYearTotal(db, userID)
			if err != nil {
				c.JSON(500, gin.H{"error": "не удалось посчитать прогноз"})
				return
			}
			c.JSON(200, gin.H{"forecast_year_total": total})
		})
	}
}


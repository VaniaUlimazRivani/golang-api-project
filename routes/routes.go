package routes

import (
	"golang-api-project/config"
	"golang-api-project/controllers"
	"golang-api-project/middleware"
	"golang-api-project/repositories"
	"golang-api-project/services"
	"github.com/gin-gonic/gin"
)

// SetupRoutes sets up all API routes
func SetupRoutes(router *gin.Engine) {
	// Apply middleware
	router.Use(middleware.CORSMiddleware())

	// Initialize layers
	userRepo := repositories.NewUserRepository(config.DB)
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)

	// Public routes
	public := router.Group("/api")
	{
		users := public.Group("/users")
		{
			users.POST("/register", userController.Register)
			users.POST("/login", userController.Login)
		}

		// Health check
		public.GET("/health", healthCheck)
	}

	// Protected routes
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		users := protected.Group("/users")
		{
			users.GET("", userController.GetAll)
			users.GET("/:id", userController.GetByID)
			users.PUT("/:id", userController.Update)
			users.DELETE("/:id", userController.Delete)
			users.POST("/:id/change-password", userController.ChangePassword)
		}
	}
}

// healthCheck checks if the server is running
func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status":  "healthy",
		"message": "API is running",
	})
}

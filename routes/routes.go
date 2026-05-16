package routes

import (
	"auth-system/controllers"
	"auth-system/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter sets up the Gin router, middleware, and routes
func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Public routes
	r.POST("/signup", controllers.Signup)
	r.POST("/login", controllers.Login)

	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		// Accessible by any logged in user
		protected.GET("/profile", controllers.GetProfile)

		// Accessible only by users with "admin" role
		adminOnly := protected.Group("/")
		adminOnly.Use(middleware.RoleMiddleware("admin"))
		{
			adminOnly.GET("/users", controllers.GetUsers)
		}
	}

	return r
}

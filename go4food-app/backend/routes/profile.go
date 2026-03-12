package routes

import (
	"database/sql"

	"backend/handlers"

	"github.com/gin-gonic/gin"
)

func SetupProfileRoutes(r *gin.Engine, db *sql.DB) {
	// Initialize user handler
	userHandler := handlers.NewUserHandler(db)

	v1 := r.Group("/api/v1")
	{
		// User routes, grouped for better organization
		users := v1.Group("/users")
		{
			// Creating a user
			users.POST("", userHandler.CreateUser)
			// Getting all users
			users.GET("", userHandler.GetAllUsers)
			// Getting a user by ID
			users.GET("/:id", userHandler.GetUserByID)
			// Get the user's allergens by user ID
			users.GET("/:id/allergens", userHandler.GetUserAllergensByID)
			// Updating a user by ID
			users.PUT("/:id", userHandler.UpdateUser)
			// Updating user's allergens by user ID
			users.PUT("/:id/allergens", userHandler.UpdateUserAllergens)
			// Deleting a user by ID
			users.DELETE("/:id", userHandler.DeleteUser)
		}
		// Login a user
		v1.POST("/login", userHandler.LoginValidation)
	}
}

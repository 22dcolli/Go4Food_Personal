package routes

import (
	"database/sql"

	"backend/handlers"

	"github.com/gin-gonic/gin"
)

func SetupProfileRoutes(r *gin.Engine, db *sql.DB) {
	userHandler := handlers.NewUserHandler(db)

	v1 := r.Group("/api/v1")
	{
		users := v1.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("", userHandler.GetAllUsers)
			users.GET("/:id", userHandler.GetUserByID)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}
}

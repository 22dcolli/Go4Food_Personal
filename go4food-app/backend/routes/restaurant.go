package routes

import (
	"backend/handlers"
	"database/sql"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, db *sql.DB) {

	// Initialize restaurant handler
	restHandler := handlers.NewRestHandler(db)

	v1 := r.Group("/v1")
	{
		food := v1.Group("/api")
		{
			food.GET("/food", restHandler.GetAllRestaurants)
			food.GET("/food/:id", restHandler.GetRestaurantByID)
		}
	}
}

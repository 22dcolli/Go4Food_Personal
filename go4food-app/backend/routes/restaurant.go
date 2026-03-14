package routes

import (
	"backend/handlers"
	"database/sql"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, db *sql.DB) {
	restHandler := handlers.NewRestHandler(db)

	v1 := r.Group("/api/v1")
	{
		food := v1.Group("/food")
		{
			food.GET("", restHandler.GetAllRestaurants)
			food.GET("/:id", restHandler.GetRestaurantByID)
		}
	}
}
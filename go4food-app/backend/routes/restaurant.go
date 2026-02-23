package routes

import (
	"database/sql"
	"log"
	"net/http"

	"backend/handlers"
	"backend/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, db *sql.DB) {

	router.Use(cors.Default())

	// Health and hello endpoints
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	router.GET("/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello, World!"})
	})

	// Submitted food item endpoint
	router.GET("/api/food", func(c *gin.Context) {
		// Save the request
		var req models.FoodItemRequest
		//Check if the request was valid, if not return an error
		if err := c.ShouldBindJSON(&req); err != nil {
			log.Printf("Error binding JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		log.Printf("Received food item: %s", req.Item)

		// Call the GetRestaurants function to get items from database that match the user's input
		items, err := handlers.GetRestaurants(req.Item, db)
		if err != nil {
			log.Printf("Error querying database: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query database"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"item":    req.Item,
			"results": items,
			"count":   len(items),
		})
	})

	// Submitted filter endpoint
	router.GET("/api/filters", func(c *gin.Context) {
		var req models.FilterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			log.Printf("Error binding JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		log.Printf("Received filters: distance=%f, price=%f", req.Distance, req.Price)

		resp := models.FilterResponse{
			Message:  "Filter submitted successfully",
			Distance: req.Distance,
			Price:    req.Price,
		}
		c.JSON(http.StatusOK, resp)

	})

}

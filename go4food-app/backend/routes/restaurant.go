package routes

import (
	"database/sql"
	"log"
	"net/http"

	"backend/handlers"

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

	// Submitted user parameters endpoint
	router.GET("/api/food", func(c *gin.Context) {

		// Define query parameters
		item := c.Query("item")
		distance := c.Query("distance")
		price := c.Query("price")

		// See if there is an item query parameter, if not return error
		if item == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required query parameter: item"})
			return
		}

		log.Printf("Received query parameters: item=%s, distance=%s, price=%s", item, distance, price)

		// Call the GetRestaurants function to get items from database that match the user's input
		items, err := handlers.GetRestaurants(item, db)
		if err != nil {
			log.Printf("Error querying database: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query database"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"item":    item,
			"results": items,
			"count":   len(items),
		})
	})
}

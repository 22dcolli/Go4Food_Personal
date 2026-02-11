package routes

import (
	"log"
	"net/http"

	"backend/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	router.Use(cors.Default())

	// Health and hello endpoints
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	router.GET("/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello, World!"})
	})

	// Submitted food item endpoint
	router.POST("/api/food", func(c *gin.Context) {
		// Save the request
		var req models.FoodItemRequest
		//Check if the request was valid, if not return an error
		if err := c.ShouldBindJSON(&req); err != nil {
			log.Printf("Error binding JSON: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Future -- get item to parse what the user is looking for, query database, and return results
		log.Printf("Received food item: %s", req.Item)

		// Just telling us the item was recieved by the backend
		resp := models.FoodResponse{
			Message: "Food item submitted successfully",
			Item:    req.Item,
		}
		c.JSON(http.StatusOK, resp)
	})

	// Submitted filter endpoint
	router.POST("/api/filters", func(c *gin.Context) {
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

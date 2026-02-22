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

	// Profile endpoints

}

// Function to query the database for menu items that match the user's input
// func userItemByName(name string, db *sql.DB) ([]models.MenuItem, error) {

// 	var items []models.MenuItem

// 	// Query the database for items that match
// 	rows, err := db.Query("SELECT id, restaurant_id, item_name, COALESCE(price, ''), COALESCE(description, '') FROM Menu_Items WHERE item_name LIKE ?", "%"+name+"%")
// 	if err != nil {
// 		return nil, fmt.Errorf("userItemByName %q: %v", name, err)
// 	}
// 	defer rows.Close()

// 	// Go through results and add them to the list of items
// 	for rows.Next() {
// 		var item models.MenuItem
// 		if err := rows.Scan(&item.ID, &item.RestaurantID, &item.ItemName, &item.Price, &item.Description); err != nil {
// 			return nil, fmt.Errorf("userItemByName %q: %v", name, err)
// 		}
// 		items = append(items, item)
// 	}
// 	if err := rows.Err(); err != nil {
// 		return nil, fmt.Errorf("userItemByName %q: %v", name, err)
// 	}

// 	// Return the list of items and any error that occurred
// 	return items, nil
// }

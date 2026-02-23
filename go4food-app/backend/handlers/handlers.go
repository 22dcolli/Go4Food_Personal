package handlers

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"backend/db"
	"backend/models"

	"github.com/gin-gonic/gin"
)

// Holds database connected for user functions
type UserHandler struct {
	db *sql.DB
}

// Constructor for UserHandler, establishes connection to database and returns the handler with that connection
func NewUserHandler(db *sql.DB) *UserHandler {
	return &UserHandler{db: db}
}

// Holds database connection for restaurant functions
type RestHandler struct {
	db *sql.DB
}

// Constructor for RestHandler, establishes connection to database and returns the handler with that connection
func NewRestHandler(db *sql.DB) *RestHandler {
	return &RestHandler{db: db}
}

// Following functions are handlers for users, will get the request and use the struct, h, to access the db connection

// Creates user
func (h *UserHandler) CreateUser(c *gin.Context) {
	// Get the model to create the user from the request body
	var req models.CreateUserRequest
	// Check if request is valid
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Error binding JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Then call the CreateUser in the db package to create user in database passing in the db connection and the request
	user, err := db.CreateUser(h.db, req)
	// Check if there was an error
	if err != nil {
		log.Printf("Error creating user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	// If no error, return the created user and a status update of 200 OK
	c.JSON(http.StatusOK, user)
}

// Gets all users
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users, err := db.GetAllUsers(h.db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve users"})
		return
	}
	// Returns the list of users and status update
	c.JSON(http.StatusOK, users)
}

// Gets the user by a specific ID
func (h *UserHandler) GetUserByID(c *gin.Context) {
	// Get the ID from URL
	id := c.Param("id")
	// Convert the ID to an int64 for use in the database query
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	// Query database by calling function in db package
	user, err := db.GetUserByID(h.db, idInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Updates the specific user by ID
func (h *UserHandler) UpdateUser(c *gin.Context) {
	// Get id and convert to int64
	id := c.Param("id")
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	// Get the model so you can update the user with the new info
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Tell the db to update by calling function in db package
	updatedUser, err := db.UpdateUser(h.db, idInt, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	c.JSON(http.StatusOK, updatedUser)
}

// Deletes the user in db by ID
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	if err := db.DeleteUser(h.db, idInt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}

	// Return that user was deleted if no errors, and a status
	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})

}

func GetRestaurants(name string, db *sql.DB) ([]models.MenuItem, error) {

	var items []models.MenuItem

	// Query the database for items that match
	rows, err := db.Query("SELECT id, restaurant_id, item_name, COALESCE(price, ''), COALESCE(description, '') FROM Menu_Items WHERE item_name LIKE ?", "%"+name+"%")
	if err != nil {
		return nil, fmt.Errorf("getRestaurants %q: %v", name, err)
	}
	defer rows.Close()

	// Go through results and add them to the list of items
	for rows.Next() {
		var item models.MenuItem
		if err := rows.Scan(&item.ID, &item.RestaurantID, &item.ItemName, &item.Price, &item.Description); err != nil {
			return nil, fmt.Errorf("getRestaurants %q: %v", name, err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("getRestaurants %q: %v", name, err)
	}

	// Return the list of items and any error that occurred
	return items, nil
}

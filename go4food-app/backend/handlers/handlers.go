package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"backend/db"
	"backend/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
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

	// Hash the password before storing
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// Update the request with the newly hashed password
	req.PasswordHash = string(hashedPassword)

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

// Gets the user's allergens by user ID
func (h *UserHandler) GetUserAllergensByID(c *gin.Context) {
	// Get the ID from URL
	id := c.Param("id")
	// Convert the ID to an int64 for use in the database query
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	// Query database by calling function in db package
	allergens, err := db.GetUserAllergensByID(h.db, idInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user allergens"})
		return
	}

	c.JSON(http.StatusOK, allergens)
}

// Gets the user by email
func (h *UserHandler) GetUserByEmail(c *gin.Context) {
	// Get the email from URL
	email := c.Param("email")

	// Query database by calling function in db package
	user, err := db.GetUserByEmail(h.db, email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Validate login credentials with the email and password hash
func (h *UserHandler) LoginValidation(c *gin.Context) {
	// Get the model to create the user from the request body
	var req models.LoginRequest
	// Check if request is valid
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Error binding JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get the user by email to see if they are a user and to check password
	user, err := db.GetUserByEmail(h.db, req.Email)
	if err != nil {
		log.Printf("Error retrieving user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user"})
		return
	}
	// If email doesn't exist
	if user == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Compare the hashed password in the database with the one given by the user
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// Get JWT token to provide to client for authentication, saying this user has valid login credentials
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})
	// Creates a signature for the JWT token with the key, this allows for verification of the token later to see if the signature was changed
	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		log.Printf("Error signing token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString})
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

// Updates the user's allergens by user ID
func (h *UserHandler) UpdateUserAllergens(c *gin.Context) {
	// Get id and convert to int64
	id := c.Param("id")
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Get the model, make it a list since a user can have multiple allergens
	var req []models.UserAllergy
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Tell the db to update by calling function in db package
	if err := db.UpdateUserAllergens(h.db, idInt, req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user allergens"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User allergens updated successfully"})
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

// Get all restaurants that match the user's food search
func (h *RestHandler) GetAllRestaurants(c *gin.Context) {
	// Define query parameters
	item := c.Query("item")
	distanceStr := c.Query("distance")
	priceStr := c.Query("price")
	// Allergens is a list which can be more than one, so use QueryArray
	allergens := c.QueryArray("allergens")

	// See if there is an item query parameter, if not return error
	if item == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required query parameter: item"})
		return
	}

	var maxDistance *float64
	var maxPrice *float64
	var lat *float64
	var lon *float64

	if distanceStr != "" {
		d, err := strconv.ParseFloat(distanceStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid distance"})
			return
		}
		maxDistance = &d
	}

	if priceStr != "" {
		p, err := strconv.ParseFloat(priceStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid price"})
			return
		}
		maxPrice = &p
	}

	// These optional coordinates let the backend calculate distance from the user.
	if latStr := c.Query("lat"); latStr != "" {
		v, err := strconv.ParseFloat(latStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid lat"})
			return
		}
		lat = &v
	}

	if lonStr := c.Query("lon"); lonStr != "" {
		v, err := strconv.ParseFloat(lonStr, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid lon"})
			return
		}
		lon = &v
	}

	log.Printf("Received query parameters: item=%s, distance=%s, price=%s", item, distanceStr, priceStr)

	results, err := db.SearchRestaurants(h.db, item, maxDistance, maxPrice, lat, lon, allergens)
	if err != nil {
		log.Printf("Error querying database: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query database"})
		return
	}

	c.JSON(http.StatusOK, models.SearchResponse{
		Item:    item,
		Count:   len(results),
		Results: results,
	})
}

// Gets the restaurant by a specific ID
func (h *RestHandler) GetRestaurantByID(c *gin.Context) {
	// Get the ID from URL
	id := c.Param("id")
	// Convert the ID to an int64 for use in the database query
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid restaurant ID"})
		return
	}
	// Query database by calling function in db package
	user, err := db.GetRestaurantByID(h.db, idInt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve restaurant"})
		return
	}

	c.JSON(http.StatusOK, user)
}

package db

import (
	"backend/models"
	"database/sql"
	"fmt"
)

// Following functions are for user related database queries

// Queries the database to create a user with the information in request with selected db connection
// Returns the created user via the a pointer to the user struct and any error that occurs
func CreateUser(db *sql.DB, req models.CreateUserRequest) (*models.User, error) {

	// Adds new user to database by executing an insert statement with info from the request
	result, err := db.Exec(
		`INSERT INTO Users (email, password_hash, first_name, last_name, last_known_lat, last_known_lon) 
		VALUES (?, ?, ?, ?, ?, ?)`,
		req.Email, req.PasswordHash, req.FirstName, req.LastName, req.LastKnownLat, req.LastKnownLon,
	)

	if err != nil {
		return nil, fmt.Errorf("CreateUser: %v", err)
	}

	// Get the generated ID of the new user
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("CreateUser: %v", err)
	}

	// Return the created user by calling function to get user by ID
	return GetUserByID(db, id)

}

// Queries the database to get all users, takes in db connection
// Returns list of users and if any errors
func GetAllUsers(db *sql.DB) ([]models.User, error) {

	// Get all users
	rows, err := db.Query("SELECT id, email, password_hash, first_name, last_name, last_known_lat, last_known_lon, created_at FROM Users")
	if err != nil {
		return nil, fmt.Errorf("GetAllUsers: %v", err)
	}
	// Close connection to database when done with query
	defer rows.Close()

	// Initialize list of users, each user is a struct from model of User
	var users []models.User
	// Go through each row and append to the list of users
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName, &user.LastKnownLat, &user.LastKnownLon, &user.CreatedAt); err != nil {
			return nil, fmt.Errorf("GetAllUsers: %v", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetAllUsers: %v", err)
	}

	// Return list of users
	return users, nil
}

// Queries the database to get a user by their ID, takes in db connection and the ID of the user to get
// Returns the user by a pointer to the User struct and any errors
func GetUserByID(db *sql.DB, id int64) (*models.User, error) {
	// The user will be in the form of the User struct
	var user models.User

	// Query for the selected user by ID, when found put result in the user struct
	err := db.QueryRow("SELECT id, email, password_hash, first_name, last_name, last_known_lat, last_known_lon, created_at FROM Users WHERE id = ?", id).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName, &user.LastKnownLat, &user.LastKnownLon, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No user found with the given ID
		}
		return nil, fmt.Errorf("GetUserByID: %v", err)
	}

	// Return the user
	return &user, nil
}

// Queries the database to get a user's allergens by their user ID
// Returns the list of allergens and any errors
func GetUserAllergensByID(db *sql.DB, userID int64) ([]models.UserAllergy, error) {
	// Get all allergens for the user by user ID
	rows, err := db.Query("SELECT id, user_id, allergen_name FROM User_Allergies WHERE user_id = ?", userID)
	if err != nil {
		return nil, fmt.Errorf("GetUserAllergensByID: %v", err)
	}

	// Close connection to database when done with query
	defer rows.Close()

	// Initialize list of user allergens, each allergen is a struct from model of UserAllergy
	var allergens []models.UserAllergy
	// Go through each row and append to the list of allergens
	for rows.Next() {
		var allergen models.UserAllergy
		if err := rows.Scan(&allergen.ID, &allergen.UserID, &allergen.AllergenName); err != nil {
			return nil, fmt.Errorf("GetUserAllergensByID: %v", err)
		}
		allergens = append(allergens, allergen)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetUserAllergensByID: %v", err)
	}

	// Return list of allergens
	return allergens, nil
}

// Queries the database to get a user by their email, takes in db connection and the email of the user to get
// Returns the user by a pointer to the User struct and any errors
func GetUserByEmail(db *sql.DB, email string) (*models.User, error) {
	// The user will be in the form of the User struct
	var user models.User

	// Query for the selected user by email, when found put result in the user struct
	err := db.QueryRow("SELECT id, email, password_hash, first_name, last_name, last_known_lat, last_known_lon, created_at FROM Users WHERE email = ?", email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName, &user.LastKnownLat, &user.LastKnownLon, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No user found with the given email
		}
		return nil, fmt.Errorf("GetUserByEmail: %v", err)
	}

	// Return the user
	return &user, nil
}

// Queries the database to update a user by their ID
// Takes in the db connection, the ID, and the requested change of information
// Returns the updated user by a pointer to the User struct and errors
func UpdateUser(db *sql.DB, id int64, req models.CreateUserRequest) (*models.User, error) {
	// Get the selected user by ID, ensuring they exist before querying the database to update
	existingUser, err := GetUserByID(db, id)
	if err != nil {
		return nil, fmt.Errorf("UpdateUser: %v", err)
	}

	// If the user is not in database
	if existingUser == nil {
		return nil, fmt.Errorf("UpdateUser: user with id %d not found", id)
	}

	// Update the user by executing an update statement with the new information
	_, err = db.Exec(
		`UPDATE Users SET email = ?, password_hash = ?, first_name = ?, last_name = ?, last_known_lat = ?, last_known_lon = ? WHERE id = ?`,
		req.Email, req.PasswordHash, req.FirstName, req.LastName, req.LastKnownLat, req.LastKnownLon, id,
	)

	if err != nil {
		return nil, fmt.Errorf("UpdateUser: %v", err)
	}

	// Return the updated user
	return GetUserByID(db, id)
}

// Queries the database to update a user's allergens by their user ID
// Returns any errors
func UpdateUserAllergens(db *sql.DB, userID int64, allergens []models.UserAllergy) error {
	// Check if user exists before updating allergens
	existingUser, err := GetUserByID(db, userID)
	if err != nil {
		return fmt.Errorf("UpdateUserAllergens: %v", err)
	}

	// If user is not in database
	if existingUser == nil {
		return fmt.Errorf("UpdateUserAllergens: user with id %d not found", userID)
	}

	// Delete pre-existing allergens so we can just replace with a new list
	_, err = db.Exec(
		`DELETE FROM User_Allergies WHERE user_id = ?`,
		userID,
	)
	if err != nil {
		return fmt.Errorf("UpdateUserAllergens: %v", err)
	}

	// For each allergen in the list, insert it into the database corresponding to the user ID
	for _, allergen := range allergens {
		_, err = db.Exec(
			`INSERT INTO User_Allergies (user_id, allergen_name) VALUES (?, ?)`,
			userID, allergen.AllergenName,
		)
		if err != nil {
			return fmt.Errorf("UpdateUserAllergens: %v", err)
		}
	}

	return nil

}

// Queries the database to delete a user by selected ID, takes db connection and id
func DeleteUser(db *sql.DB, id int64) error {
	// Query the database to delete the user by ID
	result, err := db.Exec("DELETE FROM Users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("DeleteUser: %v", err)
	}

	// Check if the rows were affected, so if a user was actually deleted
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("DeleteUser: %v", err)
	}
	// User was not found, since no row was deleted with the given ID
	if n == 0 {
		return fmt.Errorf("DeleteUser: user with id %d not found", id)
	}
	return nil
}

// Queries the database to get all restaurants that have menu items that match parameters, takes in db connection
// Returns list of restaurants and if any errors
func GetAllRestaurants(db *sql.DB, item string) ([]models.Restaurant, error) {

	// Get all restaurants that have the item in their menu, by using a join the link menu item and restaurant id,
	//  and match menu item to then return list of restaurants
	rows, err := db.Query(`SELECT DISTINCT Restaurants.id, Restaurants.place_id, Restaurants.name, Restaurants.address, Restaurants.latitude, Restaurants.longitude 
							FROM Restaurants 
							JOIN Menu_Items menuItems ON Restaurants.id = menuItems.restaurant_id 
							WHERE menuItems.item_name LIKE ?`, "%"+item+"%")
	if err != nil {
		return nil, fmt.Errorf("GetAllRestaurants: %v", err)
	}
	// Close connection to database when done with query
	defer rows.Close()

	// Initialize list of restaurants, each restaurant is a struct from model of Restaurant
	var restaurants []models.Restaurant
	// Go through each row and append to the list of restaurants
	for rows.Next() {
		var restaurant models.Restaurant
		if err := rows.Scan(&restaurant.ID, &restaurant.PlaceID, &restaurant.Name, &restaurant.Address, &restaurant.Latitude, &restaurant.Longitude); err != nil {
			return nil, fmt.Errorf("GetAllRestaurants: %v", err)
		}
		restaurants = append(restaurants, restaurant)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetAllRestaurants: %v", err)
	}

	// Return list of restaurants
	return restaurants, nil
}

// Queries the database to get a restaurant by their ID, takes in db connection and the ID of the restaurant to get
// Returns the restaurant by a pointer to the Restaurant struct and any errors
func GetRestaurantByID(db *sql.DB, id int64) (*models.Restaurant, error) {
	// The restaurant will be in the form of the Restaurant struct
	var restaurant models.Restaurant

	// Query for the selected restaurant by ID, when found put result in the restaurant struct
	err := db.QueryRow("SELECT id, place_id, name, address, latitude, longitude FROM Restaurants WHERE id = ?", id).
		Scan(&restaurant.ID, &restaurant.PlaceID, &restaurant.Name, &restaurant.Address, &restaurant.Latitude, &restaurant.Longitude)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No restaurant found with the given ID
		}
		return nil, fmt.Errorf("GetRestaurantByID: %v", err)
	}

	// Return the restaurant
	return &restaurant, nil
}

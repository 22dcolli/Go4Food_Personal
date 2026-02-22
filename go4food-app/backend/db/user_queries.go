package db

import (
	"backend/models"
	"database/sql"
	"fmt"
)

func CreateUser(db *sql.DB, req models.CreateUserRequest) (*models.User, error) {
	result, err := db.Exec(
		`INSERT INTO Users (email, password_hash, first_name, last_name, last_known_lat, last_known_lon) 
		VALUES (?, ?, ?, ?, ?, ?)`,
		req.Email, req.PasswordHash, req.FirstName, req.LastName, req.LastKnownLat, req.LastKnownLon,
	)

	if err != nil {
		return nil, fmt.Errorf("CreateUser: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("CreateUser: %v", err)
	}

	return GetUserByID(db, id)

}

func GetAllUsers(db *sql.DB) ([]models.User, error) {
	rows, err := db.Query("SELECT id, email, password_hash, first_name, last_name, last_known_lat, last_known_lon, created_at FROM Users")
	if err != nil {
		return nil, fmt.Errorf("GetAllUsers: %v", err)
	}
	defer rows.Close()

	var users []models.User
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

	return users, nil
}

func GetUserByID(db *sql.DB, id int64) (*models.User, error) {
	var user models.User
	err := db.QueryRow("SELECT id, email, password_hash, first_name, last_name, last_known_lat, last_known_lon, created_at FROM Users WHERE id = ?", id).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName, &user.LastKnownLat, &user.LastKnownLon, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No user found with the given ID
		}
		return nil, fmt.Errorf("GetUserByID: %v", err)
	}
	return &user, nil
}

func UpdateUser(db *sql.DB, id int64, req models.CreateUserRequest) (*models.User, error) {
	existingUser, err := GetUserByID(db, id)
	if err != nil {
		return nil, fmt.Errorf("UpdateUser: %v", err)
	}

	if existingUser == nil {
		return nil, fmt.Errorf("UpdateUser: user with id %d not found", id)
	}

	_, err = db.Exec(
		`UPDATE Users SET email = ?, password_hash = ?, first_name = ?, last_name = ?, last_known_lat = ?, last_known_lon = ? WHERE id = ?`,
		req.Email, req.PasswordHash, req.FirstName, req.LastName, req.LastKnownLat, req.LastKnownLon, id,
	)

	if err != nil {
		return nil, fmt.Errorf("UpdateUser: %v", err)
	}

	return GetUserByID(db, id)
}

func DeleteUser(db *sql.DB, id int64) error {
	result, err := db.Exec("DELETE FROM Users WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("DeleteUser: %v", err)
	}

	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("DeleteUser: %v", err)
	}
	if n == 0 {
		return fmt.Errorf("DeleteUser: user with id %d not found", id)
	}
	return nil
}

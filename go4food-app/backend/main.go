package main

import (
	"backend/routes"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
)

func main() {
	// Connect to the database
	cfg := mysql.NewConfig()
	cfg.User = os.Getenv("DBUSER")
	cfg.Passwd = os.Getenv("DBPASS")
	cfg.Net = "tcp"
	cfg.Addr = "mysql:3306"
	cfg.DBName = os.Getenv("MYSQL_DATABASE")

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}

	// Docker may take longer in starting the database, so will wait a bit to see if it can connect with more time
	for i := range 20 {
		if pingErr := db.Ping(); pingErr == nil {
			log.Printf("Connected to database successfully!")
			break
		}
		log.Printf("Failed to connect to database, retrying... (%d/20)", i+1)
		time.Sleep(5 * time.Second)
	}

	// Create router
	router := gin.Default()

	allowedOrigins := []string{
		"http://localhost:5173", // VITE frontend server
	}

	if specificURL := os.Getenv("FRONTEND_URL"); specificURL != "" {
		allowedOrigins = []string{specificURL}
	}

	router.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders: []string{"Content-Type"},
	}))

	// Get port from environment variable, 8080 is the default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Setup the routes
	routes.SetupRoutes(router, db)

	// Setup profile routes
	routes.SetupProfileRoutes(router, db)

	log.Printf("Starting server on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}

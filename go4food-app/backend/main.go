package main

import (
	"backend/routes"
	"log"
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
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
	routes.SetupRoutes(router)

	log.Printf("Starting server on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, router))
}

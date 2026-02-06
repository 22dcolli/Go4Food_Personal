package main

import (
	"backend/routes"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Create router
	router := gin.Default()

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

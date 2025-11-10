package main

import (
	"log"

	"github.com/DonJuan88/token2/config"
	"github.com/DonJuan88/token2/handlers"
	"github.com/DonJuan88/token2/routes"
	"github.com/labstack/echo/v4"
)

func main() {

	config.LoadConfig()
	client := config.ConnectDB()
	defer func() {
		if err := client.Close(); err != nil {
			log.Println("⚠️ Error closing database:", err)
		}
	}()

	// Initialize Echo
	e := echo.New()

	// Initialize handler
	h := &handlers.Handler{Client: client}

	// Register routes from routes.go
	routes.SetupRoutes(e, h)

	// Start server
	// 🔹 Start the server
	port := config.ENV.URL_PORT
	if port == "" {
		port = "8080"
	}
	log.Printf("🚀 Server running on port %s", port)
	e.Logger.Fatal(e.Start(":" + port))
}

package main

import (
	"log"

	"github.com/Kohaku233/kohaku_backend_go/config"
	"github.com/Kohaku233/kohaku_backend_go/internal/database"
	"github.com/Kohaku233/kohaku_backend_go/internal/router"
)

func main() {
	config.LoadConfig()
	database.InitDB()

	r := router.SetupRouter()

	log.Printf("Server starting on %s", config.AppConfig.Server.Port)
	if err := r.Run(config.AppConfig.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

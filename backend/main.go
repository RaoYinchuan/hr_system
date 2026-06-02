package main

import (
	"log"

	"hr-system/config"
	"hr-system/database"
	"hr-system/routes"
)

func main() {
	config.Load()
	database.Connect()
	database.Migrate()
	database.Seed()

	r := routes.Setup()

	log.Printf("Server starting on :%s", config.ServerPort)
	if err := r.Run(":" + config.ServerPort); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

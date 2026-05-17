package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/pyd-07/Uptor/internals/database"
	"github.com/pyd-07/Uptor/internals/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Failed to load .env")
	}
	database.ConnectDataBase()

	router := gin.Default()

	routes.SetupRoutes(router)

	router.Run(":8080")
}
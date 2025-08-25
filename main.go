package main

import (
	"event-booking/db"
	"event-booking/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(err)
		return
	}
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)
	PORT := os.Getenv("PORT")

	server.Run(PORT)
}

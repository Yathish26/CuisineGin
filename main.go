package main

import (
	"gin-cuisineberg/routes"
	"gin-cuisineberg/utils"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found or error loading .env")
	}

	// Connect to MongoDB
	if err := utils.ConnectDB(); err != nil {
		panic("Failed to connect to MongoDB: " + err.Error())
	}

	r := gin.Default()
	routes.RegisterRestaurantRoutes(r)
	routes.RegisterUserRoutes(r)
	routes.RegisterRestaurantProfileRoutes(r)
	routes.RegisterMenuRoutes(r)
	routes.RegisterOrderRoutes(r)
	routes.RegisterFeedbackRoutes(r)
	routes.RegisterReviewRoutes(r)
	routes.RegisterItemsRoutes(r)
	r.Run()
}

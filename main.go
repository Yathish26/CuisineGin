package main

import (
	"gin-hello-world/routes"
	"gin-hello-world/utils"

	"github.com/gin-gonic/gin"
)

func main() {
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
	r.Run()
}

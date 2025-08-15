package routes

import (
	"context"
	"gin-cuisineberg/models"
	"gin-cuisineberg/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
)

func RegisterRestaurantProfileRoutes(r *gin.Engine) {
	r.GET("/retail/profile", utils.AuthMiddleware(), GetRestaurantProfile)
	r.PUT("/retail/profile", utils.AuthMiddleware(), UpdateRestaurantProfile)
	r.DELETE("/retail/profile", utils.AuthMiddleware(), DeleteRestaurantProfile)
}

func GetRestaurantProfile(c *gin.Context) {
	restaurantID := c.GetString("userID")
	coll := utils.GetCollection("Restaurants", "restaurants")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var restaurant models.Restaurant
	objID, _ := utils.HexToObjectID(restaurantID)
	err := coll.FindOne(ctx, bson.M{"_id": objID}).Decode(&restaurant)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Restaurant profile not found."})
		return
	}
	restaurant.Password = ""
	c.JSON(http.StatusOK, restaurant)
}

func UpdateRestaurantProfile(c *gin.Context) {
	restaurantID := c.GetString("userID")
	var updates models.Restaurant
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	coll := utils.GetCollection("Restaurants", "restaurants")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	objID, _ := utils.HexToObjectID(restaurantID)
	_, err := coll.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updates})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating profile."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully."})
}

func DeleteRestaurantProfile(c *gin.Context) {
	restaurantID := c.GetString("userID")
	coll := utils.GetCollection("Restaurants", "restaurants")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	objID, _ := utils.HexToObjectID(restaurantID)
	_, err := coll.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting profile."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Profile deleted successfully."})
}

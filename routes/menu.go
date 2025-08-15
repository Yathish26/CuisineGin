package routes

import (
	"context"
	"gin-cuisineberg/models"
	"gin-cuisineberg/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func RegisterMenuRoutes(r *gin.Engine) {
	r.POST("/restaurant/menu", utils.AuthMiddleware(), AddMenuItem)
	r.PUT("/restaurant/menu/:itemId", utils.AuthMiddleware(), UpdateMenuItem)
	r.DELETE("/restaurant/menu/:itemId", utils.AuthMiddleware(), DeleteMenuItem)
}

func AddMenuItem(c *gin.Context) {
	restaurantID := c.GetString("userID")
	var item models.MenuItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	coll := utils.GetCollection("Restaurants", "restaurants")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	objID, _ := utils.HexToObjectID(restaurantID)
	item.ID = primitive.NewObjectID()
	update := bson.M{"$push": bson.M{"menu": item}}
	_, err := coll.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error adding menu item."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Menu item added successfully.", "item": item})
}

func UpdateMenuItem(c *gin.Context) {
	restaurantID := c.GetString("userID")
	itemId := c.Param("itemId")
	var updates models.MenuItem
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	coll := utils.GetCollection("Restaurants", "restaurants")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	objID, _ := utils.HexToObjectID(restaurantID)
	itemObjID, _ := primitive.ObjectIDFromHex(itemId)
	filter := bson.M{"_id": objID, "menu._id": itemObjID}
	update := bson.M{"$set": bson.M{"menu.$": updates}}
	_, err := coll.UpdateOne(ctx, filter, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating menu item."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Menu item updated successfully."})
}

func DeleteMenuItem(c *gin.Context) {
	restaurantID := c.GetString("userID")
	itemId := c.Param("itemId")
	coll := utils.GetCollection("Restaurants", "restaurants")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	objID, _ := utils.HexToObjectID(restaurantID)
	itemObjID, _ := primitive.ObjectIDFromHex(itemId)
	update := bson.M{"$pull": bson.M{"menu": bson.M{"_id": itemObjID}}}
	_, err := coll.UpdateOne(ctx, bson.M{"_id": objID}, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting menu item."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Menu item deleted successfully."})
}

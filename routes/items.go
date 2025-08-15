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

func RegisterItemsRoutes(r *gin.Engine) {
	r.GET("/items", GetAllItems)
	r.POST("/items", AddItem)
	r.PUT("/items/:id", UpdateItem)
	r.DELETE("/items/:id", DeleteItem)
}

func GetAllItems(c *gin.Context) {
	coll := utils.GetCollection("Items", "items")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching items."})
		return
	}
	var items []models.Item
	if err := cursor.All(ctx, &items); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error decoding items."})
		return
	}
	c.JSON(http.StatusOK, items)
}

func AddItem(c *gin.Context) {
	var item models.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item.ID = primitive.NewObjectID()
	coll := utils.GetCollection("Items", "items")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := coll.InsertOne(ctx, item)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error adding item."})
		return
	}
	c.JSON(http.StatusCreated, item)
}

func UpdateItem(c *gin.Context) {
	id := c.Param("id")
	var updates models.Item
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	itemObjID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
		return
	}
	coll := utils.GetCollection("Items", "items")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	update := bson.M{"$set": updates}
	_, err = coll.UpdateOne(ctx, bson.M{"_id": itemObjID}, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating item."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Item updated successfully."})
}

func DeleteItem(c *gin.Context) {
	id := c.Param("id")
	itemObjID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
		return
	}
	coll := utils.GetCollection("Items", "items")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = coll.DeleteOne(ctx, bson.M{"_id": itemObjID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting item."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Item deleted successfully."})
}

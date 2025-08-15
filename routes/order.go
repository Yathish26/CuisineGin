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

func RegisterOrderRoutes(r *gin.Engine) {
	r.POST("/order", utils.AuthMiddleware(), PlaceOrder)
	r.GET("/orders", utils.AuthMiddleware(), GetOrders)
	r.DELETE("/order/:orderId", utils.AuthMiddleware(), DeleteOrder)
}

func PlaceOrder(c *gin.Context) {
	userID := c.GetString("userID")
	var req models.Order
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	coll := utils.GetCollection("Orders", "orders")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req.ID = primitive.NewObjectID()
	req.UserID, _ = utils.HexToObjectID(userID)
	req.OrderDate = time.Now()
	_, err := coll.InsertOne(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error placing order."})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Order placed successfully.", "order": req})
}

func GetOrders(c *gin.Context) {
	userID := c.GetString("userID")
	coll := utils.GetCollection("Orders", "orders")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	objID, _ := utils.HexToObjectID(userID)
	cursor, err := coll.Find(ctx, bson.M{"userId": objID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching orders."})
		return
	}
	var orders []models.Order
	if err := cursor.All(ctx, &orders); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error decoding orders."})
		return
	}
	c.JSON(http.StatusOK, orders)
}

func DeleteOrder(c *gin.Context) {
	orderId := c.Param("orderId")
	coll := utils.GetCollection("Orders", "orders")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	orderObjID, _ := primitive.ObjectIDFromHex(orderId)
	_, err := coll.DeleteOne(ctx, bson.M{"_id": orderObjID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting order."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Order deleted successfully."})
}

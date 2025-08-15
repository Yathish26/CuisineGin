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

func RegisterRestaurantRoutes(r *gin.Engine) {
	r.POST("/retail/register", RegisterRestaurant)
	r.POST("/retail/login", LoginRestaurant)
}

func RegisterRestaurant(c *gin.Context) {
	var req models.Restaurant
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if req.Email == "" || req.Password == "" || req.RestaurantName == "" || req.RestaurantAddress.Street == "" || req.RestaurantAddress.City == "" || req.RestaurantAddress.State == "" || req.RestaurantAddress.ZipCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Complete restaurant address and required fields are needed."})
		return
	}
	coll := utils.GetCollection("Restaurants", "restaurants")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var existing models.Restaurant
	err := coll.FindOne(ctx, bson.M{"email": req.Email}).Decode(&existing)
	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Restaurant with this email already exists."})
		return
	}
	hash, _ := utils.HashPassword(req.Password)
	publicCode := generateRandomCode(6)
	req.Password = hash
	req.PublicCode = publicCode
	_, err = coll.InsertOne(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error registering restaurant."})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Restaurant registered successfully", "publicCode": publicCode})
}

func LoginRestaurant(c *gin.Context) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	coll := utils.GetCollection("Restaurants", "restaurants")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var restaurant models.Restaurant
	err := coll.FindOne(ctx, bson.M{"email": req.Email}).Decode(&restaurant)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
	if !utils.CheckPasswordHash(req.Password, restaurant.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}
	token, _ := utils.GenerateJWT(restaurant.ID.Hex(), restaurant.Email)
	c.JSON(http.StatusOK, gin.H{"token": token})
}

func generateRandomCode(length int) string {
	chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = chars[time.Now().UnixNano()%int64(len(chars))]
	}
	return string(result)
}

package routes

import (
	"context"
	"gin-hello-world/models"
	"gin-hello-world/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
)

func RegisterReviewRoutes(r *gin.Engine) {
	r.POST("/review", utils.AuthMiddleware(), SubmitReview)
	r.GET("/reviews/:publicCode", GetReviews)
}

func SubmitReview(c *gin.Context) {
	var req models.Review
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	coll := utils.GetCollection("Reviews", "reviews")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req.CreatedAt = time.Now()
	req.UpdatedAt = time.Now()
	_, err := coll.InsertOne(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error submitting review."})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Review submitted successfully."})
}

func GetReviews(c *gin.Context) {
	publicCode := c.Param("publicCode")
	coll := utils.GetCollection("Restaurants", "restaurants")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var restaurant models.Restaurant
	err := coll.FindOne(ctx, bson.M{"publicCode": publicCode}).Decode(&restaurant)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Restaurant not found"})
		return
	}
	reviewColl := utils.GetCollection("Reviews", "reviews")
	cursor, err := reviewColl.Find(ctx, bson.M{"restaurantId": restaurant.ID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching reviews."})
		return
	}
	var reviews []models.Review
	if err := cursor.All(ctx, &reviews); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error decoding reviews."})
		return
	}
	c.JSON(http.StatusOK, reviews)
}

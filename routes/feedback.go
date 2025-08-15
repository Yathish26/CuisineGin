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

func RegisterFeedbackRoutes(r *gin.Engine) {
	r.POST("/feedback", utils.AuthMiddleware(), SubmitFeedback)
	r.GET("/feedback", utils.AuthMiddleware(), GetFeedbacks)
	r.DELETE("/feedback/:id", utils.AuthMiddleware(), DeleteFeedback)
}

func SubmitFeedback(c *gin.Context) {
	var req models.Feedback
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	coll := utils.GetCollection("Feedback", "feedbacks")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req.CreatedAt = time.Now()
	_, err := coll.InsertOne(ctx, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error submitting feedback."})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Feedback submitted successfully."})
}

func GetFeedbacks(c *gin.Context) {
	coll := utils.GetCollection("Feedback", "feedbacks")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cursor, err := coll.Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching feedbacks."})
		return
	}
	var feedbacks []models.Feedback
	if err := cursor.All(ctx, &feedbacks); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error decoding feedbacks."})
		return
	}
	c.JSON(http.StatusOK, feedbacks)
}

func DeleteFeedback(c *gin.Context) {
	id := c.Param("id")
	coll := utils.GetCollection("Feedback", "feedbacks")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	objID, _ := utils.HexToObjectID(id)
	_, err := coll.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting feedback."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Feedback deleted successfully."})
}

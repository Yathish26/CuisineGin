package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Order struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	RestaurantID primitive.ObjectID `bson:"restaurantId" json:"restaurantId"`
	UserID       primitive.ObjectID `bson:"userId" json:"userId"`
	Name         string             `bson:"name" json:"name"`
	Email        string             `bson:"email" json:"email"`
	MobileNumber string             `bson:"mobileNumber" json:"mobileNumber"`
	Total        string             `bson:"total" json:"total"`
	OrderDate    time.Time          `bson:"orderDate" json:"orderDate"`
	OrderStatus  string             `bson:"orderStatus" json:"orderStatus"`
	CartItems    []interface{}      `bson:"cartItems" json:"cartItems"`
}

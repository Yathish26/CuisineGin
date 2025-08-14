package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email        string             `bson:"email" json:"email"`
	Password     string             `bson:"password" json:"password"`
	Status       bool               `bson:"status" json:"status"`
	Name         string             `bson:"name" json:"name"`
	MobileNumber string             `bson:"mobileNumber" json:"mobileNumber"`
	Otp          string             `bson:"otp" json:"otp"`
	OtpExpires   time.Time          `bson:"otpExpires" json:"otpExpires"`
}

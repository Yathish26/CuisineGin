package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Address struct {
	Street        string `bson:"street" json:"street"`
	Area          string `bson:"area" json:"area"`
	City          string `bson:"city" json:"city"`
	State         string `bson:"state" json:"state"`
	ZipCode       string `bson:"zipCode" json:"zipCode"`
	GoogleMapsUrl string `bson:"googleMapsUrl" json:"googleMapsUrl"`
}

type MenuItem struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ItemName        string             `bson:"itemName" json:"itemName"`
	Price           float64            `bson:"price" json:"price"`
	PhotoURL        string             `bson:"photoURL" json:"photoURL"`
	DishType        string             `bson:"dishType" json:"dishType"`
	FoodCategory    string             `bson:"foodCategory" json:"foodCategory"`
	Description     string             `bson:"description" json:"description"`
	Ingredients     []string           `bson:"ingredients" json:"ingredients"`
	PreparationTime string             `bson:"preparationTime" json:"preparationTime"`
	NutritionalInfo struct {
		Calories      float64 `bson:"calories" json:"calories"`
		Protein       float64 `bson:"protein" json:"protein"`
		Carbohydrates float64 `bson:"carbohydrates" json:"carbohydrates"`
		Fat           float64 `bson:"fat" json:"fat"`
		Fiber         float64 `bson:"fiber" json:"fiber"`
		Sugar         float64 `bson:"sugar" json:"sugar"`
		Sodium        float64 `bson:"sodium" json:"sodium"`
	} `bson:"nutritionalInfo" json:"nutritionalInfo"`
	Allergens           []string `bson:"allergens" json:"allergens"`
	Cuisine             string   `bson:"cuisine" json:"cuisine"`
	DietaryRestrictions []string `bson:"dietaryRestrictions" json:"dietaryRestrictions"`
	Availability        struct {
		Days  []string `bson:"days" json:"days"`
		Times []string `bson:"times" json:"times"`
	} `bson:"availability" json:"availability"`
	Tags                []string `bson:"tags" json:"tags"`
	SpecialInstructions string   `bson:"specialInstructions" json:"specialInstructions"`
	Options             []struct {
		Name        string  `bson:"name" json:"name"`
		Price       float64 `bson:"price" json:"price"`
		Description string  `bson:"description" json:"description"`
	} `bson:"options" json:"options"`
	AddOns []struct {
		Name        string  `bson:"name" json:"name"`
		Price       float64 `bson:"price" json:"price"`
		Description string  `bson:"description" json:"description"`
	} `bson:"addOns" json:"addOns"`
}

type Restaurant struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name               string             `bson:"name" json:"name"`
	Email              string             `bson:"email" json:"email"`
	Password           string             `bson:"password" json:"password"`
	RestaurantName     string             `bson:"restaurantName" json:"restaurantName"`
	About              string             `bson:"about" json:"about"`
	RestaurantAddress  Address            `bson:"restaurantAddress" json:"restaurantAddress"`
	MobileNumber       string             `bson:"mobileNumber" json:"mobileNumber"`
	AlternateNumber    string             `bson:"alternateNumber" json:"alternateNumber"`
	Menu               []MenuItem         `bson:"menu" json:"menu"`
	PublicCode         string             `bson:"publicCode" json:"publicCode"`
	RestaurantType     string             `bson:"restaurantType" json:"restaurantType"`
	RestaurantCategory string             `bson:"restaurantCategory" json:"restaurantCategory"`
	Tags               []string           `bson:"tags" json:"tags"`
	IsHalal            bool               `bson:"ishalal" json:"ishalal"`
	IsJain             bool               `bson:"isjain" json:"isjain"`
	GstNumber          string             `bson:"gstNumber" json:"gstNumber"`
	FssaiNumber        string             `bson:"fssaiNumber" json:"fssaiNumber"`
	BusinessRegNumber  string             `bson:"businessRegNumber" json:"businessRegNumber"`
	OperatingHours     struct {
		OpeningTime string   `bson:"openingTime" json:"openingTime"`
		ClosingTime string   `bson:"closingTime" json:"closingTime"`
		WorkingDays []string `bson:"workingDays" json:"workingDays"`
	} `bson:"operatingHours" json:"operatingHours"`
	LogoUrl                    string   `bson:"logoUrl" json:"logoUrl"`
	CoverImageUrl              string   `bson:"coverImageUrl" json:"coverImageUrl"`
	WebsiteUrl                 string   `bson:"websiteUrl" json:"websiteUrl"`
	InstagramUrl               string   `bson:"instagramUrl" json:"instagramUrl"`
	FacebookUrl                string   `bson:"facebookUrl" json:"facebookUrl"`
	Locations                  []string `bson:"locations" json:"locations"`
	AcceptedPaymentModes       []string `bson:"acceptedPaymentModes" json:"acceptedPaymentModes"`
	RegistrationCertificateUrl string   `bson:"registrationCertificateUrl" json:"registrationCertificateUrl"`
	AverageRating              float64  `bson:"averageRating" json:"averageRating"`
	TotalReviews               int      `bson:"totalReviews" json:"totalReviews"`
	Cuisines                   []string `bson:"cuisines" json:"cuisines"`
	UpiId                      string   `bson:"upiId" json:"upiId"`
	Amenities                  []string `bson:"amenities" json:"amenities"`
	SpecialOffers              []string `bson:"specialOffers" json:"specialOffers"`
	SocialMedia                struct {
		Instagram string `bson:"instagram" json:"instagram"`
		Facebook  string `bson:"facebook" json:"facebook"`
		X         string `bson:"x" json:"x"`
		Youtube   string `bson:"youtube" json:"youtube"`
	} `bson:"socialMedia" json:"socialMedia"`
	SeatingCapacity       int      `bson:"seatingCapacity" json:"seatingCapacity"`
	TakeawayAvailable     bool     `bson:"takeawayAvailable" json:"takeawayAvailable"`
	DeliveryAvailable     bool     `bson:"deliveryAvailable" json:"deliveryAvailable"`
	ReservationsAvailable bool     `bson:"reservationsAvailable" json:"reservationsAvailable"`
	ReservationLink       string   `bson:"reservationLink" json:"reservationLink"`
	WheelchairAccessible  bool     `bson:"wheelchairAccessible" json:"wheelchairAccessible"`
	HealthProtocols       string   `bson:"healthProtocols" json:"healthProtocols"`
	Gallery               []string `bson:"gallery" json:"gallery"`
	Latitude              float64  `bson:"latitude" json:"latitude"`
	Longitude             float64  `bson:"longitude" json:"longitude"`
}

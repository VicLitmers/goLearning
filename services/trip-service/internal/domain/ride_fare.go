package domain

import "go.mongodb.org/mongo-driver/bson/primitive"

type RideFareModel struct {
	ID                primitive.ObjectID
	UserID            string
	PackageSlug       string //ex: van, luxuxry, motobike, super car
	TotalPriceInCents float64
}
